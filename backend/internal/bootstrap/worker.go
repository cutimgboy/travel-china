package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/adapters/objectstore"
	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	contentpostgres "github.com/cutimgboy/travel-china/backend/internal/content/postgres"
	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	jobspostgres "github.com/cutimgboy/travel-china/backend/internal/platform/jobs/postgres"
	"github.com/cutimgboy/travel-china/backend/internal/platform/outbox"
	outboxpostgres "github.com/cutimgboy/travel-china/backend/internal/platform/outbox/postgres"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
)

const (
	workerPollInterval           = 500 * time.Millisecond
	importMaxFileBytes     int64 = 32 << 20
	importMaxRows                = 10_000
	importMaxUnzippedBytes       = 64 << 20
)

type workerLoop interface {
	Run(context.Context) error
}

type workerHTTPServer struct {
	server          *http.Server
	shutdownTimeout time.Duration
}

func (server *workerHTTPServer) Run(ctx context.Context) error {
	if server == nil || server.server == nil {
		return errors.New("worker internal HTTP server is required")
	}
	result := make(chan error, 1)
	go func() { result <- server.server.ListenAndServe() }()
	select {
	case err := <-result:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), server.shutdownTimeout)
		defer cancel()
		shutdownErr := server.server.Shutdown(shutdownCtx)
		serveErr := <-result
		if errors.Is(serveErr, http.ErrServerClosed) {
			serveErr = nil
		}
		return errors.Join(ctx.Err(), shutdownErr, serveErr)
	}
}

var ErrWorkerShutdownTimeout = errors.New("worker shutdown timed out")

type Worker struct {
	DB              *pgxpool.Pool
	dispatcher      workerLoop
	runner          workerLoop
	maintenance     workerLoop
	internal        workerLoop
	InternalHandler http.Handler
	shutdownTimeout time.Duration
	closeDB         func()
	closeOnce       sync.Once
	closeDone       chan struct{}
}

type WorkerOption func(*workerOptions)

type workerOptions struct {
	referenceObserver poi.ReferenceOrphanObserver
}

func WithReferenceObserver(observer poi.ReferenceOrphanObserver) WorkerOption {
	return func(options *workerOptions) { options.referenceObserver = observer }
}

func BuildWorker(ctx context.Context, cfg Config, logger *slog.Logger) (*Worker, error) {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	client, err := objectstore.NewAWSClient(ctx, cfg.S3Endpoint, cfg.S3Region)
	if err != nil {
		pool.Close()
		return nil, err
	}
	worker, err := NewWorker(pool, objectstore.NewS3Store(client, cfg.S3Bucket), cfg.JobTimeout, cfg.ShutdownTimeout, logger)
	if err != nil {
		pool.Close()
		return nil, err
	}
	chain := middleware.Chain(logger, otel.GetTracerProvider(), otel.GetMeterProvider().Meter("travel-china/worker-http"), cfg.TrustedProxyCIDRs, cfg.RequestTimeout)
	worker.internal = &workerHTTPServer{
		server:          &http.Server{Addr: cfg.WorkerInternalAddr, Handler: chain(worker.InternalHandler)},
		shutdownTimeout: cfg.ShutdownTimeout,
	}
	return worker, nil
}

