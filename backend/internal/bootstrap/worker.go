package bootstrap

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Worker struct{ DB *pgxpool.Pool }

func BuildWorker(ctx context.Context, cfg Config, _ *slog.Logger) (*Worker, error) {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Worker{DB: pool}, nil
}

func (w *Worker) Run(ctx context.Context) error { <-ctx.Done(); return w.Close(context.Background()) }
func (w *Worker) Close(context.Context) error   { w.DB.Close(); return nil }
