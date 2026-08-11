package jobs

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestDeadObservationHandlerDeliversStableOriginalJobIdentity(t *testing.T) {
	originalID := uuid.New()
	observer := &recordingDeadObservationObserver{}
	handler := NewDeadObservationHandler(observer, observer)
	payload := []byte(`{"jobId":"` + originalID.String() + `","kind":"poi_import.process","dedupeKey":"batch:v1","attempt":5,"code":"LEASE_EXPIRED_MAX_ATTEMPTS"}`)
	if err := handler.Handle(context.Background(), Job{ID: uuid.New(), Kind: DeadObservationJobKind, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	want := Observation{JobID: originalID, Kind: "poi_import.process", Attempt: 5, Outcome: OutcomeDead, Code: CodeLeaseExpiredMaxAttempts, Dead: true}
	if len(observer.failures) != 1 || len(observer.outcomes) != 1 || observer.failures[0] != want || observer.outcomes[0] != want {
		t.Fatalf("delivered dead observations = failures:%#v outcomes:%#v", observer.failures, observer.outcomes)
	}
	if err := handler.Handle(context.Background(), Job{Kind: DeadObservationJobKind, Payload: []byte(`{"jobId":"` + originalID.String() + `","kind":"platform.job.dead.observe","dedupeKey":"recursive","attempt":1,"code":"LEASE_EXPIRED_MAX_ATTEMPTS"}`)}); err == nil {
		t.Fatal("recursive dead-observation payload succeeded")
	}
}

type recordingDeadObservationObserver struct {
	failures []Observation
	outcomes []Observation
}

func (o *recordingDeadObservationObserver) ObserveJobFailure(_ context.Context, observation Observation) {
	o.failures = append(o.failures, observation)
}

func (o *recordingDeadObservationObserver) ObserveJobOutcome(_ context.Context, observation Observation) {
	o.outcomes = append(o.outcomes, observation)
}
