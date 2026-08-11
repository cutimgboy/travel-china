package jobs

import (
	"context"
	"errors"
	"fmt"
	"sync"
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
	store           Store
	handlers        map[string]Handler
	workerID        string
	lease           time.Duration
	pollInterval    time.Duration
	clock           Clock
	retry           RetryPolicy
	failureObserver FailureObserver
	outcomeObserver OutcomeObserver
	heartbeatTicks  func(time.Duration) (<-chan time.Time, func())
	activeMu        sync.Mutex
	active          *activeAttempt
}

type activeAttempt struct {
	cancel context.CancelFunc
	force  chan context.Context
}

type RunnerOption func(*Runner)

func WithFailureObserver(observer FailureObserver) RunnerOption {
	return func(runner *Runner) { runner.failureObserver = observer }
}

func WithOutcomeObserver(observer OutcomeObserver) RunnerOption {
	return func(runner *Runner) { runner.outcomeObserver = observer }
}

func NewRunner(store Store, handlers map[string]Handler, workerID string, lease, pollInterval time.Duration, options ...RunnerOption) *Runner {
	runner := &Runner{
		store: store, handlers: handlers, workerID: workerID, lease: lease, pollInterval: pollInterval,
		clock: systemClock{}, retry: RetryPolicy{Base: time.Second, Max: 15 * time.Minute, Jitter: func(delay time.Duration) time.Duration { return delay }},
	}
	for _, apply := range options {
		if apply != nil {
			apply(runner)
		}
	}
	return runner
}

// ForceStop cancels only the currently running handler and gives that attempt
// the caller's remaining cleanup budget. Normal cancellation of Run merely
// stops new claims so an in-flight attempt can drain and finalize.
func (r *Runner) ForceStop(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	r.activeMu.Lock()
	defer r.activeMu.Unlock()
	if r.active != nil {
		select {
		case r.active.force <- ctx:
		default:
		}
		r.active.cancel()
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
	expired, err := r.store.SweepExpired(ctx, now)
	if err != nil {
		return false, err
	}
	job, claimed, err := r.store.Claim(ctx, r.workerID, now, r.lease)
	if err != nil || !claimed {
		return claimed || len(expired) != 0, err
	}
	handler, exists := r.handlers[job.Kind]
	if !exists {
		failureTime := r.clock.Now().UTC()
		updated, failErr := r.failJob(ctx, job, failureTime, failureTime, CodeUnknownHandler, true)
		if updated {
			r.observeFailure(ctx, job, CodeUnknownHandler, true, failureTime.Sub(now))
		}
		err = failErr
		return true, err
	}
	startedAt := r.clock.Now().UTC()
	handlerErr, leaseLost, operationBase := r.invokeWithHeartbeat(ctx, handler, job)
	finishedAt := r.clock.Now().UTC()
	duration := nonNegativeDuration(finishedAt.Sub(startedAt))
	if leaseLost {
		r.observeFailure(ctx, job, CodeLeaseLost, false, duration)
		return true, nil
	}
	if handlerErr == nil {
		completed, completeErr := r.completeJob(operationBase, job, finishedAt)
		if !completed && completeErr == nil {
			r.observeFailure(ctx, job, CodeLeaseLost, false, duration)
			return true, nil
		}
		if completed {
			r.observeOutcome(ctx, Observation{JobID: job.ID, Kind: job.Kind, Attempt: job.Attempts, Outcome: OutcomeSucceeded, Duration: duration})
		}
		err = completeErr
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
	if errors.Is(handlerErr, context.Canceled) {
		code = CodeHandlerCanceled
	}
	failureTime := finishedAt
	dead := permanent || job.Attempts >= job.MaxAttempts
	updated, failErr := r.failJob(operationBase, job, failureTime, failureTime.Add(r.backoff(job.Attempts)), code, permanent)
	if updated {
		r.observeFailure(ctx, job, code, dead, duration)
	} else if failErr == nil {
		r.observeFailure(ctx, job, CodeLeaseLost, false, duration)
	}
	err = failErr
	return true, err
}

func (r *Runner) invokeWithHeartbeat(ctx context.Context, handler Handler, job Job) (error, bool, context.Context) {
	handlerCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	active := &activeAttempt{cancel: cancel, force: make(chan context.Context, 1)}
	r.activeMu.Lock()
	r.active = active
	r.activeMu.Unlock()
	defer func() {
		cancel()
		r.activeMu.Lock()
		if r.active == active {
			r.active = nil
		}
		r.activeMu.Unlock()
	}()
	result := make(chan error, 1)
	go func() { result <- invokeHandler(handlerCtx, handler, job) }()
	interval := r.lease / 3
	if interval <= 0 {
		interval = time.Millisecond
	}
	ticks, stop := r.newHeartbeatTicker(interval)
	defer stop()
	for {
		select {
		case err := <-result:
			select {
			case forceCtx := <-active.force:
				return err, false, forceCtx
			default:
				return err, false, ctx
			}
		case forceCtx := <-active.force:
			cancel()
			return r.waitForForcedHandler(forceCtx, result), false, forceCtx
		case <-handlerCtx.Done():
			select {
			case forceCtx := <-active.force:
				return r.waitForForcedHandler(forceCtx, result), false, forceCtx
			default:
				return handlerCtx.Err(), false, ctx
			}
		case <-ticks:
			now := r.clock.Now().UTC()
			renewCtx, renewCancel := r.operationContext(ctx)
			renewed, err := r.store.Renew(renewCtx, job.ID, r.workerID, now, r.lease)
			renewCancel()
			if err != nil || !renewed {
				cancel()
				return nil, true, ctx
			}
		}
	}
}

func (r *Runner) waitForForcedHandler(forceCtx context.Context, result <-chan error) error {
	if err := forceCtx.Err(); err != nil {
		return context.Canceled
	}
	wait := r.lease / 3
	if wait <= 0 || wait > 10*time.Second {
		wait = 10 * time.Second
	}
	if deadline, ok := forceCtx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return context.Canceled
		}
		if half := remaining / 2; half < wait {
			wait = half
		}
	}
	if wait <= 0 {
		return context.Canceled
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case err := <-result:
		return err
	case <-forceCtx.Done():
		return context.Canceled
	case <-timer.C:
		return context.Canceled
	}
}

