package bootstrap

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/cutimgboy/travel-china/backend/internal/platform/outbox"
	"github.com/google/uuid"
)

func TestWorkerRunsDispatcherAndRunnerUntilCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan string, 3)
	dispatcher := &workerComponentStub{name: "dispatcher", started: started}
	runner := &workerComponentStub{name: "runner", started: started}
	maintenance := &workerComponentStub{name: "maintenance", started: started}
	closed := 0
	worker := &Worker{dispatcher: dispatcher, runner: runner, maintenance: maintenance, shutdownTimeout: time.Second, closeDB: func() { closed++ }}
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()
	seen := map[string]bool{<-started: true, <-started: true, <-started: true}
	if !seen["dispatcher"] || !seen["runner"] || !seen["maintenance"] {
		t.Fatalf("started components = %#v", seen)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run cancellation error = %v", err)
	}
	if dispatcher.stops != 1 || runner.stops != 1 || maintenance.stops != 1 {
		t.Fatalf("component stops = dispatcher:%d runner:%d maintenance:%d", dispatcher.stops, runner.stops, maintenance.stops)
	}
	if closed != 1 {
		t.Fatalf("database closes = %d, want 1", closed)
	}
}

func TestWorkerBoundsShutdownWhenPeerIgnoresCancellation(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	runner := workerLoopFunc(func(context.Context) error {
		close(started)
		<-release
		return nil
	})
	closeStarted := make(chan struct{}, 1)
	worker := &Worker{
		dispatcher: &workerComponentStub{name: "dispatcher", started: make(chan string, 1), runErr: errors.New("dispatch failed")},
		runner:     runner, shutdownTimeout: 25 * time.Millisecond, closeDB: func() { closeStarted <- struct{}{} },
	}
	done := make(chan error, 1)
	startedAt := time.Now()
	go func() { done <- worker.Run(context.Background()) }()
	<-started
	select {
	case err := <-done:
		if !errors.Is(err, ErrWorkerShutdownTimeout) || !strings.Contains(err.Error(), "dispatch failed") {
			t.Fatalf("Run error = %v, want dispatch failure and shutdown timeout", err)
		}
		if elapsed := time.Since(startedAt); elapsed > 200*time.Millisecond {
			t.Fatalf("bounded shutdown took %s", elapsed)
		}
	case <-time.After(200 * time.Millisecond):
		close(release)
		<-done
		t.Fatal("Run did not honor shutdown timeout while peer ignored cancellation")
	}
	close(release)
	select {
	case <-closeStarted:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("database close was not started")
	}
}

func TestWorkerExternalCancellationDrainsRunnerUntilShutdownDeadline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	release := make(chan struct{})
	runner := &forceStopWorkerLoopStub{started: started, release: release}
	worker := &Worker{
		dispatcher: &workerComponentStub{name: "dispatcher", started: make(chan string, 1)},
		runner:     runner, shutdownTimeout: time.Second, closeDB: func() {},
	}
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()
	<-started
	cancel()
	select {
	case err := <-done:
		t.Fatalf("worker returned before active handler drained: %v", err)
	case <-time.After(25 * time.Millisecond):
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("drained worker error = %v", err)
	}
	if runner.forceCalls != 0 {
		t.Fatalf("drain forced before deadline: %d", runner.forceCalls)
	}
}

func TestWorkerForcesRunnerAtShutdownDeadline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	runner := &forceStopWorkerLoopStub{started: started, release: make(chan struct{})}
	closeStarted := make(chan struct{}, 1)
	worker := &Worker{
		dispatcher: &workerComponentStub{name: "dispatcher", started: make(chan string, 1)},
		runner:     runner, shutdownTimeout: 25 * time.Millisecond, closeDB: func() { closeStarted <- struct{}{} },
	}
	done := make(chan error, 1)
	startedAt := time.Now()
	go func() { done <- worker.Run(ctx) }()
	<-started
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, ErrWorkerShutdownTimeout) {
			t.Fatalf("forced shutdown error = %v, want timeout", err)
		}
		if elapsed := time.Since(startedAt); elapsed > 45*time.Millisecond {
			t.Fatalf("forced shutdown used more than one 25ms budget: %s", elapsed)
		}
	case <-time.After(45 * time.Millisecond):
		t.Fatal("forced shutdown exceeded bound")
	}
	select {
	case <-closeStarted:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("forced shutdown did not start database close")
	}
	if runner.forceCalls != 1 {
		t.Fatalf("forced shutdown calls = %d", runner.forceCalls)
	}
}

