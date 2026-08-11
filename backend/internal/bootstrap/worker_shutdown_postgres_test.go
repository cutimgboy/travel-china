package bootstrap

import (
	"context"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	contentpostgres "github.com/cutimgboy/travel-china/backend/internal/content/postgres"
	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	jobspostgres "github.com/cutimgboy/travel-china/backend/internal/platform/jobs/postgres"
	integrationtest "github.com/cutimgboy/travel-china/backend/tests/integration"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestWorkerForceStopLetsImportFailureFinishBeforeJobTerminalization(t *testing.T) {
	ctx, cancelTest := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancelTest()
	pool := migratedWorkerPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	batchID, jobID := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches
		(id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,scope_city,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at)
		VALUES ($1,'shutdown-race.xlsx','shutdown-race.xlsx',$2,1,$3,'crawler_spreadsheet','unverified','shenzhen/food/seafood','UTC','v1','v1','v1','uploaded',1,$4,$4)`, batchID, strings.Repeat("84", 32), importing.XLSXContentType, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO platform.jobs (id,kind,dedupe_key,payload,status,max_attempts,available_at,created_at,updated_at) VALUES ($1,'poi_import.process',$2,$3,'pending',1,$4,$4,$4)`, jobID, batchID.String()+":v1", `{"batchId":"`+batchID.String()+`"}`, now); err != nil {
		t.Fatal(err)
	}

	objects := &delayedCanceledObjectStore{started: make(chan struct{}), canceled: make(chan struct{}), release: make(chan struct{})}
	processor := importing.NewProcessor(
		contentpostgres.NewImportProcessingStore(pool), objects, importing.NewWorkbookParser(), nil,
		importing.ProcessLimits{MaxFileBytes: 1024, MaxRows: 10, MaxUnzippedBytes: 1024}, nil,
	)
	handler := importing.NewJobHandler(processor)
	runner := jobs.NewRunner(jobspostgres.NewStore(pool), map[string]jobs.Handler{handler.Kind(): handler}, "worker-shutdown-test", 3*time.Second, time.Millisecond)
	var closeCalls atomic.Int32
	type durableState struct{ job, batch string }
	closedAtState := make(chan durableState, 1)
	const shutdownTimeout = time.Second
	worker := &Worker{
		dispatcher:      workerLoopFunc(func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }),
		runner:          runner,
		shutdownTimeout: shutdownTimeout,
		closeDB: func() {
			closeCalls.Add(1)
			queryCtx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			var state durableState
			if err := pool.QueryRow(queryCtx, `SELECT job.status,batch.status FROM platform.jobs job JOIN content.poi_import_batches batch ON batch.id=$2 WHERE job.id=$1`, jobID, batchID).Scan(&state.job, &state.batch); err != nil {
				state = durableState{job: err.Error(), batch: err.Error()}
			}
			closedAtState <- state
		},
	}
	workerCtx, stopWorker := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- worker.Run(workerCtx) }()
	select {
	case <-objects.started:
	case <-ctx.Done():
		t.Fatal("import handler did not start")
	}
	stoppedAt := time.Now()
	stopWorker()
	select {
	case <-objects.canceled:
	case <-time.After(2 * time.Second):
		t.Fatal("worker force-stop did not cancel the import handler")
	}

	statusBeforeRelease := waitForJobTerminalStatus(t, ctx, pool, jobID, 150*time.Millisecond)
	objects.releaseOnce.Do(func() { close(objects.release) })
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), ErrWorkerShutdownTimeout.Error()) {
			t.Fatalf("forced worker shutdown error = %v, want shutdown timeout", err)
		}
	case <-time.After(time.Second):
		t.Fatal("worker did not finish within its single shutdown deadline")
	}
	if elapsed := time.Since(stoppedAt); elapsed > shutdownTimeout+100*time.Millisecond {
		t.Fatalf("worker shutdown took %s, want at most one %s deadline plus scheduling margin", elapsed, shutdownTimeout)
	}

	var jobStatus, jobCode, batchStatus, batchCode string
	if err := pool.QueryRow(ctx, `SELECT job.status,COALESCE(job.last_error_code,''),batch.status,COALESCE(batch.error_code,'') FROM platform.jobs job JOIN content.poi_import_batches batch ON batch.id=$2 WHERE job.id=$1`, jobID, batchID).Scan(&jobStatus, &jobCode, &batchStatus, &batchCode); err != nil {
		t.Fatal(err)
	}
	if statusBeforeRelease != "running" {
		t.Fatalf("job became %s before the canceled handler could persist its batch failure", statusBeforeRelease)
	}
	if jobStatus != "dead" || jobCode != jobs.CodeHandlerCanceled || batchStatus != "failed" || batchCode != "OBJECT_OPEN_FAILED" {
		t.Fatalf("forced shutdown durable state = job:%s/%s batch:%s/%s", jobStatus, jobCode, batchStatus, batchCode)
	}
	if got := closeCalls.Load(); got != 1 {
		t.Fatalf("database close calls = %d, want 1", got)
	}
	stateAtClose := <-closedAtState
	if stateAtClose.job != "dead" || stateAtClose.batch != "failed" {
		t.Fatalf("database close started before durable terminalization: job:%s batch:%s", stateAtClose.job, stateAtClose.batch)
	}
}

type delayedCanceledObjectStore struct {
	started     chan struct{}
	canceled    chan struct{}
	release     chan struct{}
	startedOnce sync.Once
	cancelOnce  sync.Once
	releaseOnce sync.Once
}

func (*delayedCanceledObjectStore) PutPrivate(context.Context, string, io.Reader, int64, string) error {
	return nil
}

func (s *delayedCanceledObjectStore) OpenPrivate(ctx context.Context, _ string) (io.ReadCloser, importing.ObjectInfo, error) {
	s.startedOnce.Do(func() { close(s.started) })
	<-ctx.Done()
	s.cancelOnce.Do(func() { close(s.canceled) })
	<-s.release
	return nil, importing.ObjectInfo{}, ctx.Err()
}

func waitForJobTerminalStatus(t *testing.T, ctx context.Context, pool *pgxpool.Pool, jobID uuid.UUID, window time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(window)
	for {
		var status string
		if err := pool.QueryRow(ctx, `SELECT status FROM platform.jobs WHERE id=$1`, jobID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != "running" || !time.Now().Before(deadline) {
			return status
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func migratedWorkerPool(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	postgres := integrationtest.StartPostgres(ctx, t)
	db, err := sql.Open("pgx", postgres.DSN)
	if err != nil {
		t.Fatalf("open migration database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set Goose dialect: %v", err)
	}
	if err := goose.UpContext(ctx, db, workerRepositoryPath(t, "db", "migrations")); err != nil {
		t.Fatalf("migrate worker database: %v", err)
	}
	seed, err := os.ReadFile(workerRepositoryPath(t, "db", "seeds", "dev", "00001_shenzhen_and_media.sql"))
	if err != nil {
		t.Fatalf("read development seed: %v", err)
	}
	if _, err := postgres.Pool.Exec(ctx, string(seed)); err != nil {
		t.Fatalf("apply development seed: %v", err)
	}
	return postgres.Pool
}

func workerRepositoryPath(t *testing.T, elements ...string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve repository test file")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	return filepath.Join(append([]string{root}, elements...)...)
}

var _ importing.ObjectStore = (*delayedCanceledObjectStore)(nil)
