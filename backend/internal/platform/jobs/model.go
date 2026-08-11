package jobs

import (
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
	CodeHandlerFailed    = "HANDLER_FAILED"
	CodePermanentFailure = "PERMANENT_FAILURE"
	CodeHandlerPanic     = "HANDLER_PANIC"
	CodeUnknownHandler   = "UNKNOWN_HANDLER"
)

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
