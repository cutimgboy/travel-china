package importing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
)

type BatchProcessor interface {
	ProcessBatch(ctx context.Context, batchID uuid.UUID, attempt ProcessAttempt) error
}

type JobHandler struct{ processor BatchProcessor }

type ProcessJobPayload struct {
	BatchID       uuid.UUID
	ParserVersion string
}

func DecodeProcessJobPayload(raw json.RawMessage) (ProcessJobPayload, error) {
	var wire struct {
		BatchID       string `json:"batchId"`
		ParserVersion string `json:"parserVersion"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if err := decoder.Decode(&wire); err != nil {
		return ProcessJobPayload{}, fmt.Errorf("decode import job payload: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return ProcessJobPayload{}, errors.New("decode import job payload: trailing JSON value")
	}
	batchID, err := uuid.Parse(wire.BatchID)
	if err != nil || batchID == uuid.Nil {
		return ProcessJobPayload{}, errors.New("import job batchId must be a UUID")
	}
	if wire.ParserVersion == "" {
		wire.ParserVersion = SchemaVersionV1
	}
	return ProcessJobPayload{BatchID: batchID, ParserVersion: wire.ParserVersion}, nil
}

func NewJobHandler(processor BatchProcessor) *JobHandler { return &JobHandler{processor: processor} }

func (*JobHandler) Kind() string { return "poi_import.process" }

func (h *JobHandler) Handle(ctx context.Context, job jobs.Job) error {
	if h.processor == nil {
		return jobs.Permanent(errors.New("import batch processor is required"))
	}
	payload, err := DecodeProcessJobPayload(job.Payload)
	if err != nil {
		return jobs.Permanent(err)
	}
	if job.Attempts < 1 || job.LeaseOwner == "" {
		return jobs.Permanent(errors.New("import job requires a claimed attempt and lease owner"))
	}
	return h.processor.ProcessBatch(ctx, payload.BatchID, ProcessAttempt{JobID: job.ID, Attempt: job.Attempts, LeaseOwner: job.LeaseOwner})
}

var _ jobs.Handler = (*JobHandler)(nil)