func TestWorkerUsesOneShutdownDeadlineForLoopDrainAndDatabaseClose(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	drainDelay := 18 * time.Millisecond
	runner := workerLoopFunc(func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		time.Sleep(drainDelay)
		return ctx.Err()
	})
	closeRelease := make(chan struct{})
	worker := &Worker{
		dispatcher:      &workerComponentStub{name: "dispatcher", started: make(chan string, 1)},
		runner:          runner,
		shutdownTimeout: 25 * time.Millisecond,
		closeDB:         func() { <-closeRelease },
	}
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()
	<-started
	startedAt := time.Now()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, ErrWorkerShutdownTimeout) {
			close(closeRelease)
			t.Fatalf("shared-deadline error = %v, want worker shutdown timeout", err)
		}
		if elapsed := time.Since(startedAt); elapsed > 45*time.Millisecond {
			close(closeRelease)
			t.Fatalf("loop drain and database close used separate budgets: %s", elapsed)
		}
	case <-time.After(45 * time.Millisecond):
		close(closeRelease)
		<-done
		t.Fatal("worker used another timeout budget for database close")
	}
	close(closeRelease)
}

func TestWorkerCloseHonorsContextAndClosesExactlyOnce(t *testing.T) {
	release := make(chan struct{})
	var mu sync.Mutex
	closeCalls := 0
	worker := &Worker{closeDB: func() {
		mu.Lock()
		closeCalls++
		mu.Unlock()
		<-release
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- worker.Close(ctx) }()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Close error = %v, want deadline exceeded", err)
		}
	case <-time.After(150 * time.Millisecond):
		close(release)
		<-done
		t.Fatal("Close blocked past its context deadline")
	}
	close(release)
	if err := worker.Close(context.Background()); err != nil {
		t.Fatalf("Close after release: %v", err)
	}
	if err := worker.Close(context.Background()); err != nil {
		t.Fatalf("repeated Close: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if closeCalls != 1 {
		t.Fatalf("database closes = %d, want exactly 1", closeCalls)
	}
}

func TestWorkerStopsPeerAndClosesDatabaseWhenLoopFails(t *testing.T) {
	started := make(chan string, 2)
	dispatcher := &workerComponentStub{name: "dispatcher", started: started, runErr: errors.New("dispatch failed")}
	runner := &workerComponentStub{name: "runner", started: started}
	closed := 0
	worker := &Worker{dispatcher: dispatcher, runner: runner, shutdownTimeout: time.Second, closeDB: func() { closed++ }}

	err := worker.Run(context.Background())
	if err == nil || err.Error() != "dispatch failed" {
		t.Fatalf("Run error = %v", err)
	}
	if runner.stops != 1 || closed != 1 {
		t.Fatalf("failure cleanup = runner stops:%d database closes:%d", runner.stops, closed)
	}
}

