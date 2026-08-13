package bootstrap

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
)

func TestMaintenanceRunOnceDeduplicatesUTCWindowAndLogsSortedBacklog(t *testing.T) {
	now := time.Date(2026, 8, 11, 14, 37, 0, 0, time.FixedZone("test", 8*60*60))
	store := newMaintenanceStoreStub(map[string]int64{"zeta.event": 2, "alpha.event": 1})
	var output bytes.Buffer
	var observed map[string]int64
	var observedImports importing.OperationalSnapshot
	loop := &maintenanceLoop{
		enqueuer: store, backlog: store, imports: store, logger: slog.New(slog.NewJSONHandler(&output, nil)),
		observeBacklog: func(counts map[string]int64) { observed = counts },
		observeImports: func(snapshot importing.OperationalSnapshot) { observedImports = snapshot },
	}

	if err := loop.RunOnce(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if err := loop.RunOnce(context.Background(), now.Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(store.specs) != 2 {
		t.Fatalf("scheduled jobs = %#v, want two deduplicated UTC-window kinds", store.specs)
	}
	spec := store.specs[0]
	if spec.Kind != "reference.reconcile" || spec.DedupeKey != "reference.reconcile:2026-08-11T06:00:00Z" || string(spec.Payload) != `{}` || spec.MaxAttempts != 3 {
		t.Fatalf("reference schedule = %#v", spec)
	}
	identitySpec := store.specs[1]
	if identitySpec.Kind != "identity.reconcile" || identitySpec.DedupeKey != "identity.reconcile:2026-08-11T06:00:00Z" || string(identitySpec.Payload) != `{}` {
		t.Fatalf("identity schedule=%#v", identitySpec)
	}
	logged := output.String()
	alpha := strings.Index(logged, `"event_kind":"alpha.event","undispatched_count":1`)
	zeta := strings.Index(logged, `"event_kind":"zeta.event","undispatched_count":2`)
	if alpha < 0 || zeta < 0 || alpha >= zeta {
		t.Fatalf("sorted structured backlog logs missing: %s", logged)
	}
	if store.countCalls != 2 {
		t.Fatalf("backlog count calls = %d, want one per maintenance round", store.countCalls)
	}
	if observed["alpha.event"] != 1 || observed["zeta.event"] != 2 {
		t.Fatalf("observed backlog = %#v", observed)
	}
	if store.snapshotCalls != 2 || observedImports.FlowCounts["candidates"] != 4 {
		t.Fatalf("observed import snapshot = calls:%d snapshot:%#v", store.snapshotCalls, observedImports)
	}
	if maintenanceInterval < time.Minute {
		t.Fatalf("maintenance interval = %s, must not poll with the 500ms worker cadence", maintenanceInterval)
	}
}

func TestMaintenanceRunsImmediatelyAndOnInjectedTicks(t *testing.T) {
	now := time.Date(2026, 8, 11, 14, 37, 0, 0, time.UTC)
	store := newMaintenanceStoreStub(nil)
	ticks := make(chan time.Time)
	loop := &maintenanceLoop{enqueuer: store, backlog: store, imports: store, logger: slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), now: func() time.Time { return now }, ticks: ticks}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- loop.Run(ctx) }()

	first := <-store.scheduled
	if first.DedupeKey != "reference.reconcile:2026-08-11T14:00:00Z" {
		t.Fatalf("startup schedule = %#v", first)
	}
	identityFirst := <-store.scheduled
	if identityFirst.DedupeKey != "identity.reconcile:2026-08-11T14:00:00Z" {
		t.Fatalf("identity startup=%#v", identityFirst)
	}
	ticks <- now.Add(time.Hour)
	second := <-store.scheduled
	if second.DedupeKey != "reference.reconcile:2026-08-11T15:00:00Z" {
		t.Fatalf("tick schedule = %#v", second)
	}
	identitySecond := <-store.scheduled
	if identitySecond.DedupeKey != "identity.reconcile:2026-08-11T15:00:00Z" {
		t.Fatalf("identity tick=%#v", identitySecond)
	}
	cancel()
	if err := <-done; err != context.Canceled {
		t.Fatalf("maintenance cancellation = %v", err)
	}
}

type maintenanceStoreStub struct {
	mu            sync.Mutex
	counts        map[string]int64
	specs         []jobs.Spec
	seen          map[string]struct{}
	scheduled     chan jobs.Spec
	countCalls    int
	snapshotCalls int
}

func (s *maintenanceStoreStub) Snapshot(_ context.Context, _ time.Time) (importing.OperationalSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshotCalls++
	return importing.OperationalSnapshot{FlowCounts: map[string]int64{"candidates": 4}}, nil
}

func newMaintenanceStoreStub(counts map[string]int64) *maintenanceStoreStub {
	return &maintenanceStoreStub{counts: counts, seen: make(map[string]struct{}), scheduled: make(chan jobs.Spec, 4)}
}

func (s *maintenanceStoreStub) Enqueue(_ context.Context, spec jobs.Spec, _ time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := spec.Kind + "\x00" + spec.DedupeKey
	if _, exists := s.seen[key]; exists {
		return false, nil
	}
	s.seen[key] = struct{}{}
	s.specs = append(s.specs, spec)
	s.scheduled <- spec
	return true, nil
}

func (s *maintenanceStoreStub) CountUndispatched(context.Context) (map[string]int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.countCalls++
	counts := make(map[string]int64, len(s.counts))
	for kind, count := range s.counts {
		counts[kind] = count
	}
	return counts, nil
}

var _ jobs.Enqueuer = (*maintenanceStoreStub)(nil)
