package importing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
)

type BatchProcessor interface {
	ProcessBatch(ctx context.Context, batchID uuid.UUID, attempt ProcessAttempt) error
}

type JobHandler struct{ processor BatchProcessor }

func NewJobHandler(processor BatchProcessor) *JobHandler { return &JobHandler{processor: processor} }

func (*JobHandler) Kind() string { return "poi_import.process" }

func (h *JobHandler) Handle(ctx context.Context, job jobs.Job) error {
	if h.processor == nil {
		return jobs.Permanent(errors.New("import batch processor is required"))
	}
	var payload struct {
		BatchID string `json:"batchId"`
	}
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return jobs.Permanent(fmt.Errorf("decode import job payload: %w", err))
	}
	batchID, err := uuid.Parse(payload.BatchID)
	if err != nil || batchID == uuid.Nil {
		return jobs.Permanent(errors.New("import job batchId must be a UUID"))
	}
	if job.Attempts < 1 || job.LeaseOwner == "" {
		return jobs.Permanent(errors.New("import job requires a claimed attempt and lease owner"))
	}
	return h.processor.ProcessBatch(ctx, batchID, ProcessAttempt{JobID: job.ID, Attempt: job.Attempts, LeaseOwner: job.LeaseOwner})
}

var _ jobs.Handler = (*JobHandler)(nil)
