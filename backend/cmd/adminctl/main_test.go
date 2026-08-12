package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
)

func TestRunRequiresDedicatedDatabaseAndTTYWithoutReadingGenericURL(t *testing.T) {
	lookup := func(key string) (string, bool) {
		if key == "DATABASE_URL" {
			return "must-not-use", true
		}
		return "", false
	}
	prompt := &promptStub{tty: true}
	err := run(context.Background(), []string{"bootstrap"}, lookup, nil, prompt, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "ADMINCTL_DATABASE_URL") {
		t.Fatalf("err=%v", err)
	}
	if prompt.calls != 0 {
		t.Fatal("prompted before dedicated database validation")
	}
}
func TestRunRejectsPasswordArgumentsAndNonTTY(t *testing.T) {
	for _, args := range [][]string{{"bootstrap", "--password", "value"}, {"bootstrap", "value"}} {
		if err := run(context.Background(), args, func(string) (string, bool) { return "db", true }, nil, &promptStub{tty: true}, &bytes.Buffer{}); err == nil {
			t.Fatalf("accepted args=%v", args)
		}
	}
	if err := run(context.Background(), []string{"bootstrap"}, func(string) (string, bool) { return "db", true }, nil, &promptStub{tty: false}, &bytes.Buffer{}); err == nil {
		t.Fatal("non-TTY accepted")
	}
}

type promptStub struct {
	tty   bool
	calls int
}

func (p *promptStub) IsTTY() bool { return p.tty }
func (p *promptStub) ReadLine(string) (string, error) {
	p.calls++
	if p.calls == 1 {
		return "root@example.com", nil
	}
	return "Root", nil
}
func (p *promptStub) ReadPassword(string) (secret.Password, error) {
	p.calls++
	return secret.NewPassword("a valid bootstrap password")
}

type bootstrapStub struct{}

func (bootstrapStub) Run(context.Context, identityapp.BootstrapCommand) (identityapp.AdminView, error) {
	return identityapp.AdminView{}, nil
}
