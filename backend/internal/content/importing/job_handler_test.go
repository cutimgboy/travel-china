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
	job := jobs.Job{ID: jobID, Kind: "poi_import.process", Payload: payload, Attempts: 2, LeaseOwner: "worker-b"}

	if err := handler.Handle(context.Background(), job); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	wantAttempt := ProcessAttempt{JobID: jobID, Attempt: 2, LeaseOwner: "worker-b"}
	if processor.batchID != batchID || processor.attempt != wantAttempt || processor.calls != 1 {
		t.Fatalf("processor call = batch:%s attempt:%#v calls:%d", processor.batchID, processor.attempt, processor.calls)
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
	attempt ProcessAttempt
	calls   int
}

func (p *recordingBatchProcessor) ProcessBatch(_ context.Context, batchID uuid.UUID, attempt ProcessAttempt) error {
	p.batchID, p.attempt = batchID, attempt
	p.calls++
	return nil
}