// NewWorker composes the production dispatcher, runner, stores, and handlers
// around caller-provided infrastructure. BuildWorker supplies the S3 adapter;
// integration tests use the same durable worker with an in-memory private store.
func NewWorker(pool *pgxpool.Pool, objects importing.ObjectStore, jobTimeout, shutdownTimeout time.Duration, logger *slog.Logger, optionFns ...WorkerOption) (*Worker, error) {
	if pool == nil || objects == nil {
		return nil, errors.New("worker database and private object store are required")
	}
	if jobTimeout <= 0 || shutdownTimeout <= 0 {
		return nil, errors.New("worker timeouts must be positive")
	}
	options := workerOptions{referenceObserver: newSlogReferenceObserver(logger)}
	for _, apply := range optionFns {
		if apply != nil {
			apply(&options)
		}
	}
	if options.referenceObserver == nil {
		options.referenceObserver = newSlogReferenceObserver(logger)
	}
	processor := importing.NewProcessor(
		contentpostgres.NewImportProcessingStore(pool),
		objects,
		importing.NewWorkbookParser(),
		contentpostgres.NewPOIService(pool, nil, nil, nil),
		importing.ProcessLimits{MaxFileBytes: importMaxFileBytes, MaxRows: importMaxRows, MaxUnzippedBytes: importMaxUnzippedBytes},
		nil,
	)
	reconciler := poi.NewReferenceReconciler(contentpostgres.NewReferenceStore(pool), 10)
	handlers := jobs.NewRegistry()
	if err := registerWorkerHandlers(handlers, processor, reconciler, options.referenceObserver); err != nil {
		return nil, err
	}
	mappers := outbox.NewRegistry()
	if err := registerWorkerMappers(mappers); err != nil {
		return nil, err
	}
	lease := jobTimeout
	jobStore := jobspostgres.NewStore(pool)
	outboxStore := outboxpostgres.NewStore(pool, newSlogOutboxFailureObserver(logger))
	metrics := newWorkerMetrics(pool.Ping)
	jobLogger := newSlogJobObserver(logger)
	maintenance := newMaintenanceLoop(jobStore, outboxStore, logger)
	maintenance.observeBacklog = metrics.SetOutboxBacklog
	return &Worker{
		DB:         pool,
		dispatcher: outbox.NewDispatcher(outboxStore, mappers, "outbox-"+uuid.NewString(), lease, workerPollInterval),
		runner: jobs.NewRunner(
			jobStore, handlers.Handlers(), "jobs-"+uuid.NewString(), lease, workerPollInterval,
			jobs.WithFailureObserver(jobLogger),
			jobs.WithOutcomeObserver(jobOutcomeObservers{metrics, jobLogger}),
		),
		maintenance:     maintenance,
		InternalHandler: newWorkerInternalRouter(pool.Ping, metrics.registry),
		shutdownTimeout: shutdownTimeout,
		closeDB:         pool.Close,
	}, nil
}

func registerWorkerHandlers(registry *jobs.Registry, processor importing.BatchProcessor, reconciler *poi.ReferenceReconciler, observer poi.ReferenceOrphanObserver) error {
	if registry == nil {
		return errors.New("job registry is required")
	}
	return errors.Join(
		registry.Register(importing.NewJobHandler(processor)),
		registry.Register(poi.NewReferenceJobHandler(reconciler, observer)),
	)
}

func registerWorkerMappers(registry *outbox.Registry) error {
	if registry == nil {
		return errors.New("outbox registry is required")
	}
	return registry.Register(outbox.MapperFunc{
		EventKind: "poi_import.process.requested",
		MapFunc:   mapImportProcessRequested,
	})
}

