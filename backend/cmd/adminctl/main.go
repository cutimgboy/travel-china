package main

import (
	"bufio"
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

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	identitypassword "github.com/cutimgboy/travel-china/backend/internal/identity/password"
	identitypostgres "github.com/cutimgboy/travel-china/backend/internal/identity/postgres"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/term"
)

type Prompter interface {
	IsTTY() bool
	ReadLine(string) (string, error)
	ReadPassword(string) (secret.Password, error)
}
type ttyPrompter struct {
	input  *os.File
	output io.Writer
	reader *bufio.Reader
}

func newTTYPrompter(input *os.File, output io.Writer) *ttyPrompter {
	return &ttyPrompter{input, output, bufio.NewReader(input)}
}
func (p *ttyPrompter) IsTTY() bool {
	return p != nil && p.input != nil && term.IsTerminal(int(p.input.Fd()))
}
func (p *ttyPrompter) ReadLine(label string) (string, error) {
	if !p.IsTTY() {
		return "", errors.New("interactive TTY required")
	}
	_, _ = fmt.Fprint(p.output, label)
	value, err := p.reader.ReadString('\n')
	return strings.TrimSpace(value), err
}
func (p *ttyPrompter) ReadPassword(label string) (secret.Password, error) {
	if !p.IsTTY() {
		return secret.Password{}, errors.New("interactive TTY required")
	}
	_, _ = fmt.Fprint(p.output, label)
	raw, err := term.ReadPassword(int(p.input.Fd()))
	_, _ = fmt.Fprintln(p.output)
	if err != nil {
		return secret.Password{}, errors.New("read hidden password failed")
	}
	value, err := secret.NewPassword(string(raw))
	for i := range raw {
		raw[i] = 0
	}
	return value, err
}

type bootstrapOpener func(context.Context, string) (identityapp.Bootstrap, func(), error)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.LookupEnv, openBootstrap, newTTYPrompter(os.Stdin, os.Stderr), os.Stdout); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("admin bootstrap failed", "error", err)
		os.Exit(1)
	}
}
func run(ctx context.Context, args []string, lookup func(string) (string, bool), open bootstrapOpener, prompt Prompter, output io.Writer) error {
	if len(args) != 1 || args[0] != "bootstrap" {
		return errors.New("usage: adminctl bootstrap")
	}
	databaseURL, ok := lookup("ADMINCTL_DATABASE_URL")
	databaseURL = strings.TrimSpace(databaseURL)
	if !ok || databaseURL == "" {
		return errors.New("ADMINCTL_DATABASE_URL is required")
	}
	if prompt == nil || !prompt.IsTTY() {
		return errors.New("interactive TTY required")
	}
	if open == nil {
		return errors.New("bootstrap store opener is required")
	}
	email, err := prompt.ReadLine("Email: ")
	if err != nil {
		return errors.New("read email failed")
	}
	name, err := prompt.ReadLine("Display name: ")
	if err != nil {
		return errors.New("read display name failed")
	}
	passwordValue, err := prompt.ReadPassword("Password: ")
	if err != nil {
		return err
	}
	confirm, err := prompt.ReadPassword("Confirm password: ")
	if err != nil {
		return err
	}
	if passwordValue.Expose() != confirm.Expose() {
		return errors.New("password confirmation mismatch")
	}
	service, closeStore, err := open(ctx, databaseURL)
	if err != nil {
		return errors.New("open admin database failed")
	}
	defer closeStore()
	admin, err := service.Run(ctx, identityapp.BootstrapCommand{Email: email, DisplayName: name, Password: passwordValue, Metadata: identityapp.RequestMetadata{RequestID: "adminctl-bootstrap"}})
	if err != nil {
		return fmt.Errorf("bootstrap administrator: %w", err)
	}
	_, err = fmt.Fprintf(output, "created system administrator %s\n", admin.ID)
	return err
}
func openBootstrap(ctx context.Context, databaseURL string) (identityapp.Bootstrap, func(), error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, nil, err
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, nil, err
	}
	hasher, err := identitypassword.NewHasher()
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	service, err := identityapp.NewBootstrap(identitypostgres.NewStore(pool), hasher, func() time.Time { return time.Now().UTC() }, uuid.New)
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	return service, pool.Close, nil
}
