package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/cutimgboy/travel-china/backend/internal/bootstrap"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("migration failed", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	command, err := parseCommand(args)
	if err != nil {
		return err
	}
	cfg, err := bootstrap.LoadConfig(os.LookupEnv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return err
	}
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	switch command {
	case "up":
		return goose.UpContext(ctx, db, cfg.MigrationDir)
	case "status":
		return goose.StatusContext(ctx, db, cfg.MigrationDir)
	case "version":
		version, err := goose.GetDBVersionContext(ctx, db)
		if err == nil {
			fmt.Println(version)
		}
		return err
	}
	return nil
}

func parseCommand(args []string) (string, error) {
	if len(args) != 1 {
		return "", errors.New("usage: migrate <up|status|version>")
	}
	switch args[0] {
	case "up", "status", "version":
		return args[0], nil
	default:
		return "", errors.New("usage: migrate <up|status|version>")
	}
}
