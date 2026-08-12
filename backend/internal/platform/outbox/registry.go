package outbox

import (
	"errors"
	"fmt"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
)

type Mapper interface {
	Kind() string
	Map(Event) (jobs.Spec, error)
}

type MapperFunc struct {
	EventKind string
	MapFunc   func(Event) (jobs.Spec, error)
}

func (m MapperFunc) Kind() string { return m.EventKind }
func (m MapperFunc) Map(event Event) (jobs.Spec, error) {
	if m.MapFunc == nil {
		return jobs.Spec{}, errors.New("outbox mapper function is required")
	}
	return m.MapFunc(event)
}

type Registry struct{ mappers map[string]Mapper }

func NewRegistry() *Registry { return &Registry{mappers: make(map[string]Mapper)} }

func (r *Registry) Register(mapper Mapper) error {
	if mapper == nil || mapper.Kind() == "" {
		return errors.New("outbox event kind is required")
	}
	if _, exists := r.mappers[mapper.Kind()]; exists {
		return fmt.Errorf("outbox mapper %q already registered", mapper.Kind())
	}
	r.mappers[mapper.Kind()] = mapper
	return nil
}

func (r *Registry) Mappers() map[string]Mapper {
	result := make(map[string]Mapper, len(r.mappers))
	for kind, mapper := range r.mappers {
		result[kind] = mapper
	}
	return result
}