func TestRegisterWorkerHandlersExecutesImportAndReferenceHandlers(t *testing.T) {
	processor := &workerProcessorStub{}
	referenceStore := &workerReferenceStoreStub{}
	reconciler := poi.NewReferenceReconciler(referenceStore, 5)
	registry := jobs.NewRegistry()
	if err := registerWorkerHandlers(registry, processor, reconciler, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	batchID := uuid.New()
	if err := registry.Handlers()["poi_import.process"].Handle(context.Background(), jobs.Job{ID: uuid.New(), Attempts: 1, LeaseOwner: "worker-a", Payload: []byte(`{"batchId":"` + batchID.String() + `"}`)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Handlers()["reference.reconcile"].Handle(context.Background(), jobs.Job{ID: uuid.New()}); err != nil {
		t.Fatal(err)
	}
	if processor.calls != 1 || processor.batchID != batchID || referenceStore.calls != 1 {
		t.Fatalf("handler effects = processor:%d/%s reference:%d", processor.calls, processor.batchID, referenceStore.calls)
	}
}

func TestRegisterWorkerMappersAcceptsLegacyAndAdditivePayloadsButRejectsInvalidIdentity(t *testing.T) {
	registry := outbox.NewRegistry()
	if err := registerWorkerMappers(registry); err != nil {
		t.Fatal(err)
	}
	batchID := uuid.New()
	mapper := registry.Mappers()["poi_import.process.requested"]
	for _, test := range []struct {
		name    string
		payload []byte
		version string
	}{
		{name: "legacy v1", payload: []byte(`{"batchId":"` + batchID.String() + `"}`), version: importing.SchemaVersionV1},
		{name: "explicit version with additive field", payload: []byte(`{"batchId":"` + batchID.String() + `","parserVersion":"v7","trace":"additive"}`), version: "v7"},
	} {
		t.Run(test.name, func(t *testing.T) {
			spec, err := mapper.Map(outbox.Event{AggregateID: batchID, Payload: test.payload})
			if err != nil {
				t.Fatal(err)
			}
			if spec.Kind != "poi_import.process" || spec.DedupeKey != batchID.String()+":"+test.version || string(spec.Payload) != string(test.payload) {
				t.Fatalf("mapped spec = %#v", spec)
			}
		})
	}
	for _, invalid := range [][]byte{
		[]byte(`{"batchId":"` + uuid.NewString() + `","parserVersion":"v7"}`),
		[]byte(`{"batchId":"` + batchID.String() + `"}{"parserVersion":"v7"}`),
		[]byte(`{"batchId":`),
	} {
		if _, err := mapper.Map(outbox.Event{AggregateID: batchID, Payload: invalid}); err == nil {
			t.Fatalf("Map(%s) error = nil", invalid)
		}
	}
	deadJobID, deadEventID := uuid.New(), uuid.New()
	deadPayload := []byte(`{"jobId":"` + deadJobID.String() + `","kind":"poi_import.process","dedupeKey":"batch:v1","attempt":5,"code":"LEASE_EXPIRED_MAX_ATTEMPTS"}`)
	deadSpec, err := registry.Mappers()[jobs.DeadEventKind].Map(outbox.Event{
		ID: deadEventID, Kind: jobs.DeadEventKind, AggregateKind: "job", AggregateID: deadJobID, Payload: deadPayload,
	})
	if err != nil {
		t.Fatal(err)
	}
	if deadSpec.Kind != jobs.DeadObservationJobKind || deadSpec.DedupeKey != deadEventID.String() || string(deadSpec.Payload) != string(deadPayload) || deadSpec.MaxAttempts != 5 {
		t.Fatalf("dead observation spec = %#v", deadSpec)
	}
	if _, err := registry.Mappers()[jobs.DeadEventKind].Map(outbox.Event{
		ID: deadEventID, Kind: jobs.DeadEventKind, AggregateKind: "job", AggregateID: uuid.New(), Payload: deadPayload,
	}); err == nil {
		t.Fatal("dead observation mapper accepted mismatched aggregate identity")
	}
}

func TestSlogOutboxFailureObserverEmitsStructuredWarning(t *testing.T) {
	var output bytes.Buffer
	observer := newSlogOutboxFailureObserver(slog.New(slog.NewJSONHandler(&output, nil)))
	eventID := uuid.New()
	observer.ObserveOutboxDispatchFailure(context.Background(), outbox.DispatchFailure{
		EventID: eventID, EventKind: "poi_import.process.requested", Attempts: 3,
		ErrorCode: outbox.CodeMapperFailed, NextAttemptAt: time.Date(2026, 8, 11, 12, 0, 0, 0, time.UTC),
	})
	logged := output.String()
	for _, field := range []string{
		`"level":"WARN"`, `"msg":"outbox dispatch isolated"`, `"event_id":"` + eventID.String() + `"`,
		`"event_kind":"poi_import.process.requested"`, `"dispatch_attempts":3`, `"error_code":"MAPPER_FAILED"`, `"next_attempt_at":"2026-08-11T12:00:00Z"`,
	} {
		if !strings.Contains(logged, field) {
			t.Fatalf("structured warning %q missing from %s", field, logged)
		}
	}
}

type workerComponentStub struct {
	name    string
	started chan<- string
	mu      sync.Mutex
	stops   int
	runErr  error
}

type workerLoopFunc func(context.Context) error

func (run workerLoopFunc) Run(ctx context.Context) error { return run(ctx) }

type forceStopWorkerLoopStub struct {
	started    chan<- struct{}
	release    chan struct{}
	forceOnce  sync.Once
	forceCalls int
}

func (r *forceStopWorkerLoopStub) Run(ctx context.Context) error {
	close(r.started)
	<-r.release
	return ctx.Err()
}

func (r *forceStopWorkerLoopStub) ForceStop(context.Context) {
	r.forceCalls++
	r.forceOnce.Do(func() { close(r.release) })
}

func (c *workerComponentStub) Run(ctx context.Context) error {
	c.started <- c.name
	if c.runErr != nil {
		return c.runErr
	}
	<-ctx.Done()
	c.mu.Lock()
	c.stops++
	c.mu.Unlock()
	return ctx.Err()
}

type workerProcessorStub struct {
	batchID uuid.UUID
	calls   int
}

func (p *workerProcessorStub) ProcessBatch(_ context.Context, batchID uuid.UUID, _ importing.ProcessAttempt) error {
	p.batchID, p.calls = batchID, p.calls+1
	return nil
}

type workerReferenceStoreStub struct{ calls int }

func (s *workerReferenceStoreStub) FindOrphans(context.Context, int) ([]poi.OrphanFinding, error) {
	s.calls++
	return nil, nil
}

var _ importing.BatchProcessor = (*workerProcessorStub)(nil)
