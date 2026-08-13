package app

import (
	"context"
	"errors"
	"sort"
)

type FindingKind string

const (
	FindingActiveWithoutCredential      FindingKind = "active_without_credential"
	FindingOrphanCredential             FindingKind = "orphan_credential"
	FindingOrphanAdminAccountActor      FindingKind = "orphan_admin_account_actor_reference"
	FindingOrphanRoleActor              FindingKind = "orphan_role_actor_reference"
	FindingOrphanRolePermission         FindingKind = "orphan_role_permission"
	FindingOrphanAdminRole              FindingKind = "orphan_admin_role"
	FindingOrphanSession                FindingKind = "orphan_session"
	FindingOrphanOneTimeToken           FindingKind = "orphan_one_time_token"
	FindingOrphanSecurityEventReference FindingKind = "orphan_security_event_reference"
	FindingOrphanIdempotencyReference   FindingKind = "orphan_idempotency_reference"
	FindingOrphanIdentityAuditReference FindingKind = "orphan_identity_audit_reference"
	FindingIllegalSystemOnlyRelation    FindingKind = "illegal_system_only_relation"
	FindingMalformedProtectedRole       FindingKind = "malformed_protected_role"
	FindingPermissionCatalogDrift       FindingKind = "permission_catalog_drift"
	FindingZeroSystemAdministrators     FindingKind = "zero_effective_system_administrators"
)

var ControlledFindingKinds = []FindingKind{
	FindingActiveWithoutCredential,
	FindingOrphanCredential,
	FindingOrphanAdminAccountActor,
	FindingOrphanRoleActor,
	FindingOrphanRolePermission,
	FindingOrphanAdminRole,
	FindingOrphanSession,
	FindingOrphanOneTimeToken,
	FindingOrphanSecurityEventReference,
	FindingOrphanIdempotencyReference,
	FindingOrphanIdentityAuditReference,
	FindingIllegalSystemOnlyRelation,
	FindingMalformedProtectedRole,
	FindingPermissionCatalogDrift,
	FindingZeroSystemAdministrators,
}

type Finding struct {
	Kind  FindingKind
	Count int64
}
type ReconciliationReport struct{ Findings []Finding }
type ReconciliationStore interface {
	FindingCounts(context.Context) (map[FindingKind]int64, error)
}
type Reconciliation interface {
	Run(context.Context) (ReconciliationReport, error)
}
type reconciliationService struct{ store ReconciliationStore }

func NewReconciliation(s ReconciliationStore) (Reconciliation, error) {
	if s == nil {
		return nil, errors.New("reconciliation store required")
	}
	return &reconciliationService{s}, nil
}
func (s *reconciliationService) Run(ctx context.Context) (ReconciliationReport, error) {
	counts, err := s.store.FindingCounts(ctx)
	if err != nil {
		return ReconciliationReport{}, err
	}
	allowed := map[FindingKind]struct{}{}
	for _, k := range ControlledFindingKinds {
		allowed[k] = struct{}{}
	}
	out := ReconciliationReport{}
	for k, c := range counts {
		if _, ok := allowed[k]; !ok {
			return ReconciliationReport{}, errors.New("uncontrolled identity finding")
		}
		if c > 0 {
			out.Findings = append(out.Findings, Finding{k, c})
		}
	}
	sort.Slice(out.Findings, func(i, j int) bool { return out.Findings[i].Kind < out.Findings[j].Kind })
	return out, nil
}

var _ Reconciliation = (*reconciliationService)(nil)