func (r *Runner) newHeartbeatTicker(interval time.Duration) (<-chan time.Time, func()) {
	if r.heartbeatTicks != nil {
		return r.heartbeatTicks(interval)
	}
	ticker := time.NewTicker(interval)
	return ticker.C, ticker.Stop
}

func (r *Runner) operationContext(ctx context.Context) (context.Context, context.CancelFunc) {
	timeout := r.lease / 3
	if timeout <= 0 || timeout > 10*time.Second {
		timeout = 10 * time.Second
	}
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining < timeout {
			timeout = remaining
		}
	}
	if timeout <= 0 {
		operationCtx, cancel := context.WithCancel(context.Background())
		cancel()
		return operationCtx, func() {}
	}
	return context.WithTimeout(context.WithoutCancel(ctx), timeout)
}

func (r *Runner) completeJob(ctx context.Context, job Job, now time.Time) (bool, error) {
	operationCtx, cancel := r.operationContext(ctx)
	defer cancel()
	return r.store.Complete(operationCtx, job.ID, r.workerID, now)
}

func (r *Runner) failJob(ctx context.Context, job Job, now, availableAt time.Time, code string, permanent bool) (bool, error) {
	operationCtx, cancel := r.operationContext(ctx)
	defer cancel()
	return r.store.Fail(operationCtx, job.ID, r.workerID, now, availableAt, code, permanent)
}

func (r *Runner) observeFailure(ctx context.Context, job Job, code string, dead bool, duration time.Duration) {
	outcome := OutcomeRetry
	if dead {
		outcome = OutcomeDead
	}
	if code == CodeLeaseLost {
		outcome = OutcomeLeaseLost
	}
	observation := Observation{JobID: job.ID, Kind: job.Kind, Attempt: job.Attempts, Outcome: outcome, Code: code, Dead: dead, Duration: nonNegativeDuration(duration)}
	if r.failureObserver != nil {
		r.failureObserver.ObserveJobFailure(context.WithoutCancel(ctx), observation)
	}
	r.observeOutcome(ctx, observation)
}

func (r *Runner) observeOutcome(ctx context.Context, observation Observation) {
	if r.outcomeObserver != nil {
		r.outcomeObserver.ObserveJobOutcome(context.WithoutCancel(ctx), observation)
	}
}

func nonNegativeDuration(value time.Duration) time.Duration {
	if value < 0 {
		return 0
	}
	return value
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
