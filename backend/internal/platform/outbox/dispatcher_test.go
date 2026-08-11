package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
)

func TestDispatchersDeduplicateOutboxHandoffAndLeavePublicationUnbound(t *testing.T) {
	now := time.Date(2026, 8, 11, 8, 0, 0, 0, time.UTC)
	batchID := uuid.New()
	store := newMemoryOutboxStore(
		Event{ID: uuid.New(), Kind: "poi_import.process.requested", AggregateID: batchID, Payload: json.RawMessage(`{"parserVersion":"v1"}`), OccurredAt: now},
		Event{ID: uuid.New(), Kind: "poi_import.process.requested", AggregateID: batchID, Payload: json.RawMessage(`{"parserVersion":"v1"}`), OccurredAt: now.Add(time.Second)},
		Event{ID: uuid.New(), Kind: "content.poi.published", AggregateID: uuid.New(), Payload: json.RawMessage(`{}`), OccurredAt: now},
	)
	registry := NewRegistry()
	if err := registry.Register(MapperFunc{EventKind: "poi_import.process.requested", MapFunc: func(event Event) (jobs.Spec, error) {
		var payload struct {
			ParserVersion string `json:"parserVersion"`
		}
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return jobs.Spec{}, err
		}
		return jobs.Spec{Kind: "poi_import.process", DedupeKey: event.AggregateID.String() + ":" + payload.ParserVersion, Payload: event.Payload, MaxAttempts: 5}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	dispatcherA := NewDispatcher(store, registry, "dispatcher-a", time.Minute, time.Millisecond)
	dispatcherB := NewDispatcher(store, registry, "dispatcher-b", time.Minute, time.Millisecond)

	var wait sync.WaitGroup
	wait.Add(2)
	for _, dispatcher := range []*Dispatcher{dispatcherA, dispatcherB} {
		go func(dispatcher *Dispatcher) {
			defer wait.Done()
			for {
				worked, err := dispatcher.RunOnce(context.Background())
				if err != nil {
					t.Errorf("RunOnce: %v", err)
					return
				}
				if !worked {
					return
				}
			}
		}(dispatcher)
	}
	wait.Wait()

	if got := store.jobCount(); got != 1 {
		t.Fatalf("deduplicated jobs = %d, want 1", got)
	}
	counts, err := store.CountUndispatched(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if counts["content.poi.published"] != 1 || counts["poi_import.process.requested"] != 0 {
		t.Fatalf("undispatched counts = %#v", counts)
	}
}

func TestDispatcherReleasesMappedEventWhenMappingFails(t *testing.T) {
	store := newMemoryOutboxStore(Event{ID: uuid.New(), Kind: "bad", AggregateID: uuid.New(), Payload: json.RawMessage(`{}`)})
	registry := NewRegistry()
	_ = registry.Register(MapperFunc{EventKind: "bad", MapFunc: func(Event) (jobs.Spec, error) { return jobs.Spec{}, errors.New("bad payload") }})
	dispatcher := NewDispatcher(store, registry, "dispatcher", time.Minute, time.Millisecond)

	worked, err := dispatcher.RunOnce(context.Background())
	if !worked || err == nil {
		t.Fatalf("RunOnce() = %v, %v; want true, mapping error", worked, err)
	}
	counts, _ := store.CountUndispatched(context.Background())
	if counts["bad"] != 1 {
		t.Fatalf("bad event was lost: counts=%#v", counts)
	}
}

type memoryOutboxStore struct {
	mu     sync.Mutex
	events []Event
	jobs   map[string]jobs.Spec
}

func newMemoryOutboxStore(events ...Event) *memoryOutboxStore {
	return &memoryOutboxStore{events: events, jobs: make(map[string]jobs.Spec)}
}

func (s *memoryOutboxStore) Handoff(_ context.Context, owner string, now time.Time, _ time.Duration, mappers map[string]Mapper) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index := range s.events {
		event := &s.events[index]
		if event.DispatchedAt != nil || event.DispatchOwner != "" {
			continue
		}
		mapper, registered := mappers[event.Kind]
		if !registered {
			continue
		}
		event.DispatchOwner = owner
		spec, err := mapper.Map(*event)
		if err != nil {
			event.DispatchOwner = ""
			return true, err
		}
		s.jobs[spec.Kind+"\x00"+spec.DedupeKey] = spec
		event.DispatchOwner = ""
		event.DispatchAttempts++
		dispatchedAt := now
		event.DispatchedAt = &dispatchedAt
		return true, nil
	}
	return false, nil
}

func (s *memoryOutboxStore) CountUndispatched(context.Context) (map[string]int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	counts := make(map[string]int64)
	for _, event := range s.events {
		if event.DispatchedAt == nil {
			counts[event.Kind]++
		}
	}
	return counts, nil
}

func (s *memoryOutboxStore) jobCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.jobs)
}
