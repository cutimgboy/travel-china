package bootstrap

import (
	"context"
	"testing"
	"time"
)

func TestRunUntilCancelledUsesConfiguredShutdownTimeout(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var deadline time.Time
	err := runUntilCancelled(ctx, 25*time.Millisecond, func(shutdownCtx context.Context) error {
		deadline, _ = shutdownCtx.Deadline()
		return nil
	})
	if err != nil {
		t.Fatalf("runUntilCancelled() error = %v", err)
	}
	remaining := time.Until(deadline)
	if deadline.IsZero() || remaining <= 0 || remaining > 25*time.Millisecond {
		t.Fatalf("shutdown deadline remaining = %s, want configured timeout", remaining)
	}
}
