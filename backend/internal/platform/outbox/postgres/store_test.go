package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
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
