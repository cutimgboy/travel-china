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

	if handler.Kind() != "reference.reconcile" {
		t.Fatalf("handler kind = %q", handler.Kind())
	}
	if err := handler.Handle(context.Background(), jobs.Job{ID: uuid.New(), Kind: "reference.reconcile"}); err != nil {
		t.Fatal(err)
	}
	if observer.calls != 1 || observer.report.Total != 1 || observer.report.Families[0].SampleIDs[0] != orphanID {
		t.Fatalf("observer = calls:%d report:%#v", observer.calls, observer.report)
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
	report OrphanReport
	calls  int
}

func (o *referenceObserverStub) ObserveReferenceOrphans(_ context.Context, report OrphanReport) {
	o.calls++
	o.report = report
}
