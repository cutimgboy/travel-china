package bootstrap

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Worker struct {
	DB              *pgxpool.Pool
	shutdownTimeout time.Duration
}

func BuildWorker(ctx context.Context, cfg Config, _ *slog.Logger) (*Worker, error) {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Worker{DB: pool, shutdownTimeout: cfg.ShutdownTimeout}, nil
}

func (w *Worker) Run(ctx context.Context) error {
	return runUntilCancelled(ctx, w.shutdownTimeout, w.Close)
}
func (w *Worker) Close(context.Context) error { w.DB.Close(); return nil }

func runUntilCancelled(ctx context.Context, shutdownTimeout time.Duration, close func(context.Context) error) error {
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return close(shutdownCtx)
}
