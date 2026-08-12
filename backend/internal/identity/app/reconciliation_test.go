package app

import (
	"context"
	"testing"
)

func TestReconciliationReportsControlledFindingsWithoutRepair(t *testing.T) {
	store := &reconciliationStoreStub{counts: map[FindingKind]int64{FindingOrphanSession: 2, FindingZeroSystemAdministrators: 1}}
	reconciler, err := NewReconciliation(store)
	if err != nil {
		t.Fatal(err)
	}
	report, err := reconciler.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Findings) != 2 || store.calls != 1 {
		t.Fatalf("report=%#v calls=%d", report, store.calls)
	}
}

type reconciliationStoreStub struct {
	counts map[FindingKind]int64
	calls  int
}

func (s *reconciliationStoreStub) FindingCounts(context.Context) (map[FindingKind]int64, error) {
	s.calls++
	return s.counts, nil
}
