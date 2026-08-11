package poi

import (
	"context"
	"testing"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
)

func TestReferenceReconcilerReturnsCountsAndBoundedSamplesOnly(t *testing.T) {
	first, second, third := uuid.New(), uuid.New(), uuid.New()
	store := &referenceStoreStub{rows: []OrphanFinding{
		{Family: FamilyCity, Count: 3, SampleIDs: []uuid.UUID{first, second, third}},
		{Family: FamilyImportJob, Count: 1, SampleIDs: []uuid.UUID{third}},
		{Family: FamilyOutboxAggregate, Count: 0},
	}}
	reconciler := NewReferenceReconciler(store, 2)

	report, err := reconciler.Reconcile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if report.Total != 4 || len(report.Families) != 3 {
		t.Fatalf("report = %#v", report)
	}
	city := report.Families[0]
	if city.Family != FamilyCity || city.Count != 3 || len(city.SampleIDs) != 2 || city.SampleIDs[0] != first || city.SampleIDs[1] != second {
		t.Fatalf("city finding = %#v", city)
	}
	if store.calls != 1 || store.limit != 2 {
		t.Fatalf("store call = calls:%d limit:%d", store.calls, store.limit)
	}
}

func TestReferenceReconcilerUsesSafeDefaultSampleLimit(t *testing.T) {
	store := &referenceStoreStub{}
	if _, err := NewReferenceReconciler(store, 0).Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if store.limit != 10 {
		t.Fatalf("default sample limit = %d, want 10", store.limit)
	}
}

func TestReferenceReconcileJobReportsWithoutRepairing(t *testing.T) {
	orphanID := uuid.New()
	store := &referenceStoreStub{rows: []OrphanFinding{{Family: FamilyCity, Count: 1, SampleIDs: []uuid.UUID{orphanID}}}}
	observer := &referenceObserverStub{}
	handler := NewReferenceJobHandler(NewReferenceReconciler(store, 5), observer)
	jobID := uuid.New()
	dedupeKey := "reference.reconcile:2026-08-11T08:00:00Z"

	if handler.Kind() != "reference.reconcile" {
		t.Fatalf("handler kind = %q", handler.Kind())
	}
	if err := handler.Handle(context.Background(), jobs.Job{ID: jobID, Kind: "reference.reconcile", DedupeKey: dedupeKey}); err != nil {
		t.Fatal(err)
	}
	if observer.calls != 1 || observer.observation.JobID != jobID || observer.observation.DedupeKey != dedupeKey || observer.observation.Report.Total != 1 || observer.observation.Report.Families[0].SampleIDs[0] != orphanID {
		t.Fatalf("observer = calls:%d observation:%#v", observer.calls, observer.observation)
	}
}

type referenceStoreStub struct {
	rows  []OrphanFinding
	limit int
	calls int
}

func (s *referenceStoreStub) FindOrphans(_ context.Context, sampleLimit int) ([]OrphanFinding, error) {
	s.calls++
	s.limit = sampleLimit
	return s.rows, nil
}

type referenceObserverStub struct {
	observation ReferenceObservation
	calls       int
}

func (o *referenceObserverStub) ObserveReferenceOrphans(_ context.Context, observation ReferenceObservation) {
	o.calls++
	o.observation = observation
}
