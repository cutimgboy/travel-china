package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/cutimgboy/travel-china/backend/internal/bootstrap"
)

func main() {
	if err := run(); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := bootstrap.LoadConfig(os.LookupEnv)
	if err != nil {
		return err
	}
	adminConfig, err := bootstrap.LoadAdminConfig(cfg.Environment, os.LookupEnv)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "api", "environment", cfg.Environment)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	api, err := bootstrap.BuildAPI(ctx, cfg, adminConfig, logger)
	if err != nil {
		return err
	}
	return api.Run(ctx)
}
