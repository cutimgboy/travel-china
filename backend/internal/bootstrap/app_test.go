package bootstrap

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestRunLifecyclesStopsStartedComponentsAfterStartupFailure(t *testing.T) {
	t.Parallel()

	var events []string
	err := RunLifecycles(context.Background(), time.Second,
		fakeLifecycle{name: "database", events: &events},
		fakeLifecycle{name: "consumer", events: &events, startErr: errors.New("unavailable")},
	)
	if err == nil || err.Error() != "unavailable" {
		t.Fatalf("RunLifecycles() error = %v, want startup error", err)
	}
	if want := []string{"start:database", "start:consumer", "stop:database"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestRunLifecyclesStopsInReverseOrderAfterCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	var events []string
	started := make(chan struct{}, 2)
	done := make(chan error, 1)
	go func() {
		done <- RunLifecycles(ctx, time.Second,
			fakeLifecycle{name: "database", events: &events, started: started},
			fakeLifecycle{name: "consumer", events: &events, started: started},
		)
	}()
	<-started
	<-started
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("RunLifecycles() error = %v", err)
	}
	if want := []string{"start:database", "start:consumer", "stop:consumer", "stop:database"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestRunLifecyclesAppliesShutdownTimeout(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{}, 1)
	done := make(chan error, 1)
	go func() {
		done <- RunLifecycles(ctx, 5*time.Millisecond, fakeLifecycle{name: "blocking", started: started, blockStop: true})
	}()
	<-started
	cancel()
	if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("RunLifecycles() error = %v, want shutdown deadline", err)
	}
}

type fakeLifecycle struct {
	name      string
	events    *[]string
	startErr  error
	started   chan<- struct{}
	blockStop bool
}

func (f fakeLifecycle) Start(context.Context) error {
	if f.events != nil {
		*f.events = append(*f.events, "start:"+f.name)
	}
	if f.started != nil {
		f.started <- struct{}{}
	}
	return f.startErr
}

func (f fakeLifecycle) Stop(ctx context.Context) error {
	if f.events != nil {
		*f.events = append(*f.events, "stop:"+f.name)
	}
	if f.blockStop {
		<-ctx.Done()
		return ctx.Err()
	}
	return nil
}
