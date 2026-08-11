package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Clock interface{ Now() time.Time }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

type RetryPolicy struct {
	Base   time.Duration
	Max    time.Duration
	Jitter func(time.Duration) time.Duration
}

type Runner struct {
	store        Store
	handlers     map[string]Handler
	workerID     string
	lease        time.Duration
	pollInterval time.Duration
	clock        Clock
	retry        RetryPolicy
}

func NewRunner(store Store, handlers map[string]Handler, workerID string, lease, pollInterval time.Duration) *Runner {
	return &Runner{
		store: store, handlers: handlers, workerID: workerID, lease: lease, pollInterval: pollInterval,
		clock: systemClock{}, retry: RetryPolicy{Base: time.Second, Max: 15 * time.Minute, Jitter: func(delay time.Duration) time.Duration { return delay }},
	}
}

func (r *Runner) Run(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	ticker := time.NewTicker(r.pollInterval)
	defer ticker.Stop()
	for {
		worked, err := r.RunOnce(ctx)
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

func (r *Runner) RunOnce(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	now := r.clock.Now().UTC()
	job, claimed, err := r.store.Claim(ctx, r.workerID, now, r.lease)
	if err != nil || !claimed {
		return claimed, err
	}
	handler, exists := r.handlers[job.Kind]
	if !exists {
		_, err = r.store.Fail(ctx, job.ID, r.workerID, now, now, CodeUnknownHandler, true)
		return true, err
	}
	handlerErr := invokeHandler(ctx, handler, job)
	if handlerErr == nil {
		_, err = r.store.Complete(ctx, job.ID, r.workerID, r.clock.Now().UTC())
		return true, err
	}
	code, permanent := CodeHandlerFailed, false
	var permanentFailure permanentError
	if errors.As(handlerErr, &permanentFailure) {
		code, permanent = CodePermanentFailure, true
	}
	var panicFailure handlerPanicError
	if errors.As(handlerErr, &panicFailure) {
		code = CodeHandlerPanic
	}
	failureTime := r.clock.Now().UTC()
	_, err = r.store.Fail(ctx, job.ID, r.workerID, failureTime, failureTime.Add(r.backoff(job.Attempts)), code, permanent)
	return true, err
}

func (r *Runner) backoff(attempt int) time.Duration {
	delay := r.retry.Base
	for n := 0; n < attempt && delay < r.retry.Max; n++ {
		delay *= 2
		if delay > r.retry.Max {
			delay = r.retry.Max
		}
	}
	if r.retry.Jitter != nil {
		delay = r.retry.Jitter(delay)
	}
	if delay < 0 {
		return 0
	}
	if delay > r.retry.Max {
		return r.retry.Max
	}
	return delay
}

type handlerPanicError struct{ value any }

func (e handlerPanicError) Error() string { return fmt.Sprintf("job handler panic: %v", e.value) }

func invokeHandler(ctx context.Context, handler Handler, job Job) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = handlerPanicError{value: value}
		}
	}()
	return handler.Handle(ctx, job)
}
