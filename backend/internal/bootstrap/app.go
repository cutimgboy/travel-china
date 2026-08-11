package bootstrap

import (
	"context"
	"errors"
	"time"
)

type Lifecycle interface {
	Start(context.Context) error
	Stop(context.Context) error
}

func RunLifecycles(ctx context.Context, shutdownTimeout time.Duration, components ...Lifecycle) error {
	started := make([]Lifecycle, 0, len(components))
	for _, component := range components {
		if err := component.Start(ctx); err != nil {
			return errors.Join(err, stopLifecycles(started, shutdownTimeout))
		}
		started = append(started, component)
	}
	<-ctx.Done()
	return stopLifecycles(started, shutdownTimeout)
}

func stopLifecycles(components []Lifecycle, shutdownTimeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	var errs []error
	for index := len(components) - 1; index >= 0; index-- {
		if err := components[index].Stop(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
