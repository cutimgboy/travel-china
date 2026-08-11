package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	jobspostgres "github.com/cutimgboy/travel-china/backend/internal/platform/jobs/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type replayStore interface {
	Replay(context.Context, uuid.UUID, time.Time) (bool, error)
}

type replayStoreOpener func(context.Context, string) (replayStore, func(), error)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.LookupEnv, openReplayStore, time.Now, os.Stdout); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("job command failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, lookup func(string) (string, bool), open replayStoreOpener, now func() time.Time, output io.Writer) error {
	if len(args) != 2 || args[0] != "replay" {
		return errors.New("usage: jobctl replay <job-id>")
	}
	id, err := uuid.Parse(args[1])
	if err != nil || id == uuid.Nil {
		return errors.New("job id must be a non-zero UUID")
	}
	databaseURL, ok := lookup("DATABASE_URL")
	databaseURL = strings.TrimSpace(databaseURL)
	if !ok || databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	store, closeStore, err := open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer closeStore()
	replayed, err := store.Replay(ctx, id, now().UTC())
	if err != nil {
		return fmt.Errorf("replay job %s: %w", id, err)
	}
	if !replayed {
		return fmt.Errorf("job %s is not dead or does not exist", id)
	}
	_, err = fmt.Fprintf(output, "replayed dead job %s\n", id)
	return err
}

func openReplayStore(ctx context.Context, databaseURL string) (replayStore, func(), error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, nil, err
	}
	return jobspostgres.NewStore(pool), pool.Close, nil
}
