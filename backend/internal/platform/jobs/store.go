package jobs

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Store interface {
	Claim(ctx context.Context, owner string, now time.Time, lease time.Duration) (Job, bool, error)
	Renew(ctx context.Context, id uuid.UUID, owner string, now time.Time, lease time.Duration) (bool, error)
	Complete(ctx context.Context, id uuid.UUID, owner string, now time.Time) (bool, error)
	Fail(ctx context.Context, id uuid.UUID, owner string, now, availableAt time.Time, errorCode string, permanent bool) (bool, error)
	Replay(ctx context.Context, id uuid.UUID, now time.Time) (bool, error)
}

type Enqueuer interface {
	Enqueue(ctx context.Context, spec Spec, now time.Time) (bool, error)
}
