package jobs

import (
	"context"
	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"testing"
)

func TestIdentityReconciliationHandlerValidatesPayloadAndReportsOnly(t *testing.T) {
	app := &reconciliationAppStub{}
	handler, err := NewIdentityReconciliationHandler(app, nil)
	if err != nil {
		t.Fatal(err)
	}
	if handler.Kind() != IdentityReconciliationJobKind {
		t.Fatalf("kind=%s", handler.Kind())
	}
	if err = handler.Handle(context.Background(), Job{Kind: IdentityReconciliationJobKind, Payload: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	if app.calls != 1 {
		t.Fatalf("calls=%d", app.calls)
	}
	if err = handler.Handle(context.Background(), Job{Kind: IdentityReconciliationJobKind, Payload: []byte(`{"repair":true}`)}); err == nil {
		t.Fatal("repair payload accepted")
	}
}

type reconciliationAppStub struct{ calls int }

func (s *reconciliationAppStub) Run(context.Context) (identityapp.ReconciliationReport, error) {
	s.calls++
	return identityapp.ReconciliationReport{Findings: []identityapp.Finding{{Kind: identityapp.FindingOrphanSession, Count: 1}}}, nil
}
