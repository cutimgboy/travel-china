package outbox

import (
	"context"
	"time"
)

type Store interface {
	Handoff(ctx context.Context, owner string, now time.Time, lease time.Duration, mappers map[string]Mapper) (bool, error)
	CountUndispatched(ctx context.Context) (map[string]int64, error)
}

type BacklogCounter interface {
	CountUndispatched(ctx context.Context) (map[string]int64, error)
}
