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

func TestRunnerRenewsLeaseWhileLongHandlerRuns(t *testing.T) {
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "slow", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 3})
	started := make(chan struct{})
	release := make(chan struct{})
	runner := NewRunner(store, map[string]Handler{"slow": stubHandler{kind: "slow", handle: func(context.Context, Job) error {
		close(started)
		<-release
		return nil
	}}}, "worker-a", 45*time.Millisecond, time.Millisecond)
	heartbeats := make(chan time.Time, 1)
	runner.heartbeatTicks = func(time.Duration) (<-chan time.Time, func()) { return heartbeats, func() {} }
	done := make(chan error, 1)
	go func() {
		_, err := runner.RunOnce(context.Background())
		done <- err
	}()
	<-started
	heartbeats <- time.Now()
	for deadline := time.Now().Add(time.Second); store.renewalCount() == 0 && time.Now().Before(deadline); {
		time.Sleep(time.Millisecond)
	}
	if store.renewalCount() == 0 {
		close(release)
		<-done
		t.Fatal("long handler never renewed its lease")
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if job := store.snapshot(); job.Status != StatusSucceeded || store.renewalCount() < 1 {
		t.Fatalf("long handler result = %#v renewals:%d", job, store.renewalCount())
	}
}

func TestRunnerCancelsAndFencesHandlerWhenHeartbeatLosesOwnership(t *testing.T) {
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "slow", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 3})
	observer := &recordingFailureObserver{}
	started := make(chan struct{})
	canceled := make(chan struct{})
	runner := NewRunner(store, map[string]Handler{"slow": stubHandler{kind: "slow", handle: func(ctx context.Context, _ Job) error {
		close(started)
		<-ctx.Done()
		close(canceled)
		return ctx.Err()
	}}}, "worker-a", time.Minute, time.Millisecond, WithFailureObserver(observer))
	heartbeats := make(chan time.Time, 1)
	runner.heartbeatTicks = func(time.Duration) (<-chan time.Time, func()) { return heartbeats, func() {} }
	done := make(chan error, 1)
	go func() {
		_, err := runner.RunOnce(context.Background())
		done <- err
	}()
	<-started
	store.loseLease("worker-b")
	heartbeats <- time.Now()
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("lost lease did not cancel handler")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	job := store.snapshot()
	if job.Status != StatusRunning || job.LeaseOwner != "worker-b" || store.completes != 0 || store.failures != 0 {
		t.Fatalf("lost owner was mutated = %#v completes:%d failures:%d", job, store.completes, store.failures)
	}
	if len(observer.failures) != 1 || observer.failures[0].Code != CodeLeaseLost || observer.failures[0].JobID != job.ID || observer.failures[0].Attempt != 1 || observer.failures[0].Dead {
		t.Fatalf("lease-loss observation = %#v", observer.failures)
	}
}

func TestRunnerLeaseLossDoesNotWaitForHandlerThatIgnoresCancellation(t *testing.T) {
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "stuck", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 3})
	started := make(chan struct{})
	release := make(chan struct{})
	runner := NewRunner(store, map[string]Handler{"stuck": stubHandler{kind: "stuck", handle: func(context.Context, Job) error {
		close(started)
		<-release
		return nil
	}}}, "worker-a", time.Minute, time.Millisecond)
	heartbeats := make(chan time.Time, 1)
	runner.heartbeatTicks = func(time.Duration) (<-chan time.Time, func()) { return heartbeats, func() {} }
	done := make(chan error, 1)
	go func() {
		_, err := runner.RunOnce(context.Background())
		done <- err
	}()
	<-started
	store.loseLease("worker-b")
	heartbeats <- time.Now()
	select {
	case err := <-done:
		if err != nil {
			close(release)
			t.Fatal(err)
		}
	case <-time.After(40 * time.Millisecond):
		close(release)
		<-done
		t.Fatal("lease-loss path waited for a cancellation-ignoring handler")
	}
	close(release)
	if job := store.snapshot(); job.LeaseOwner != "worker-b" || store.completes != 0 || store.failures != 0 {
		t.Fatalf("abandoned handler mutated reclaimed job = %#v completes:%d failures:%d", job, store.completes, store.failures)
	}
}

