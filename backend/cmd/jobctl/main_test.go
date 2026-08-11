package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
)

func TestRunReplaysExactDeadJob(t *testing.T) {
	id := uuid.New()
	operatorID := uuid.New()
	now := time.Date(2026, 8, 11, 12, 0, 0, 0, time.UTC)
	store := &replayStoreStub{replayed: true}
	var output bytes.Buffer
	err := run(context.Background(), []string{"replay", id.String(), "--operator-id", operatorID.String(), "--operator-name", "Li Wei", "--reason", "verified object-store outage"}, lookupFrom(map[string]string{
		"JOBCTL_DATABASE_URL": "postgres://jobctl",
		"DATABASE_URL":        "postgres://must-not-be-used",
	}), func(_ context.Context, databaseURL string) (replayStore, func(), error) {
		if databaseURL != "postgres://jobctl" {
			t.Fatalf("database URL = %q", databaseURL)
		}
		return store, func() { store.closed = true }, nil
	}, func() time.Time { return now }, &output)
	if err != nil {
		t.Fatal(err)
	}
	if store.request.JobID != id || store.request.OperatorID != operatorID || store.request.OperatorName != "Li Wei" || store.request.Reason != "verified object-store outage" || !store.request.OccurredAt.Equal(now) || !store.closed {
		t.Fatalf("replay call = request %#v closed %v", store.request, store.closed)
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
		{name: "usage", args: nil, env: map[string]string{"JOBCTL_DATABASE_URL": "postgres://local"}, want: "usage"},
		{name: "invalid UUID", args: []string{"replay", "not-a-uuid", "--operator-id", uuid.NewString(), "--operator-name", "Li", "--reason", "reason"}, env: map[string]string{"JOBCTL_DATABASE_URL": "postgres://local"}, want: "job id"},
		{name: "missing operator", args: []string{"replay", id.String(), "--reason", "reason"}, env: map[string]string{"JOBCTL_DATABASE_URL": "postgres://local"}, want: "operator"},
		{name: "missing reason", args: []string{"replay", id.String(), "--operator-id", uuid.NewString(), "--operator-name", "Li"}, env: map[string]string{"JOBCTL_DATABASE_URL": "postgres://local"}, want: "reason"},
		{name: "generic database env is rejected", args: []string{"replay", id.String(), "--operator-id", uuid.NewString(), "--operator-name", "Li", "--reason", "reason"}, env: map[string]string{"DATABASE_URL": "postgres://unsafe"}, want: "JOBCTL_DATABASE_URL"},
		{name: "connect", args: []string{"replay", id.String(), "--operator-id", uuid.NewString(), "--operator-name", "Li", "--reason", "reason"}, env: map[string]string{"JOBCTL_DATABASE_URL": "postgres://local"}, openErr: errors.New("connect failed"), want: "connect failed"},
		{name: "not dead", args: []string{"replay", id.String(), "--operator-id", uuid.NewString(), "--operator-name", "Li", "--reason", "reason"}, env: map[string]string{"JOBCTL_DATABASE_URL": "postgres://local"}, store: &replayStoreStub{}, want: "not dead or does not exist"},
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
	request  jobs.ReplayRequest
	closed   bool
}

func (s *replayStoreStub) Replay(_ context.Context, request jobs.ReplayRequest) (bool, error) {
	s.request = request
	return s.replayed, nil
}

func lookupFrom(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}
