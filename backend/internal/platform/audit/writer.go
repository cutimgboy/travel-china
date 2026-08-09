package audit

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Entry is the transaction-ready audit fact shared by module transaction
// stores. Persistence adapters decide how to represent before/after state.
type Entry struct {
	ID            uuid.UUID
	ActorID       *uuid.UUID
	ActorName     string
	Action        string
	ObjectKind    string
	ObjectID      uuid.UUID
	BeforeVersion int64
	AfterVersion  int64
	RequestID     string
	OccurredAt    time.Time
}

// Writer is embedded by a module's transaction-scoped store. Implementations
// must append the audit row in the same transaction as the governed mutation.
type Writer interface {
	AppendAudit(ctx context.Context, entry Entry) error
}