func TestRunnerFailureObserverReceivesSanitizedStableFields(t *testing.T) {
	now := time.Date(2026, 8, 11, 8, 0, 0, 0, time.UTC)
	jobID := uuid.New()
	store := newMemoryStore(Job{ID: jobID, Kind: "import", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 1})
	observer := &recordingFailureObserver{}
	runner := testRunner(store, now, stubHandler{kind: "import", handle: func(context.Context, Job) error { return errors.New("private raw workbook cell") }})
	runner.failureObserver = observer

	if worked, err := runner.RunOnce(context.Background()); err != nil || !worked {
		t.Fatalf("RunOnce = %v, %v", worked, err)
	}
	if len(observer.failures) != 1 {
		t.Fatalf("failure observations = %#v", observer.failures)
	}
	got := observer.failures[0]
	if got.JobID != jobID || got.Kind != "import" || got.Attempt != 1 || got.Code != CodeHandlerFailed || !got.Dead || got.Outcome != OutcomeDead || got.Duration < 0 {
		t.Fatalf("sanitized observation = %#v", got)
	}
}

func TestRunnerLeavesExpiredMaxAttemptObservationToDurableOutbox(t *testing.T) {
	now := time.Date(2026, 8, 11, 8, 0, 0, 0, time.UTC)
	expired := now.Add(-time.Second)
	jobID := uuid.New()
	store := newMemoryStore(Job{
		ID: jobID, Kind: "poi_import.process", Payload: json.RawMessage(`{}`), Status: StatusRunning,
		Attempts: 3, MaxAttempts: 3, LeaseOwner: "lost-worker", LeaseExpiresAt: &expired,
	})
	observer := &recordingFailureObserver{}
	runner := testRunner(store, now)
	runner.failureObserver = observer

	if worked, err := runner.RunOnce(context.Background()); err != nil || !worked {
		t.Fatalf("first sweep = %v, %v", worked, err)
	}
	if worked, err := runner.RunOnce(context.Background()); err != nil || worked {
		t.Fatalf("second sweep = %v, %v; want no repeated work", worked, err)
	}
	if len(observer.failures) != 0 {
		t.Fatalf("runner emitted non-durable sweep observations = %#v", observer.failures)
	}
}

func TestRunnerForceStopCancelsHandlerAndPersistsFailure(t *testing.T) {
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "forced", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 3})
	started := make(chan struct{})
	runner := NewRunner(store, map[string]Handler{"forced": stubHandler{kind: "forced", handle: func(ctx context.Context, _ Job) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}}}, "worker-a", time.Minute, time.Millisecond)
	done := make(chan error, 1)
	go func() {
		_, err := runner.RunOnce(context.Background())
		done <- err
	}()
	<-started
	forceCtx, cancelForce := context.WithTimeout(context.Background(), time.Second)
	defer cancelForce()
	runner.ForceStop(forceCtx)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if job := store.snapshot(); job.Status != StatusFailed || job.LastErrorCode != CodeHandlerCanceled {
		t.Fatalf("force-stopped job = %#v", job)
	}
}

func TestRunnerForceStopIsConcurrentAndBoundsCancellationIgnoringHandler(t *testing.T) {
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "stuck", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 1})
	started := make(chan struct{})
	release := make(chan struct{})
	runner := NewRunner(store, map[string]Handler{"stuck": stubHandler{kind: "stuck", handle: func(context.Context, Job) error {
		close(started)
		<-release
		return nil
	}}}, "worker-a", time.Second, time.Millisecond)
	done := make(chan error, 1)
	go func() {
		_, err := runner.RunOnce(context.Background())
		done <- err
	}()
	<-started
	forceCtx, cancelForce := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancelForce()
	startedAt := time.Now()
	var callers sync.WaitGroup
	for range 8 {
		callers.Add(1)
		go func() {
			defer callers.Done()
			runner.ForceStop(forceCtx)
		}()
	}
	callers.Wait()
	select {
	case err := <-done:
		if err != nil {
			close(release)
			t.Fatal(err)
		}
	case <-time.After(100 * time.Millisecond):
		close(release)
		<-done
		t.Fatal("force cleanup exceeded its supplied deadline")
	}
	close(release)
	if elapsed := time.Since(startedAt); elapsed > 100*time.Millisecond {
		t.Fatalf("force cleanup took %s", elapsed)
	}
	if job := store.snapshot(); job.Status != StatusDead || job.LastErrorCode != CodeHandlerCanceled || store.failures != 1 {
		t.Fatalf("bounded force result = %#v failures:%d", job, store.failures)
	}
}

