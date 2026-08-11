package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRunnerCompletesClaimedJobWithLeaseOwner(t *testing.T) {
	now := time.Date(2026, 8, 11, 8, 0, 0, 0, time.UTC)
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "ok", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 3})
	runner := testRunner(store, now, stubHandler{kind: "ok"})

	worked, err := runner.RunOnce(context.Background())
	if err != nil || !worked {
		t.Fatalf("RunOnce() = %v, %v; want true, nil", worked, err)
	}
	job := store.snapshot()
	if job.Status != StatusSucceeded || job.Attempts != 1 || job.LeaseOwner != "" || job.CompletedAt == nil {
		t.Fatalf("completed job = %#v", job)
	}
}

func TestRunnerSchedulesExponentialRetryFromClaimedAttempt(t *testing.T) {
	now := time.Date(2026, 8, 11, 8, 0, 0, 0, time.UTC)
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "retry", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 5})
	runner := testRunner(store, now, stubHandler{kind: "retry", handle: func(context.Context, Job) error { return errors.New("temporary") }})

	if worked, err := runner.RunOnce(context.Background()); err != nil || !worked {
		t.Fatalf("first RunOnce() = %v, %v", worked, err)
	}
	first := store.snapshot()
	if first.Status != StatusFailed || !first.AvailableAt.Equal(now.Add(2*time.Second)) || first.LastErrorCode != CodeHandlerFailed {
		t.Fatalf("first retry = %#v; want failed at +2s", first)
	}
	store.clock = now.Add(2 * time.Second)
	runner.clock = fixedClock{store.clock}
	if worked, err := runner.RunOnce(context.Background()); err != nil || !worked {
		t.Fatalf("second RunOnce() = %v, %v", worked, err)
	}
	second := store.snapshot()
	if second.Attempts != 2 || !second.AvailableAt.Equal(store.clock.Add(4*time.Second)) {
		t.Fatalf("second retry = %#v; want attempts=2 at +4s", second)
	}
}

func TestRunnerMarksPermanentAndUnknownJobsDead(t *testing.T) {
	now := time.Date(2026, 8, 11, 8, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name    string
		jobKind string
		handler Handler
		code    string
	}{
		{name: "permanent", jobKind: "permanent", handler: stubHandler{kind: "permanent", handle: func(context.Context, Job) error { return Permanent(errors.New("invalid payload")) }}, code: CodePermanentFailure},
		{name: "unknown", jobKind: "not-registered", code: CodeUnknownHandler},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := newMemoryStore(Job{ID: uuid.New(), Kind: test.jobKind, Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 5})
			handlers := []Handler{}
			if test.handler != nil {
				handlers = append(handlers, test.handler)
			}
			runner := testRunner(store, now, handlers...)
			if worked, err := runner.RunOnce(context.Background()); err != nil || !worked {
				t.Fatalf("RunOnce() = %v, %v", worked, err)
			}
			job := store.snapshot()
			if job.Status != StatusDead || job.LastErrorCode != test.code {
				t.Fatalf("dead job = %#v; want code %s", job, test.code)
			}
		})
	}
}

func TestRunnerRecoversHandlerPanicAsRetryableFailure(t *testing.T) {
	now := time.Date(2026, 8, 11, 8, 0, 0, 0, time.UTC)
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "panic", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 3})
	runner := testRunner(store, now, stubHandler{kind: "panic", handle: func(context.Context, Job) error { panic("boom") }})

	if worked, err := runner.RunOnce(context.Background()); err != nil || !worked {
		t.Fatalf("RunOnce() = %v, %v", worked, err)
	}
	job := store.snapshot()
	if job.Status != StatusFailed || job.LastErrorCode != CodeHandlerPanic {
		t.Fatalf("panic result = %#v", job)
	}
}

func TestRunnerStopsPollingOnCancellation(t *testing.T) {
	store := newMemoryStore()
	runner := testRunner(store, time.Now().UTC())
	runner.pollInterval = time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := runner.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v, want context.Canceled", err)
	}
	if store.claims != 0 {
		t.Fatalf("claim calls after pre-cancel = %d, want 0", store.claims)
	}
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type memoryStore struct {
	mu     sync.Mutex
	job    Job
	hasJob bool
	clock  time.Time
	claims int
}

func newMemoryStore(jobs ...Job) *memoryStore {
	s := &memoryStore{}
	if len(jobs) != 0 {
		s.job, s.hasJob = jobs[0], true
	}
	return s
}

func (s *memoryStore) Claim(_ context.Context, owner string, now time.Time, lease time.Duration) (Job, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.claims++
	if !s.hasJob || s.job.AvailableAt.After(now) || s.job.Status == StatusSucceeded || s.job.Status == StatusDead || (s.job.Status == StatusRunning && s.job.LeaseExpiresAt != nil && s.job.LeaseExpiresAt.After(now)) {
		return Job{}, false, nil
	}
	s.job.Status = StatusRunning
	s.job.Attempts++
	s.job.LeaseOwner = owner
	expires := now.Add(lease)
	s.job.LeaseExpiresAt = &expires
	return s.job, true, nil
}

func (s *memoryStore) Complete(_ context.Context, id uuid.UUID, owner string, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.job.ID != id || s.job.LeaseOwner != owner || s.job.Status != StatusRunning {
		return false, nil
	}
	s.job.Status, s.job.LeaseOwner, s.job.LeaseExpiresAt = StatusSucceeded, "", nil
	s.job.CompletedAt = &now
	return true, nil
}

func (s *memoryStore) Fail(_ context.Context, id uuid.UUID, owner string, now, availableAt time.Time, code string, permanent bool) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.job.ID != id || s.job.LeaseOwner != owner || s.job.Status != StatusRunning {
		return false, nil
	}
	s.job.Status = StatusFailed
	if permanent || s.job.Attempts >= s.job.MaxAttempts {
		s.job.Status = StatusDead
	}
	s.job.LeaseOwner, s.job.LeaseExpiresAt = "", nil
	s.job.AvailableAt, s.job.LastErrorCode = availableAt, code
	s.job.UpdatedAt = now
	return true, nil
}

func (s *memoryStore) Replay(context.Context, uuid.UUID, time.Time) (bool, error) { return false, nil }

func (s *memoryStore) snapshot() Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.job
}

func testRunner(store *memoryStore, now time.Time, handlers ...Handler) *Runner {
	registry := NewRegistry()
	for _, handler := range handlers {
		if err := registry.Register(handler); err != nil {
			panic(err)
		}
	}
	store.clock = now
	return &Runner{
		store: store, handlers: registry.Handlers(), workerID: "worker-a", lease: time.Minute,
		pollInterval: time.Millisecond, clock: fixedClock{now}, retry: RetryPolicy{Base: time.Second, Max: time.Minute, Jitter: func(delay time.Duration) time.Duration { return delay }},
	}
}
