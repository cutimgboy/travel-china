package outbox

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID                     uuid.UUID
	Kind                   string
	AggregateKind          string
	AggregateID            uuid.UUID
	Payload                json.RawMessage
	OccurredAt             time.Time
	DispatchedAt           *time.Time
	DispatchAttempts       int
	NextAttemptAt          *time.Time
	DispatchOwner          string
	DispatchLeaseExpiresAt *time.Time
	LastErrorCode          string
}