func TestRunnerLeavesJobRunningWhenHandlerCompensationExhaustsShutdownBudget(t *testing.T) {
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "stuck-cleanup", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 1})
	handlerStarted := make(chan struct{})
	cleanupStarted := make(chan struct{})
	cleanupRelease := make(chan struct{})
	runner := NewRunner(store, map[string]Handler{"stuck-cleanup": stubHandler{kind: "stuck-cleanup", handle: func(ctx context.Context, _ Job) error {
		close(handlerStarted)
		<-ctx.Done()
		cleanupCtx, finish := BeginHandlerCleanup(ctx, 10*time.Second)
		close(cleanupStarted)
		<-cleanupRelease
		outcome := ctx.Err()
		finish(cleanupCtx.Err(), outcome)
		return outcome
	}}}, "worker-a", time.Second, time.Millisecond)
	done := make(chan error, 1)
	go func() {
		_, err := runner.RunOnce(context.Background())
		done <- err
	}()
	<-handlerStarted
	forceCtx, cancelForce := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancelForce()
	startedAt := time.Now()
	runner.ForceStop(forceCtx)
	<-cleanupStarted
	select {
	case err := <-done:
		if err != nil {
			close(cleanupRelease)
			t.Fatal(err)
		}
	case <-time.After(120 * time.Millisecond):
		close(cleanupRelease)
		<-done
		t.Fatal("runner exceeded the shared shutdown budget")
	}
	if elapsed := time.Since(startedAt); elapsed > 120*time.Millisecond {
		close(cleanupRelease)
		t.Fatalf("runner shutdown took %s", elapsed)
	}
	if job := store.snapshot(); job.Status != StatusRunning || store.failures != 0 || store.completes != 0 {
		close(cleanupRelease)
		t.Fatalf("expired cleanup budget terminalized job = %#v completes:%d failures:%d", job, store.completes, store.failures)
	}
	close(cleanupRelease)
}

func TestRunnerLeavesJobRunningWhenHandlerCleanupReturnsDeadlineError(t *testing.T) {
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "expired-cleanup", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 1})
	handlerStarted := make(chan struct{})
	cleanupFinished := make(chan struct{})
	releaseHandler := make(chan struct{})
	defer close(releaseHandler)
	runner := NewRunner(store, map[string]Handler{"expired-cleanup": stubHandler{kind: "expired-cleanup", handle: func(ctx context.Context, _ Job) error {
		close(handlerStarted)
		<-ctx.Done()
		cleanupCtx, finish := BeginHandlerCleanup(ctx, 10*time.Second)
		<-cleanupCtx.Done()
		err := cleanupCtx.Err()
		outcome := CleanupIncomplete(err)
		finish(err, outcome)
		close(cleanupFinished)
		<-releaseHandler
		return outcome
	}}}, "worker-a", time.Second, time.Millisecond)
	done := make(chan error, 1)
	go func() {
		_, err := runner.RunOnce(context.Background())
		done <- err
	}()
	<-handlerStarted
	forceCtx, cancelForce := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancelForce()
	runner.ForceStop(forceCtx)
	<-cleanupFinished
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if job := store.snapshot(); job.Status != StatusRunning || store.failures != 0 || store.completes != 0 {
		t.Fatalf("incomplete cleanup terminalized job = %#v completes:%d failures:%d", job, store.completes, store.failures)
	}
}

