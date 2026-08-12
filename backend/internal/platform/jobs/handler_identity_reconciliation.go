package jobs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"io"
)

const IdentityReconciliationJobKind = "identity.reconcile"

type IdentityFindingObserver interface {
	ObserveIdentityFinding(context.Context, identityapp.Finding)
}
type IdentityReconciliationHandler struct {
	app      identityapp.Reconciliation
	observer IdentityFindingObserver
}

func NewIdentityReconciliationHandler(app identityapp.Reconciliation, observer IdentityFindingObserver) (*IdentityReconciliationHandler, error) {
	if app == nil {
		return nil, errors.New("identity reconciliation application required")
	}
	return &IdentityReconciliationHandler{app, observer}, nil
}
func (*IdentityReconciliationHandler) Kind() string { return IdentityReconciliationJobKind }
func (h *IdentityReconciliationHandler) Handle(ctx context.Context, job Job) error {
	if job.Kind != IdentityReconciliationJobKind || !validEmptyPayload(job.Payload) {
		return Permanent(errors.New("invalid identity reconciliation payload"))
	}
	report, err := h.app.Run(ctx)
	if err != nil {
		return err
	}
	if h.observer != nil {
		for _, finding := range report.Findings {
			h.observer.ObserveIdentityFinding(ctx, finding)
		}
	}
	return nil
}
func validEmptyPayload(raw []byte) bool {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	var payload map[string]any
	if decoder.Decode(&payload) != nil || len(payload) != 0 {
		return false
	}
	return errors.Is(decoder.Decode(&struct{}{}), io.EOF)
}

var _ Handler = (*IdentityReconciliationHandler)(nil)
