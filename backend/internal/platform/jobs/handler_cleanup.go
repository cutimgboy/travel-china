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
	mu            sync.Mutex
	ctx           context.Context
	changed       chan struct{}
	nextOperation uint64
	operations    map[uint64]*handlerCleanupOperation
}

type handlerCleanupOperation struct {
	cancel      context.CancelFunc
	interrupted bool
}

type cleanupBudgetInterrupt struct {
	changed chan struct{}
	cancels []context.CancelFunc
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
// in-flight operation so the caller can retry under an earlier budget.
func BeginHandlerCleanup(ctx context.Context, max time.Duration) (context.Context, func() bool) {
	ctx = nonNilContext(ctx)
	budget, _ := ctx.Value(handlerCleanupBudgetKey{}).(*handlerCleanupBudget)
	if budget != nil {
		return budget.begin(ctx, max)
	}
	operationCtx, cancel := maxDetachedContext(max)
	return operationCtx, func() bool {
		cancel()
		return false
	}
}

func (b *handlerCleanupBudget) begin(_ context.Context, max time.Duration) (context.Context, func() bool) {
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
	return operationCtx, func() bool {
		cancel()
		b.mu.Lock()
		interrupted := operation.interrupted
		if b.operations[generation] == operation {
			delete(b.operations, generation)
		}
		b.mu.Unlock()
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

func (b *handlerCleanupBudget) snapshot() (context.Context, <-chan struct{}) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.ctx, b.changed
}

func (b *handlerCleanupBudget) hasActiveOperation() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.operations) != 0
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