func TestRunnerUsesPublishedHandlerOutcomeWhenCleanupFinishesBeforeHandlerReturns(t *testing.T) {
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "finished-cleanup", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 1})
	handlerStarted := make(chan struct{})
	cleanupFinished := make(chan struct{})
	releaseHandler := make(chan struct{})
	defer close(releaseHandler)
	original := errors.New("object unavailable during shutdown")
	runner := NewRunner(store, map[string]Handler{"finished-cleanup": stubHandler{kind: "finished-cleanup", handle: func(ctx context.Context, _ Job) error {
		close(handlerStarted)
		<-ctx.Done()
		_, finish := BeginHandlerCleanup(ctx, 10*time.Second)
		finish(nil, original)
		close(cleanupFinished)
		<-releaseHandler
		return original
	}}}, "worker-a", time.Second, time.Millisecond)
	done := make(chan error, 1)
	go func() {
		_, err := runner.RunOnce(context.Background())
		done <- err
	}()
	<-handlerStarted
	forceCtx, cancelForce := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancelForce()
	runner.ForceStop(forceCtx)
	<-cleanupFinished
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if job := store.snapshot(); job.Status != StatusDead || job.LastErrorCode != CodeHandlerFailed || store.failures != 1 || store.completes != 0 {
		t.Fatalf("published cleanup outcome = %#v completes:%d failures:%d", job, store.completes, store.failures)
	}
}

func TestRunnerKeepsCanceledForceBudgetAsEarliestShutdown(t *testing.T) {
	runner := &Runner{}
	forceCtx, cancelForce := context.WithCancel(context.Background())
	cancelForce()
	runner.ForceStop(forceCtx)

	laterCtx, cancelLater := context.WithTimeout(context.Background(), time.Second)
	defer cancelLater()
	runner.Quiesce(laterCtx)

	if err := runner.operationBase(context.Background()).Err(); !errors.Is(err, context.Canceled) {
		t.Fatalf("shutdown budget error = %v, want context.Canceled", err)
	}
}

func TestRunnerForceStopWhileClaimReturnsCancelsTheClaimedAttempt(t *testing.T) {
	base := newMemoryStore(Job{ID: uuid.New(), Kind: "claim-gap", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 1})
	store := &gatedClaimStore{memoryStore: base, committed: make(chan struct{}), release: make(chan struct{})}
	handlerStarted := make(chan struct{})
	handlerCanceled := make(chan struct{})
	handlerRelease := make(chan struct{})
	runner := NewRunner(store, map[string]Handler{"claim-gap": stubHandler{kind: "claim-gap", handle: func(ctx context.Context, _ Job) error {
		close(handlerStarted)
		select {
		case <-ctx.Done():
			close(handlerCanceled)
			return ctx.Err()
		case <-handlerRelease:
			return nil
		}
	}}}, "worker-a", time.Second, time.Millisecond)
	done := make(chan error, 1)
	go func() {
		_, err := runner.RunOnce(context.Background())
		done <- err
	}()

	<-store.committed
	forceCtx, cancelForce := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancelForce()
	runner.ForceStop(forceCtx)
	close(store.release)

	select {
	case <-handlerStarted:
	case <-time.After(100 * time.Millisecond):
		close(handlerRelease)
		<-done
		t.Fatal("claimed handler did not start after the claim returned")
	}
	select {
	case <-handlerCanceled:
	case <-time.After(100 * time.Millisecond):
		close(handlerRelease)
		<-done
		t.Fatal("force stop was lost between committed claim and active-attempt registration")
	}
	close(handlerRelease)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if job := base.snapshot(); job.Status != StatusDead || job.LastErrorCode != CodeHandlerCanceled || base.failures != 1 {
		t.Fatalf("claim-gap force result = %#v failures:%d", job, base.failures)
	}
}

