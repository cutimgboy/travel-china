package outbox

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	CodeMapperFailed   = "MAPPER_FAILED"
	CodeInvalidJobSpec = "INVALID_JOB_SPEC"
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

type DispatchFailure struct {
	EventID       uuid.UUID
	EventKind     string
	Attempts      int
	ErrorCode     string
	NextAttemptAt time.Time
}

type DispatchFailureObserver interface {
	ObserveOutboxDispatchFailure(context.Context, DispatchFailure)
}
