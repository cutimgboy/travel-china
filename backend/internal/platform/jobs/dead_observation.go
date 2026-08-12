package jobs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	DeadEventKind          = "platform.job.dead"
	DeadObservationJobKind = "platform.job.dead.observe"
)

type DeadObservationPayload struct {
	EventID    uuid.UUID `json:"eventId"`
	OccurredAt time.Time `json:"occurredAt"`
	JobID      uuid.UUID `json:"jobId"`
	Kind       string    `json:"kind"`
	DedupeKey  string    `json:"dedupeKey"`
	Attempt    int       `json:"attempt"`
	Code       string    `json:"code"`
}

func DecodeDeadObservationPayload(raw json.RawMessage) (DeadObservationPayload, error) {
	var payload DeadObservationPayload
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		return DeadObservationPayload{}, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return DeadObservationPayload{}, errors.New("dead observation payload has trailing JSON")
	}
	payload.Kind = strings.TrimSpace(payload.Kind)
	payload.DedupeKey = strings.TrimSpace(payload.DedupeKey)
	if payload.EventID == uuid.Nil || payload.OccurredAt.IsZero() || payload.JobID == uuid.Nil || payload.Kind == "" || payload.Kind == DeadObservationJobKind || payload.DedupeKey == "" || payload.Attempt < 1 || payload.Code != CodeLeaseExpiredMaxAttempts {
		return DeadObservationPayload{}, errors.New("invalid dead observation payload")
	}
	return payload, nil
}

type DeadObservationHandler struct {
	failure FailureObserver
	outcome OutcomeObserver
}

func NewDeadObservationHandler(failure FailureObserver, outcome OutcomeObserver) *DeadObservationHandler {
	return &DeadObservationHandler{failure: failure, outcome: outcome}
}

func (*DeadObservationHandler) Kind() string { return DeadObservationJobKind }

func (h *DeadObservationHandler) Handle(ctx context.Context, job Job) error {
	payload, err := DecodeDeadObservationPayload(job.Payload)
	if err != nil {
		return Permanent(err)
	}
	observation := Observation{
		JobID: payload.JobID, EventID: payload.EventID, OccurredAt: payload.OccurredAt,
		Kind: payload.Kind, Attempt: payload.Attempt,
		Outcome: OutcomeDead, Code: payload.Code, Dead: true,
	}
	if h.failure != nil {
		h.failure.ObserveJobFailure(ctx, observation)
	}
	if h.outcome != nil {
		h.outcome.ObserveJobOutcome(ctx, observation)
	}
	return nil
}

var _ Handler = (*DeadObservationHandler)(nil)
