package outbox

import (
	"encoding/json"
	"testing"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
)

type stubMapper struct{ kind string }

func (m stubMapper) Kind() string { return m.kind }
func (m stubMapper) Map(event Event) (jobs.Spec, error) {
	return jobs.Spec{Kind: "poi_import.process", DedupeKey: event.AggregateID.String() + ":parser-v1", Payload: json.RawMessage(`{}`), MaxAttempts: 5}, nil
}

func TestRegistryRejectsDuplicateOutboxKind(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(stubMapper{kind: "poi_import.process.requested"}); err != nil {
		t.Fatalf("register first mapper: %v", err)
	}
	if err := registry.Register(stubMapper{kind: "poi_import.process.requested"}); err == nil {
		t.Fatal("duplicate outbox mapper registration succeeded")
	}
}
