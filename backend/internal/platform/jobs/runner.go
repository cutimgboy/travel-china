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
	shutdown        context.Context
	cleanup         context.Context
	cleanupCancel   context.CancelFunc
	forced          bool
	operation       *activeOperation
	nextOperation   uint64
}

type activeAttempt struct {
	cancel context.CancelFunc
	force  chan struct{}
	budget *handlerCleanupBudget
}

type activeOperation struct {
	generation           uint64
	cancel               context.CancelFunc
	lifecycleInterrupted bool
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

// Quiesce latches the earliest shutdown budget for all later lease and
// terminal operations without canceling the active handler.
func (r *Runner) Quiesce(ctx context.Context) {
	ctx = nonNilContext(ctx)
	r.activeMu.Lock()
	changed := r.latchShutdownLocked(ctx)
	var cleanupCancels []context.CancelFunc
	var budgetInterrupt cleanupBudgetInterrupt
	var operationCancel context.CancelFunc
	if changed {
		budgetCtx := r.shutdown
		if r.forced {
			candidate, cancel := r.newForceCleanupContextLocked()
			_, cleanupCancels = r.latchCleanupLocked(candidate, cancel)
			budgetCtx = r.cleanup
		}
		if r.active != nil {
			budgetInterrupt = r.active.budget.rebudget(budgetCtx)
		}
		if r.operation != nil {
			r.operation.lifecycleInterrupted = true
			operationCancel = r.operation.cancel
		}
	}
	r.activeMu.Unlock()
	budgetInterrupt.apply()
	for _, cancel := range cleanupCancels {
		cancel()
	}
	if operationCancel != nil {
		operationCancel()
	}
}

// ForceStop latches the cleanup budget and cancels the current or next claimed
// attempt. Normal cancellation of Run merely stops new claims so an in-flight
// attempt can drain and finalize.
func (r *Runner) ForceStop(ctx context.Context) {
	ctx = nonNilContext(ctx)
	r.activeMu.Lock()
	r.latchShutdownLocked(ctx)
	r.forced = true
	candidate, cancelCandidate := r.newForceCleanupContextLocked()
	_, cleanupCancels := r.latchCleanupLocked(candidate, cancelCandidate)
	active := r.active
	var budgetInterrupt cleanupBudgetInterrupt
	if active != nil {
		budgetInterrupt = active.budget.rebudget(r.cleanup)
	}
	var operationCancel context.CancelFunc
	if r.operation != nil {
		r.operation.lifecycleInterrupted = true
		operationCancel = r.operation.cancel
	}
	r.activeMu.Unlock()
	budgetInterrupt.apply()
	for _, cancel := range cleanupCancels {
		cancel()
	}
	if active != nil {
		select {
		case active.force <- struct{}{}:
		default:
		}
		active.cancel()
	}
	if operationCancel != nil {
		operationCancel()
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
	handlerErr, leaseLost, handlerReturned, operationBase := r.invokeWithHeartbeat(ctx, handler, job)
	finishedAt := r.clock.Now().UTC()
	duration := nonNegativeDuration(finishedAt.Sub(startedAt))
	if leaseLost {
		r.observeFailure(ctx, job, CodeLeaseLost, false, duration)
		return true, nil
	}
	if !handlerReturned || errors.Is(handlerErr, ErrCleanupIncomplete) {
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

func (r *Runner) invokeWithHeartbeat(ctx context.Context, handler Handler, job Job) (error, bool, bool, context.Context) {
	handlerBase, cancel := context.WithCancel(context.WithoutCancel(ctx))
	budget := newHandlerCleanupBudget()
	handlerCtx := withHandlerCleanupBudget(handlerBase, budget)
	active := &activeAttempt{cancel: cancel, force: make(chan struct{}, 1), budget: budget}
	r.activeMu.Lock()
	r.active = active
	forced := r.forced
	budgetCtx := r.shutdown
	if forced {
		budgetCtx = r.cleanup
	}
	var budgetInterrupt cleanupBudgetInterrupt
	if budgetCtx != nil {
		budgetInterrupt = budget.rebudget(budgetCtx)
	}
	r.activeMu.Unlock()
	budgetInterrupt.apply()
	if forced {
		select {
		case active.force <- struct{}{}:
		default:
		}
		cancel()
	}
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
			return err, false, true, r.operationBase(ctx)
		case <-active.force:
			cancel()
			err, returned := r.waitForForcedHandler(active, result)
			return err, false, returned, r.operationBase(ctx)
		case <-handlerCtx.Done():
			select {
			case <-active.force:
				err, returned := r.waitForForcedHandler(active, result)
				return err, false, returned, r.operationBase(ctx)
			default:
				return handlerCtx.Err(), false, true, ctx
			}
		case <-ticks:
			now := r.clock.Now().UTC()
			renewCtx, finishRenew := r.beginOperation(ctx)
			renewed, err := r.store.Renew(renewCtx, job.ID, r.workerID, now, r.lease)
			lifecycleInterrupted := finishRenew()
			if lifecycleInterrupted {
				continue
			}
			if err != nil || !renewed {
				cancel()
				return nil, true, false, r.operationBase(ctx)
			}
		}
	}
}

func (r *Runner) waitForForcedHandler(active *activeAttempt, result <-chan error) (error, bool) {
	for {
		cleanup := active.budget.snapshot()
		if cleanup.outcomePublished {
			return cleanup.publishedOutcome, true
		}
		if cleanup.ctx == nil {
			return context.Canceled, true
		}
		select {
		case err := <-result:
			return err, true
		case <-cleanup.changed:
			continue
		case <-cleanup.ctx.Done():
		}
		cleanup = active.budget.snapshot()
		if cleanup.outcomePublished {
			return cleanup.publishedOutcome, true
		}
		if !cleanup.active {
			return context.Canceled, true
		}
		terminalCtx, cancelTerminal := boundedDetachedContext(r.operationBase(context.Background()), 10*time.Second)
		select {
		case err := <-result:
			cancelTerminal()
			return err, true
		case <-cleanup.changed:
			cancelTerminal()
			continue
		case <-terminalCtx.Done():
			cancelTerminal()
			cleanup = active.budget.snapshot()
			if cleanup.outcomePublished {
				return cleanup.publishedOutcome, true
			}
			return context.Canceled, false
		}
	}
}

func (r *Runner) newHeartbeatTicker(interval time.Duration) (<-chan time.Time, func()) {
	if r.heartbeatTicks != nil {
		return r.heartbeatTicks(interval)
	}
	ticker := time.NewTicker(interval)
	return ticker.C, ticker.Stop
}

func (r *Runner) beginOperation(ctx context.Context) (context.Context, func() bool) {
	r.activeMu.Lock()
	base := r.operationBaseLocked(ctx)
	timeout := r.lease / 3
	if timeout <= 0 || timeout > 10*time.Second {
		timeout = 10 * time.Second
	}
	if deadline, ok := base.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining < timeout {
			timeout = remaining
		}
	}
	var operationCtx context.Context
	var cancel context.CancelFunc
	if timeout <= 0 {
		operationCtx, cancel = context.WithCancel(context.Background())
		cancel()
	} else {
		operationCtx, cancel = context.WithTimeout(context.WithoutCancel(base), timeout)
	}
	r.nextOperation++
	operation := &activeOperation{generation: r.nextOperation, cancel: cancel}
	r.operation = operation
	r.activeMu.Unlock()
	return operationCtx, func() bool {
		cancel()
		r.activeMu.Lock()
		interrupted := operation.lifecycleInterrupted
		if r.operation == operation && r.operation.generation == operation.generation {
			r.operation = nil
		}
		r.activeMu.Unlock()
		return interrupted
	}
}

func (r *Runner) completeJob(ctx context.Context, job Job, now time.Time) (bool, error) {
	for {
		operationCtx, finish := r.beginOperation(ctx)
		completed, err := r.store.Complete(operationCtx, job.ID, r.workerID, now)
		interrupted := finish()
		if !interrupted || err == nil || r.operationBase(ctx).Err() != nil {
			return completed, err
		}
	}
}

func (r *Runner) failJob(ctx context.Context, job Job, now, availableAt time.Time, code string, permanent bool) (bool, error) {
	for {
		operationCtx, finish := r.beginOperation(ctx)
		failed, err := r.store.Fail(operationCtx, job.ID, r.workerID, now, availableAt, code, permanent)
		interrupted := finish()
		if !interrupted || err == nil || r.operationBase(ctx).Err() != nil {
			return failed, err
		}
	}
}

func (r *Runner) operationBase(ctx context.Context) context.Context {
	r.activeMu.Lock()
	defer r.activeMu.Unlock()
	return r.operationBaseLocked(ctx)
}

func (r *Runner) operationBaseLocked(ctx context.Context) context.Context {
	if r.shutdown != nil {
		return r.shutdown
	}
	return nonNilContext(ctx)
}

func (r *Runner) latchShutdownLocked(ctx context.Context) bool {
	if r.shutdown == nil || earlierContext(ctx, r.shutdown) {
		r.shutdown = ctx
		return true
	}
	return false
}

func (r *Runner) newForceCleanupContextLocked() (context.Context, context.CancelFunc) {
	wait := r.lease / 3
	if wait <= 0 || wait > 10*time.Second {
		wait = 10 * time.Second
	}
	if deadline, ok := r.shutdown.Deadline(); ok {
		if half := time.Until(deadline) / 2; half < wait {
			wait = half
		}
	}
	return boundedDetachedContext(r.shutdown, wait)
}

func (r *Runner) latchCleanupLocked(ctx context.Context, cancel context.CancelFunc) (bool, []context.CancelFunc) {
	if r.cleanup == nil || earlierContext(ctx, r.cleanup) {
		cancels := make([]context.CancelFunc, 0, 1)
		if r.cleanupCancel != nil {
			cancels = append(cancels, r.cleanupCancel)
		}
		r.cleanup, r.cleanupCancel = ctx, cancel
		return true, cancels
	}
	return false, []context.CancelFunc{cancel}
}

func earlierContext(candidate, current context.Context) bool {
	if current.Err() != nil {
		return false
	}
	if candidate.Err() != nil {
		return true
	}
	candidateDeadline, candidateHasDeadline := candidate.Deadline()
	currentDeadline, currentHasDeadline := current.Deadline()
	return candidateHasDeadline && (!currentHasDeadline || candidateDeadline.Before(currentDeadline))
}

func nonNilContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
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
