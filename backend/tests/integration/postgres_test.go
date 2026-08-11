package integration

import (
	"context"
	"testing"
	"time"
)

func TestStartPostgresReturnsReadyDatabase(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	postgres := StartPostgres(ctx, t)
	var got int
	if err := postgres.Pool.QueryRow(ctx, `SELECT 1`).Scan(&got); err != nil {
		t.Fatalf("query immediately after StartPostgres returned: %v", err)
	}
	if got != 1 {
		t.Fatalf("SELECT 1 = %d, want 1", got)
	}
}
