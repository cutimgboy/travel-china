package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/cutimgboy/travel-china/backend/internal/platform/outbox"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestTwoDispatchersAtomicallyDeduplicateHandoff(t *testing.T) {
	ctx := context.Background()
	pool := outboxTestPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	batchID := uuid.New()
	for _, eventID := range []uuid.UUID{uuid.New(), uuid.New()} {
		if _, err := pool.Exec(ctx, `INSERT INTO platform.outbox_events (id,event_kind,aggregate_kind,aggregate_id,payload,occurred_at,created_at) VALUES ($1,'poi_import.process.requested','poi_import_batch',$2,$3,$4,$4)`, eventID, batchID, json.RawMessage(`{"batchId":"`+batchID.String()+`"}`), now); err != nil {
			t.Fatalf("insert import event: %v", err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO platform.outbox_events (id,event_kind,aggregate_kind,aggregate_id,payload,occurred_at,created_at) VALUES ($1,'content.poi.published','poi',$2,'{}',$3,$3)`, uuid.New(), uuid.New(), now); err != nil {
		t.Fatalf("insert publication event: %v", err)
	}
	registry := outbox.NewRegistry()
	if err := registry.Register(outbox.MapperFunc{EventKind: "poi_import.process.requested", MapFunc: func(event outbox.Event) (jobs.Spec, error) {
		return jobs.Spec{Kind: "poi_import.process", DedupeKey: event.AggregateID.String() + ":v1", Payload: event.Payload, MaxAttempts: 5}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	store := NewStore(pool)
	dispatchers := []*outbox.Dispatcher{
		outbox.NewDispatcher(store, registry, "dispatcher-a", time.Minute, time.Millisecond),
		outbox.NewDispatcher(store, registry, "dispatcher-b", time.Minute, time.Millisecond),
	}
	var wait sync.WaitGroup
	errs := make(chan error, 2)
	for _, dispatcher := range dispatchers {
		wait.Add(1)
		go func(dispatcher *outbox.Dispatcher) {
			defer wait.Done()
			worked, err := dispatcher.RunOnce(ctx)
			if err != nil {
				errs <- err
				return
			}
			if !worked {
				errs <- sql.ErrNoRows
			}
		}(dispatcher)
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("dispatch: %v", err)
	}

	var jobsCount, importDispatched int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.jobs WHERE kind='poi_import.process' AND dedupe_key=$1`, batchID.String()+":v1").Scan(&jobsCount); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.outbox_events WHERE event_kind='poi_import.process.requested' AND dispatched_at IS NOT NULL`).Scan(&importDispatched); err != nil {
		t.Fatal(err)
	}
	if jobsCount != 1 || importDispatched != 2 {
		t.Fatalf("handoff rows = jobs:%d dispatched:%d, want 1/2", jobsCount, importDispatched)
	}
	counts, err := store.CountUndispatched(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if counts["content.poi.published"] != 1 || counts["poi_import.process.requested"] != 0 {
		t.Fatalf("undispatched counts = %#v", counts)
	}
}

func TestPoisonEventPersistsRetryAndDoesNotBlockValidSuccessor(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := outboxTestPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	poisonID, validID, validBatchID := uuid.New(), uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO platform.outbox_events (id,event_kind,aggregate_kind,aggregate_id,payload,occurred_at,created_at) VALUES
		($1,'poi_import.process.requested','poi_import_batch',$2,'{}',$3,$3),
		($4,'poi_import.process.requested','poi_import_batch',$5,'{}',$6,$6)`, poisonID, uuid.New(), now, validID, validBatchID, now.Add(time.Microsecond)); err != nil {
		t.Fatalf("insert outbox events: %v", err)
	}
	registry := outbox.NewRegistry()
	if err := registry.Register(outbox.MapperFunc{EventKind: "poi_import.process.requested", MapFunc: func(event outbox.Event) (jobs.Spec, error) {
		if event.ID == poisonID {
			return jobs.Spec{}, errors.New("private mapper detail must not be persisted")
		}
		return jobs.Spec{Kind: "poi_import.process", DedupeKey: event.AggregateID.String() + ":v1", Payload: event.Payload, MaxAttempts: 5}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	observer := &recordingDispatchFailureObserver{}
	dispatcher := outbox.NewDispatcher(NewStore(pool, observer), registry, "dispatcher", time.Minute, time.Millisecond)

	if worked, err := dispatcher.RunOnce(ctx); err != nil || !worked {
		t.Fatalf("poison RunOnce = %v, %v; want true, nil", worked, err)
	}
	var attempts int
	var dispatched bool
	var nextAttempt *time.Time
	var owner, lease, code *string
	if err := pool.QueryRow(ctx, `SELECT dispatch_attempts,dispatched_at IS NOT NULL,next_attempt_at,dispatch_owner,dispatch_lease_expires_at::text,last_error_code FROM platform.outbox_events WHERE id=$1`, poisonID).Scan(&attempts, &dispatched, &nextAttempt, &owner, &lease, &code); err != nil {
		t.Fatal(err)
	}
	if dispatched || attempts != 1 || nextAttempt == nil || !nextAttempt.After(now) || owner != nil || lease != nil || code == nil || *code != outbox.CodeMapperFailed {
		t.Fatalf("poison retry = dispatched:%v attempts:%d next:%v owner:%v lease:%v code:%v", dispatched, attempts, nextAttempt, owner, lease, code)
	}
	if len(observer.failures) != 1 || observer.failures[0].EventID != poisonID || observer.failures[0].EventKind != "poi_import.process.requested" || observer.failures[0].Attempts != 1 || observer.failures[0].ErrorCode != outbox.CodeMapperFailed || !observer.failures[0].NextAttemptAt.Equal(*nextAttempt) {
		t.Fatalf("observed poison failure = %#v", observer.failures)
	}
	if worked, err := dispatcher.RunOnce(ctx); err != nil || !worked {
		t.Fatalf("valid successor RunOnce = %v, %v; want true, nil", worked, err)
	}
	dispatched = false
	if err := pool.QueryRow(ctx, `SELECT dispatched_at IS NOT NULL FROM platform.outbox_events WHERE id=$1`, validID).Scan(&dispatched); err != nil {
		t.Fatal(err)
	}
	var jobCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.jobs WHERE kind='poi_import.process' AND dedupe_key=$1`, validBatchID.String()+":v1").Scan(&jobCount); err != nil {
		t.Fatal(err)
	}
	if !dispatched || jobCount != 1 {
		t.Fatalf("valid successor = dispatched:%v jobs:%d", dispatched, jobCount)
	}
}

type recordingDispatchFailureObserver struct{ failures []outbox.DispatchFailure }

func (o *recordingDispatchFailureObserver) ObserveOutboxDispatchFailure(_ context.Context, failure outbox.DispatchFailure) {
	o.failures = append(o.failures, failure)
}

func TestDispatchRetryDelayIsExponentialAndCapped(t *testing.T) {
	for attempt, want := range map[int]time.Duration{
		1:  time.Second,
		2:  2 * time.Second,
		5:  16 * time.Second,
		20: dispatchRetryMax,
	} {
		if got := dispatchRetryDelay(attempt); got != want {
			t.Fatalf("dispatchRetryDelay(%d) = %s, want %s", attempt, got, want)
		}
	}
}

func outboxTestPool(t testing.TB, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	container, err := tcpostgres.Run(ctx, "postgis/postgis:16-3.4", tcpostgres.WithDatabase("travel_china"), tcpostgres.WithUsername("travel"), tcpostgres.WithPassword("travel"), tcpostgres.BasicWaitStrategies())
	if err != nil {
		t.Fatalf("start PostGIS: %v", err)
	}
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("PostGIS DSN: %v", err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../../../../.."))
	if err := goose.UpContext(ctx, db, filepath.Join(root, "db/migrations")); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_ = db.Close()
		_ = container.Terminate(context.Background())
	})
	return pool
}
