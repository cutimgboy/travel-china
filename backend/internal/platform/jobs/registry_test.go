package jobs

import (
	"context"
	"testing"
)

type stubHandler struct {
	kind   string
	handle func(context.Context, Job) error
}

func (h stubHandler) Kind() string { return h.kind }
func (h stubHandler) Handle(ctx context.Context, job Job) error {
	if h.handle == nil {
		return nil
	}
	return h.handle(ctx, job)
}

func TestRegistryRejectsDuplicateHandlerKind(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(stubHandler{kind: "poi_import.process"}); err != nil {
		t.Fatalf("register first handler: %v", err)
	}
	if err := registry.Register(stubHandler{kind: "poi_import.process"}); err == nil {
		t.Fatal("duplicate handler registration succeeded")
	}
	if got := registry.Handlers()["poi_import.process"]; got == nil {
		t.Fatal("the original handler was lost after duplicate registration")
	}
}

func TestRegistryRejectsEmptyKind(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(stubHandler{}); err == nil {
		t.Fatal("empty handler kind registration succeeded")
	}
}
