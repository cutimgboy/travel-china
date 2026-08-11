package bootstrap

import (
	"bytes"
	"context"
	"errors"
	"fmt"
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

func TestWorkerBoundsDrainedHandlerFinalizationBeforeDatabaseClose(t *testing.T) {
	const shutdownTimeout = 100 * time.Millisecond
	store := newShutdownFinalizationStore()
	handlerStarted := make(chan struct{})
	handlerRelease := make(chan struct{})
	runner := jobs.NewRunner(store, map[string]jobs.Handler{"drain-finalize": stubJobHandler{kind: "drain-finalize", handle: func(context.Context, jobs.Job) error {
		close(handlerStarted)
		<-handlerRelease
		return nil
	}}}, "worker-a", 3*time.Second, time.Millisecond)
	closeAfterTerminal := make(chan bool, 1)
	worker := &Worker{
		dispatcher:      &workerComponentStub{name: "dispatcher", started: make(chan string, 1)},
		runner:          runner,
		shutdownTimeout: shutdownTimeout,
		closeDB: func() {
			select {
			case <-store.terminalReturned:
				closeAfterTerminal <- true
			default:
				closeAfterTerminal <- false
			}
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()
	<-handlerStarted
	canceledAt := time.Now()
	cancel()
	time.Sleep(10 * time.Millisecond)
	close(handlerRelease)

	operation := <-store.terminalStarted
	var failures []string
	if !operation.hasDeadline || operation.deadline.After(canceledAt.Add(shutdownTimeout+20*time.Millisecond)) {
		failures = append(failures, fmt.Sprintf("terminal operation deadline = %v/%v, want no later than the Worker shared deadline", operation.deadline, operation.hasDeadline))
	}
	select {
	case <-done:
	case <-time.After(250 * time.Millisecond):
		close(store.terminalRelease)
		<-done
		t.Fatal("Worker exceeded its shared shutdown deadline")
	}
	if after := <-closeAfterTerminal; !after {
		failures = append(failures, "database close started before the terminal operation returned")
	}
	close(store.terminalRelease)
	if len(failures) != 0 {
		t.Fatal(strings.Join(failures, "; "))
	}
}

func TestWorkerRebudgetsInFlightRenewBeforeClosingDatabase(t *testing.T) {
	const shutdownTimeout = 40 * time.Millisecond
	store := newShutdownRenewStore()
	handlerStarted := make(chan struct{})
	handlerCanceled := make(chan struct{})
	inner := jobs.NewRunner(store, map[string]jobs.Handler{"renew-shutdown": stubJobHandler{kind: "renew-shutdown", handle: func(ctx context.Context, _ jobs.Job) error {
		close(handlerStarted)
		<-ctx.Done()
		close(handlerCanceled)
		return ctx.Err()
	}}}, "worker-a", 300*time.Millisecond, time.Millisecond)
	runner := &observedJobsRunner{runner: inner, returned: make(chan struct{})}
	closeAfterRunner := make(chan bool, 1)
	worker := &Worker{
		dispatcher:      &workerComponentStub{name: "dispatcher", started: make(chan string, 1)},
		runner:          runner,
		shutdownTimeout: shutdownTimeout,
		closeDB: func() {
			select {
			case <-runner.returned:
				closeAfterRunner <- true
			default:
				closeAfterRunner <- false
			}
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()
	<-handlerStarted
	select {
	case <-store.renewStarted:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("heartbeat renew did not start")
	}
	canceledAt := time.Now()
	cancel()

	var failures []string
	select {
	case <-store.renewReturned:
	case <-time.After(shutdownTimeout + 20*time.Millisecond):
		failures = append(failures, "in-flight Renew retained its pre-shutdown operation budget")
	}
	select {
	case <-done:
	case <-time.After(shutdownTimeout + 100*time.Millisecond):
		t.Fatal("Worker exceeded its shutdown bound while Renew was in flight")
	}
	if elapsed := time.Since(canceledAt); elapsed > shutdownTimeout+100*time.Millisecond {
		failures = append(failures, fmt.Sprintf("Worker shutdown took %s", elapsed))
	}
	if after := <-closeAfterRunner; !after {
		failures = append(failures, "database close started before Runner returned from the rebudgeted Renew")
	}
	select {
	case <-handlerCanceled:
	case <-time.After(200 * time.Millisecond):
		failures = append(failures, "forced shutdown did not cancel the handler after Renew rebudget")
	}
	select {
	case <-store.renewReturned:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("pre-shutdown Renew never returned")
	}
	if len(failures) != 0 {
		t.Fatal(strings.Join(failures, "; "))
	}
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
	deadOccurredAt := time.Date(2026, 8, 11, 17, 0, 0, 123000, time.UTC)
	deadPayload := []byte(`{"eventId":"` + deadEventID.String() + `","occurredAt":"` + deadOccurredAt.Format(time.RFC3339Nano) + `","jobId":"` + deadJobID.String() + `","kind":"poi_import.process","dedupeKey":"batch:v1","attempt":5,"code":"LEASE_EXPIRED_MAX_ATTEMPTS"}`)
	deadSpec, err := registry.Mappers()[jobs.DeadEventKind].Map(outbox.Event{
		ID: deadEventID, Kind: jobs.DeadEventKind, AggregateKind: "job", AggregateID: deadJobID, Payload: deadPayload, OccurredAt: deadOccurredAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	if deadSpec.Kind != jobs.DeadObservationJobKind || deadSpec.DedupeKey != deadEventID.String() || string(deadSpec.Payload) != string(deadPayload) || deadSpec.MaxAttempts != 5 {
		t.Fatalf("dead observation spec = %#v", deadSpec)
	}
	if _, err := registry.Mappers()[jobs.DeadEventKind].Map(outbox.Event{
		ID: deadEventID, Kind: jobs.DeadEventKind, AggregateKind: "job", AggregateID: uuid.New(), Payload: deadPayload, OccurredAt: deadOccurredAt,
	}); err == nil {
		t.Fatal("dead observation mapper accepted mismatched aggregate identity")
	}
	if _, err := registry.Mappers()[jobs.DeadEventKind].Map(outbox.Event{
		ID: uuid.New(), Kind: jobs.DeadEventKind, AggregateKind: "job", AggregateID: deadJobID, Payload: deadPayload, OccurredAt: deadOccurredAt,
	}); err == nil {
		t.Fatal("dead observation mapper accepted mismatched occurrence event identity")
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

type terminalOperationStart struct {
	deadline    time.Time
	hasDeadline bool
}

type shutdownFinalizationStore struct {
	mu               sync.Mutex
	job              jobs.Job
	claimed          bool
	terminalStarted  chan terminalOperationStart
	terminalReturned chan struct{}
	terminalRelease  chan struct{}
	returnOnce       sync.Once
}

func newShutdownFinalizationStore() *shutdownFinalizationStore {
	return &shutdownFinalizationStore{
		job:             jobs.Job{ID: uuid.New(), Kind: "drain-finalize", Status: jobs.StatusPending, MaxAttempts: 1},
		terminalStarted: make(chan terminalOperationStart, 1), terminalReturned: make(chan struct{}), terminalRelease: make(chan struct{}),
	}
}

func (*shutdownFinalizationStore) SweepExpired(context.Context, time.Time) ([]jobs.Job, error) {
	return nil, nil
}

func (s *shutdownFinalizationStore) Claim(_ context.Context, owner string, now time.Time, lease time.Duration) (jobs.Job, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.claimed {
		return jobs.Job{}, false, nil
	}
	s.claimed = true
	s.job.Status = jobs.StatusRunning
	s.job.Attempts = 1
	s.job.LeaseOwner = owner
	expires := now.Add(lease)
	s.job.LeaseExpiresAt = &expires
	return s.job, true, nil
}

func (*shutdownFinalizationStore) Renew(context.Context, uuid.UUID, string, time.Time, time.Duration) (bool, error) {
	return true, nil
}

func (s *shutdownFinalizationStore) Complete(ctx context.Context, _ uuid.UUID, _ string, _ time.Time) (bool, error) {
	deadline, ok := ctx.Deadline()
	s.terminalStarted <- terminalOperationStart{deadline: deadline, hasDeadline: ok}
	var err error
	select {
	case <-ctx.Done():
		err = ctx.Err()
	case <-s.terminalRelease:
	}
	s.returnOnce.Do(func() { close(s.terminalReturned) })
	return err == nil, err
}

func (*shutdownFinalizationStore) Fail(context.Context, uuid.UUID, string, time.Time, time.Time, string, bool) (bool, error) {
	return false, errors.New("unexpected failure finalization")
}

type stubJobHandler struct {
	kind   string
	handle func(context.Context, jobs.Job) error
}

func (h stubJobHandler) Kind() string { return h.kind }

func (h stubJobHandler) Handle(ctx context.Context, job jobs.Job) error { return h.handle(ctx, job) }

type observedJobsRunner struct {
	runner   *jobs.Runner
	returned chan struct{}
}

func (r *observedJobsRunner) Run(ctx context.Context) error {
	defer close(r.returned)
	return r.runner.Run(ctx)
}

func (r *observedJobsRunner) Quiesce(ctx context.Context) {
	if quiescer, ok := any(r.runner).(interface{ Quiesce(context.Context) }); ok {
		quiescer.Quiesce(ctx)
	}
}

func (r *observedJobsRunner) ForceStop(ctx context.Context) { r.runner.ForceStop(ctx) }

type shutdownRenewStore struct {
	mu            sync.Mutex
	job           jobs.Job
	claimed       bool
	renewStarted  chan struct{}
	renewReturned chan struct{}
	renewOnce     sync.Once
	returnOnce    sync.Once
}

func newShutdownRenewStore() *shutdownRenewStore {
	return &shutdownRenewStore{
		job:          jobs.Job{ID: uuid.New(), Kind: "renew-shutdown", Status: jobs.StatusPending, MaxAttempts: 1},
		renewStarted: make(chan struct{}), renewReturned: make(chan struct{}),
	}
}

func (*shutdownRenewStore) SweepExpired(context.Context, time.Time) ([]jobs.Job, error) {
	return nil, nil
}

func (s *shutdownRenewStore) Claim(_ context.Context, owner string, now time.Time, lease time.Duration) (jobs.Job, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.claimed {
		return jobs.Job{}, false, nil
	}
	s.claimed = true
	s.job.Status = jobs.StatusRunning
	s.job.Attempts = 1
	s.job.LeaseOwner = owner
	expires := now.Add(lease)
	s.job.LeaseExpiresAt = &expires
	return s.job, true, nil
}

func (s *shutdownRenewStore) Renew(ctx context.Context, _ uuid.UUID, _ string, _ time.Time, _ time.Duration) (bool, error) {
	s.renewOnce.Do(func() { close(s.renewStarted) })
	<-ctx.Done()
	s.returnOnce.Do(func() { close(s.renewReturned) })
	return false, ctx.Err()
}

func (*shutdownRenewStore) Complete(context.Context, uuid.UUID, string, time.Time) (bool, error) {
	return false, errors.New("unexpected completion while shutdown forces the handler")
}

func (*shutdownRenewStore) Fail(context.Context, uuid.UUID, string, time.Time, time.Time, string, bool) (bool, error) {
	return true, nil
}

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