func mapImportProcessRequested(event outbox.Event) (jobs.Spec, error) {
	var payload struct {
		BatchID       string `json:"batchId"`
		ParserVersion string `json:"parserVersion"`
	}
	decoder := json.NewDecoder(bytes.NewReader(event.Payload))
	if err := decoder.Decode(&payload); err != nil {
		return jobs.Spec{}, fmt.Errorf("decode import process request: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return jobs.Spec{}, errors.New("decode import process request: trailing JSON value")
	}
	batchID, err := uuid.Parse(payload.BatchID)
	if err != nil || batchID == uuid.Nil || batchID != event.AggregateID {
		return jobs.Spec{}, errors.New("import process request batchId must match aggregate")
	}
	if payload.ParserVersion == "" {
		payload.ParserVersion = importing.SchemaVersionV1
	}
	return jobs.Spec{
		Kind: "poi_import.process", DedupeKey: batchID.String() + ":" + payload.ParserVersion,
		Payload: append([]byte(nil), event.Payload...), MaxAttempts: 5,
	}, nil
}

func (w *Worker) Run(ctx context.Context) error {
	if w.dispatcher == nil || w.runner == nil {
		return errors.New("worker dispatcher and runner are required")
	}
	type namedLoop struct {
		name string
		loop workerLoop
	}
	loops := []namedLoop{{name: "dispatcher", loop: w.dispatcher}, {name: "runner", loop: w.runner}}
	if w.maintenance != nil {
		loops = append(loops, namedLoop{name: "maintenance", loop: w.maintenance})
	}
	if w.internal != nil {
		loops = append(loops, namedLoop{name: "internal", loop: w.internal})
	}
	base := context.WithoutCancel(ctx)
	peerCtx, cancelPeers := context.WithCancel(base)
	runnerCtx, stopRunnerClaims := context.WithCancel(base)
	defer cancelPeers()
	defer stopRunnerClaims()
	results := make(chan error, len(loops))
	for _, item := range loops {
		item := item
		loopCtx := peerCtx
		if item.name == "runner" {
			loopCtx = runnerCtx
		}
		go func() { results <- item.loop.Run(loopCtx) }()
	}

	loopErrors := make([]error, 0, len(loops)+1)
	externalStop := false
	select {
	case err := <-results:
		loopErrors = append(loopErrors, err)
	case <-ctx.Done():
		externalStop = true
	}
	cancelPeers()
	stopRunnerClaims()
	if !externalStop {
		forceWorkerRunner(w.runner)
	}
	timedOut := !collectWorkerLoops(results, len(loops)-len(loopErrors), w.shutdownTimeout, &loopErrors)
	if timedOut {
		loopErrors = append(loopErrors, ErrWorkerShutdownTimeout)
		forceWorkerRunner(w.runner)
		_ = collectWorkerLoops(results, len(loops)-len(loopErrors)+1, w.shutdownTimeout, &loopErrors)
	}
	closeCtx, closeCancel := context.WithTimeout(context.Background(), w.shutdownTimeout)
	closeErr := w.Close(closeCtx)
	closeCancel()
	if externalStop && !timedOut && allCancellation(loopErrors) {
		return closeErr
	}
	joined := make([]error, 0, len(loopErrors)+1)
	for _, err := range loopErrors {
		joined = append(joined, nonCancellation(err))
	}
	joined = append(joined, closeErr)
	return errors.Join(joined...)
}

func collectWorkerLoops(results <-chan error, remaining int, timeout time.Duration, collected *[]error) bool {
	if remaining <= 0 {
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	for remaining > 0 {
		select {
		case err := <-results:
			*collected = append(*collected, err)
			remaining--
		case <-ctx.Done():
			return false
		}
	}
	return true
}

func forceWorkerRunner(loop workerLoop) {
	if forceable, ok := loop.(interface{ ForceStop() }); ok {
		forceable.ForceStop()
	}
}

func (w *Worker) Close(ctx context.Context) error {
	w.closeOnce.Do(func() {
		w.closeDone = make(chan struct{})
		go func() {
			defer close(w.closeDone)
			if w.closeDB != nil {
				w.closeDB()
			} else if w.DB != nil {
				w.DB.Close()
			}
		}()
	})
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("close worker database: %w", err)
	}
	select {
	case <-w.closeDone:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("close worker database: %w", ctx.Err())
	}
}

func isCancellation(err error) bool {
	if errors.Is(err, ErrWorkerShutdownTimeout) {
		return false
	}
	return err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func nonCancellation(err error) error {
	if isCancellation(err) {
		return nil
	}
	return err
}

func allCancellation(errs []error) bool {
	for _, err := range errs {
		if !isCancellation(err) {
			return false
		}
	}
	return true
}

type slogReferenceObserver struct{ logger *slog.Logger }

func newSlogReferenceObserver(logger *slog.Logger) poi.ReferenceOrphanObserver {
	if logger == nil {
		logger = slog.Default()
	}
	return slogReferenceObserver{logger: logger}
}

func (o slogReferenceObserver) ObserveReferenceOrphans(ctx context.Context, report poi.OrphanReport) {
	o.logger.InfoContext(ctx, "reference reconciliation completed", "orphan_total", report.Total)
	for _, family := range report.Families {
		o.logger.WarnContext(ctx, "reference orphans detected", "family", family.Family, "count", family.Count, "sample_ids", family.SampleIDs)
	}
}

var _ poi.ReferenceOrphanObserver = slogReferenceObserver{}

type slogOutboxFailureObserver struct{ logger *slog.Logger }

func newSlogOutboxFailureObserver(logger *slog.Logger) outbox.DispatchFailureObserver {
	if logger == nil {
		logger = slog.Default()
	}
	return slogOutboxFailureObserver{logger: logger}
}

func (o slogOutboxFailureObserver) ObserveOutboxDispatchFailure(ctx context.Context, failure outbox.DispatchFailure) {
	o.logger.WarnContext(ctx, "outbox dispatch isolated",
		"event_id", failure.EventID,
		"event_kind", failure.EventKind,
		"dispatch_attempts", failure.Attempts,
		"error_code", failure.ErrorCode,
		"next_attempt_at", failure.NextAttemptAt,
	)
}

var _ outbox.DispatchFailureObserver = slogOutboxFailureObserver{}
