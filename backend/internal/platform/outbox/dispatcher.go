package outbox

import (
	"context"
	"time"
)

type Clock interface{ Now() time.Time }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

type Dispatcher struct {
	store        Store
	mappers      map[string]Mapper
	dispatcherID string
	lease        time.Duration
	pollInterval time.Duration
	clock        Clock
}

func NewDispatcher(store Store, registry *Registry, dispatcherID string, lease, pollInterval time.Duration) *Dispatcher {
	return &Dispatcher{store: store, mappers: registry.Mappers(), dispatcherID: dispatcherID, lease: lease, pollInterval: pollInterval, clock: systemClock{}}
}

func (d *Dispatcher) RunOnce(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return d.store.Handoff(ctx, d.dispatcherID, d.clock.Now().UTC(), d.lease, d.mappers)
}

func (d *Dispatcher) Run(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	ticker := time.NewTicker(d.pollInterval)
	defer ticker.Stop()
	for {
		worked, err := d.RunOnce(ctx)
		if err != nil {
			return err
		}
		if worked {
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