func TestRunnerExternalCancellationDrainsActiveHandlerBeforeReturning(t *testing.T) {
	store := newMemoryStore(Job{ID: uuid.New(), Kind: "drain", Payload: json.RawMessage(`{}`), Status: StatusPending, MaxAttempts: 3})
	started := make(chan struct{})
	release := make(chan struct{})
	handlerCanceled := make(chan struct{}, 1)
	runner := NewRunner(store, map[string]Handler{"drain": stubHandler{kind: "drain", handle: func(ctx context.Context, _ Job) error {
		close(started)
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			handlerCanceled <- struct{}{}
			return ctx.Err()
		}
	}}}, "worker-a", time.Second, time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runner.Run(ctx) }()
	<-started
	cancel()
	select {
	case <-handlerCanceled:
		t.Fatal("external cancellation reached active handler before drain deadline")
	case err := <-done:
		t.Fatalf("runner returned before active handler drained: %v", err)
	case <-time.After(25 * time.Millisecond):
	}
	close(release)
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("drained Run error = %v, want context.Canceled", err)
	}
	if job := store.snapshot(); job.Status != StatusSucceeded {
		t.Fatalf("drained job = %#v", job)
	}
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type memoryStore struct {
	mu        sync.Mutex
	job       Job
	hasJob    bool
	clock     time.Time
	claims    int
	renewals  int
	completes int
	failures  int
}

type gatedClaimStore struct {
	*memoryStore
	committed chan struct{}
	release   chan struct{}
	once      sync.Once
}

func (s *gatedClaimStore) Claim(ctx context.Context, owner string, now time.Time, lease time.Duration) (Job, bool, error) {
	job, claimed, err := s.memoryStore.Claim(ctx, owner, now, lease)
	s.once.Do(func() { close(s.committed) })
	<-s.release
	return job, claimed, err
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

func (s *memoryStore) SweepExpired(_ context.Context, now time.Time) ([]Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hasJob || s.job.Status != StatusRunning || s.job.LeaseExpiresAt == nil || s.job.LeaseExpiresAt.After(now) || s.job.Attempts < s.job.MaxAttempts {
		return nil, nil
	}
	s.job.Status = StatusDead
	s.job.LeaseOwner, s.job.LeaseExpiresAt = "", nil
	s.job.LastErrorCode = CodeLeaseExpiredMaxAttempts
	s.job.CompletedAt = &now
	s.job.UpdatedAt = now
	return []Job{s.job}, nil
}

func (s *memoryStore) Complete(_ context.Context, id uuid.UUID, owner string, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.job.ID != id || s.job.LeaseOwner != owner || s.job.Status != StatusRunning || s.job.LeaseExpiresAt == nil || !s.job.LeaseExpiresAt.After(now) {
		return false, nil
	}
	s.completes++
	s.job.Status, s.job.LeaseOwner, s.job.LeaseExpiresAt = StatusSucceeded, "", nil
	s.job.CompletedAt = &now
	return true, nil
}

func (s *memoryStore) Renew(_ context.Context, id uuid.UUID, owner string, now time.Time, lease time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.job.ID != id || s.job.LeaseOwner != owner || s.job.Status != StatusRunning || s.job.LeaseExpiresAt == nil || !s.job.LeaseExpiresAt.After(now) {
		return false, nil
	}
	s.renewals++
	expires := now.Add(lease)
	s.job.LeaseExpiresAt = &expires
	return true, nil
}

func (s *memoryStore) renewalCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.renewals
}

func (s *memoryStore) loseLease(owner string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.job.LeaseOwner = owner
}

func (s *memoryStore) Fail(_ context.Context, id uuid.UUID, owner string, now, availableAt time.Time, code string, permanent bool) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.job.ID != id || s.job.LeaseOwner != owner || s.job.Status != StatusRunning {
		return false, nil
	}
	s.failures++
	s.job.Status = StatusFailed
	if permanent || s.job.Attempts >= s.job.MaxAttempts {
		s.job.Status = StatusDead
	}
	s.job.LeaseOwner, s.job.LeaseExpiresAt = "", nil
	s.job.AvailableAt, s.job.LastErrorCode = availableAt, code
	s.job.UpdatedAt = now
	return true, nil
}

type recordingFailureObserver struct{ failures []Observation }

func (o *recordingFailureObserver) ObserveJobFailure(_ context.Context, failure Observation) {
	o.failures = append(o.failures, failure)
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
