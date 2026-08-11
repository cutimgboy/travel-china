package importing

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
)

func TestJobHandlerProcessesBatchIdentityFromDurablePayload(t *testing.T) {
	batchID, jobID := uuid.New(), uuid.New()
	processor := &recordingBatchProcessor{}
	handler := NewJobHandler(processor)
	payload, _ := json.Marshal(map[string]string{"batchId": batchID.String()})

	if err := handler.Handle(context.Background(), jobs.Job{ID: jobID, Kind: "poi_import.process", Payload: payload}); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if processor.batchID != batchID || processor.jobID != jobID || processor.calls != 1 {
		t.Fatalf("processor call = batch:%s job:%s calls:%d", processor.batchID, processor.jobID, processor.calls)
	}
}

func TestJobHandlerTreatsInvalidPayloadAsPermanent(t *testing.T) {
	for _, payload := range []json.RawMessage{json.RawMessage(`{}`), json.RawMessage(`{"batchId":"not-a-uuid"}`), json.RawMessage(`[]`)} {
		handler := NewJobHandler(&recordingBatchProcessor{})
		err := handler.Handle(context.Background(), jobs.Job{ID: uuid.New(), Kind: "poi_import.process", Payload: payload})
		if err == nil || !jobs.IsPermanent(err) {
			t.Fatalf("Handle(%s) error = %v, want permanent wrapped error", payload, err)
		}
	}
}

type recordingBatchProcessor struct {
	batchID uuid.UUID
	jobID   uuid.UUID
	calls   int
}

func (p *recordingBatchProcessor) ProcessBatch(_ context.Context, batchID, jobID uuid.UUID) error {
	p.batchID, p.jobID = batchID, jobID
	p.calls++
	return nil
}
