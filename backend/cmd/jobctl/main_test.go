package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRunReplaysExactDeadJob(t *testing.T) {
	id := uuid.New()
	now := time.Date(2026, 8, 11, 12, 0, 0, 0, time.UTC)
	store := &replayStoreStub{replayed: true}
	var output bytes.Buffer
	err := run(context.Background(), []string{"replay", id.String()}, lookupFrom(map[string]string{
		"DATABASE_URL": "postgres://local",
	}), func(_ context.Context, databaseURL string) (replayStore, func(), error) {
		if databaseURL != "postgres://local" {
			t.Fatalf("database URL = %q", databaseURL)
		}
		return store, func() { store.closed = true }, nil
	}, func() time.Time { return now }, &output)
	if err != nil {
		t.Fatal(err)
	}
	if store.id != id || !store.now.Equal(now) || !store.closed {
		t.Fatalf("replay call = id %s now %s closed %v", store.id, store.now, store.closed)
	}
	if !strings.Contains(output.String(), id.String()) {
		t.Fatalf("success output = %q", output.String())
	}
}

func TestRunRejectsUnsafeReplayRequests(t *testing.T) {
	id := uuid.New()
	tests := []struct {
		name    string
		args    []string
		env     map[string]string
		store   *replayStoreStub
		openErr error
		want    string
	}{
		{name: "usage", args: nil, env: map[string]string{"DATABASE_URL": "postgres://local"}, want: "usage"},
		{name: "invalid UUID", args: []string{"replay", "not-a-uuid"}, env: map[string]string{"DATABASE_URL": "postgres://local"}, want: "job id"},
		{name: "missing database", args: []string{"replay", id.String()}, env: nil, want: "DATABASE_URL"},
		{name: "connect", args: []string{"replay", id.String()}, env: map[string]string{"DATABASE_URL": "postgres://local"}, openErr: errors.New("connect failed"), want: "connect failed"},
		{name: "not dead", args: []string{"replay", id.String()}, env: map[string]string{"DATABASE_URL": "postgres://local"}, store: &replayStoreStub{}, want: "not dead or does not exist"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.store == nil {
				test.store = &replayStoreStub{}
			}
			err := run(context.Background(), test.args, lookupFrom(test.env), func(context.Context, string) (replayStore, func(), error) {
				return test.store, func() {}, test.openErr
			}, time.Now, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("run() error = %v, want %q", err, test.want)
			}
		})
	}
}

type replayStoreStub struct {
	replayed bool
	id       uuid.UUID
	now      time.Time
	closed   bool
}

func (s *replayStoreStub) Replay(_ context.Context, id uuid.UUID, now time.Time) (bool, error) {
	s.id = id
	s.now = now
	return s.replayed, nil
}

func lookupFrom(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}
