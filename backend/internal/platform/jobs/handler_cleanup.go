package jobs

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrCleanupIncomplete marks a handler compensation operation that did not
// persist its business failure state. The Job attempt must remain running for
// lease expiry and sweep instead of being terminalized independently.
var ErrCleanupIncomplete = errors.New("handler cleanup incomplete")

func CleanupIncomplete(cause error) error {
	if cause == nil {
		return ErrCleanupIncomplete
	}
	return errors.Join(ErrCleanupIncomplete, cause)
}

type handlerCleanupBudgetKey struct{}

type handlerCleanupBudget struct {
	mu               sync.Mutex
	ctx              context.Context
	changed          chan struct{}
	nextOperation    uint64
	operations       map[uint64]*handlerCleanupOperation
	publishedOutcome error
	outcomePublished bool
}

type handlerCleanupOperation struct {
	cancel      context.CancelFunc
	interrupted bool
}

type cleanupBudgetInterrupt struct {
	changed chan struct{}
	cancels []context.CancelFunc
}

type handlerCleanupSnapshot struct {
	ctx              context.Context
	changed          <-chan struct{}
	active           bool
	publishedOutcome error
	outcomePublished bool
}

func newHandlerCleanupBudget() *handlerCleanupBudget {
	return &handlerCleanupBudget{
		changed:    make(chan struct{}),
		operations: make(map[uint64]*handlerCleanupOperation),
	}
}

func withHandlerCleanupBudget(ctx context.Context, budget *handlerCleanupBudget) context.Context {
	return context.WithValue(ctx, handlerCleanupBudgetKey{}, budget)
}

// BeginHandlerCleanup starts a cancellation-detached handler compensation
// operation. Runner lifecycle budgets, when present, clamp max and interrupt an
// in-flight operation so the caller can retry under an earlier budget. Finish
// atomically publishes the final handler outcome before making the operation
// inactive; a lifecycle-interrupted failed operation is not published because
// the caller must retry it under the new budget.
func BeginHandlerCleanup(ctx context.Context, max time.Duration) (context.Context, func(error, error) bool) {
	ctx = nonNilContext(ctx)
	budget, _ := ctx.Value(handlerCleanupBudgetKey{}).(*handlerCleanupBudget)
	if budget != nil {
		return budget.begin(ctx, max)
	}
	operationCtx, cancel := maxDetachedContext(max)
	return operationCtx, func(error, error) bool {
		cancel()
		return false
	}
}

func (b *handlerCleanupBudget) begin(_ context.Context, max time.Duration) (context.Context, func(error, error) bool) {
	b.mu.Lock()
	var operationCtx context.Context
	var cancel context.CancelFunc
	if b.ctx == nil {
		operationCtx, cancel = maxDetachedContext(max)
	} else {
		operationCtx, cancel = boundedDetachedContext(b.ctx, max)
	}
	b.nextOperation++
	generation := b.nextOperation
	operation := &handlerCleanupOperation{cancel: cancel}
	b.operations[generation] = operation
	b.mu.Unlock()
	return operationCtx, func(operationErr, finalHandlerOutcome error) bool {
		cancel()
		b.mu.Lock()
		interrupted := operation.interrupted
		var changed chan struct{}
		if b.operations[generation] == operation {
			if !interrupted || operationErr == nil {
				b.publishedOutcome = finalHandlerOutcome
				b.outcomePublished = true
			}
			delete(b.operations, generation)
			changed = b.changed
			b.changed = make(chan struct{})
		}
		b.mu.Unlock()
		if changed != nil {
			close(changed)
		}
		return interrupted
	}
}

func (b *handlerCleanupBudget) rebudget(ctx context.Context) cleanupBudgetInterrupt {
	ctx = nonNilContext(ctx)
	b.mu.Lock()
	if b.ctx != nil && !earlierContext(ctx, b.ctx) {
		b.mu.Unlock()
		return cleanupBudgetInterrupt{}
	}
	b.ctx = ctx
	changed := b.changed
	b.changed = make(chan struct{})
	cancels := make([]context.CancelFunc, 0, len(b.operations))
	for _, operation := range b.operations {
		operation.interrupted = true
		cancels = append(cancels, operation.cancel)
	}
	b.mu.Unlock()
	return cleanupBudgetInterrupt{changed: changed, cancels: cancels}
}

func (b *handlerCleanupBudget) snapshot() handlerCleanupSnapshot {
	b.mu.Lock()
	defer b.mu.Unlock()
	return handlerCleanupSnapshot{
		ctx:              b.ctx,
		changed:          b.changed,
		active:           len(b.operations) != 0,
		publishedOutcome: b.publishedOutcome,
		outcomePublished: b.outcomePublished,
	}
}

func (i cleanupBudgetInterrupt) apply() {
	if i.changed != nil {
		close(i.changed)
	}
	for _, cancel := range i.cancels {
		cancel()
	}
}

func maxDetachedContext(max time.Duration) (context.Context, context.CancelFunc) {
	if max <= 0 {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		return ctx, func() {}
	}
	return context.WithTimeout(context.Background(), max)
}

func boundedDetachedContext(base context.Context, max time.Duration) (context.Context, context.CancelFunc) {
	base = nonNilContext(base)
	if base.Err() != nil || max <= 0 {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		return ctx, func() {}
	}
	if deadline, ok := base.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			return ctx, func() {}
		}
		if remaining < max {
			max = remaining
		}
	}
	return context.WithTimeout(context.WithoutCancel(base), max)
}
