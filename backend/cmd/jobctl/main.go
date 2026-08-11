package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	jobspostgres "github.com/cutimgboy/travel-china/backend/internal/platform/jobs/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type replayStore interface {
	Replay(context.Context, jobs.ReplayRequest) (bool, error)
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
	if len(args) < 2 || args[0] != "replay" {
		return errors.New("usage: jobctl replay <job-id> --operator-id <uuid> --operator-name <name> --reason <reason>")
	}
	id, err := uuid.Parse(args[1])
	if err != nil || id == uuid.Nil {
		return errors.New("job id must be a non-zero UUID")
	}
	flags := flag.NewFlagSet("jobctl replay", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	operatorIDText := flags.String("operator-id", "", "operator UUID")
	operatorName := flags.String("operator-name", "", "operator display name")
	reason := flags.String("reason", "", "replay reason")
	if err := flags.Parse(args[2:]); err != nil || flags.NArg() != 0 {
		return errors.New("usage: jobctl replay <job-id> --operator-id <uuid> --operator-name <name> --reason <reason>")
	}
	operatorID, err := uuid.Parse(strings.TrimSpace(*operatorIDText))
	if err != nil || operatorID == uuid.Nil || strings.TrimSpace(*operatorName) == "" {
		return errors.New("operator id and operator name are required")
	}
	if strings.TrimSpace(*reason) == "" {
		return errors.New("replay reason is required")
	}
	databaseURL, ok := lookup("JOBCTL_DATABASE_URL")
	databaseURL = strings.TrimSpace(databaseURL)
	if !ok || databaseURL == "" {
		return errors.New("JOBCTL_DATABASE_URL is required")
	}
	store, closeStore, err := open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer closeStore()
	replayed, err := store.Replay(ctx, jobs.ReplayRequest{
		JobID: id, OperatorID: operatorID, OperatorName: strings.TrimSpace(*operatorName), Reason: strings.TrimSpace(*reason), OccurredAt: now().UTC(),
	})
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
