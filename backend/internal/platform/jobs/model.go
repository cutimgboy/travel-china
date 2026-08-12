package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
	StatusDead      Status = "dead"
)

const (
	CodeHandlerFailed           = "HANDLER_FAILED"
	CodePermanentFailure        = "PERMANENT_FAILURE"
	CodeHandlerPanic            = "HANDLER_PANIC"
	CodeUnknownHandler          = "UNKNOWN_HANDLER"
	CodeHandlerCanceled         = "HANDLER_CANCELED"
	CodeLeaseLost               = "LEASE_LOST"
	CodeLeaseExpiredMaxAttempts = "LEASE_EXPIRED_MAX_ATTEMPTS"
)

type Outcome string

const (
	OutcomeSucceeded Outcome = "succeeded"
	OutcomeRetry     Outcome = "retry"
	OutcomeDead      Outcome = "dead"
	OutcomeLeaseLost Outcome = "lease_lost"
)

type Observation struct {
	JobID      uuid.UUID
	EventID    uuid.UUID
	OccurredAt time.Time
	Kind       string
	Attempt    int
	Outcome    Outcome
	Code       string
	Dead       bool
	Duration   time.Duration
}

type OutcomeObserver interface {
	ObserveJobOutcome(context.Context, Observation)
}

type FailureObserver interface {
	ObserveJobFailure(context.Context, Observation)
}

type Job struct {
	ID             uuid.UUID
	Kind           string
	DedupeKey      string
	Payload        json.RawMessage
	Status         Status
	Attempts       int
	MaxAttempts    int
	AvailableAt    time.Time
	LeaseOwner     string
	LeaseExpiresAt *time.Time
	LastErrorCode  string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	CompletedAt    *time.Time
}

type Spec struct {
	Kind        string
	DedupeKey   string
	Payload     json.RawMessage
	MaxAttempts int
}

type ReplayRequest struct {
	JobID        uuid.UUID
	OperatorID   uuid.UUID
	OperatorName string
	Reason       string
}

type permanentError struct{ error }

func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return permanentError{err}
}

func (e permanentError) Unwrap() error { return e.error }

func IsPermanent(err error) bool {
	var target permanentError
	return errors.As(err, &target)
}
