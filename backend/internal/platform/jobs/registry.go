package jobs

import (
	"context"
	"errors"
	"fmt"
)

type Handler interface {
	Kind() string
	Handle(ctx context.Context, job Job) error
}

type Registry struct{ handlers map[string]Handler }

func NewRegistry() *Registry { return &Registry{handlers: make(map[string]Handler)} }

func (r *Registry) Register(handler Handler) error {
	if handler == nil || handler.Kind() == "" {
		return errors.New("job handler kind is required")
	}
	if _, exists := r.handlers[handler.Kind()]; exists {
		return fmt.Errorf("job handler %q already registered", handler.Kind())
	}
	r.handlers[handler.Kind()] = handler
	return nil
}

func (r *Registry) Handlers() map[string]Handler {
	result := make(map[string]Handler, len(r.handlers))
	for kind, handler := range r.handlers {
		result[kind] = handler
	}
	return result
}
