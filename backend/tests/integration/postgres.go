package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

type PoolInfo struct {
	DSN  string
	Pool *pgxpool.Pool
}

func StartPostgres(ctx context.Context, t testing.TB) PoolInfo {
	t.Helper()
	container, err := postgres.Run(ctx, "postgis/postgis:16-3.4", postgres.WithDatabase("travel_china"), postgres.WithUsername("travel"), postgres.WithPassword("travel"), postgres.BasicWaitStrategies())
	if err != nil {
		t.Fatalf("start PostGIS: %v", err)
	}
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("PostGIS DSN: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open PostGIS pool: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		if err := container.Terminate(context.Background()); err != nil {
			t.Errorf("terminate PostGIS: %v", err)
		}
	})
	return PoolInfo{DSN: dsn, Pool: pool}
}
