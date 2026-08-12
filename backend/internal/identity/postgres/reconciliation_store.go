package postgres

import (
	"context"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
)

func (s *Store) FindingCounts(ctx context.Context) (map[identityapp.FindingKind]int64, error) {
	queries := []struct {
		kind identityapp.FindingKind
		sql  string
	}{
		{identityapp.FindingActiveWithoutCredential, `SELECT count(*) FROM identity.admin_accounts a LEFT JOIN identity.admin_password_credentials c ON c.admin_id=a.id WHERE a.status='active' AND c.admin_id IS NULL`},
		{identityapp.FindingOrphanCredential, `SELECT count(*) FROM identity.admin_password_credentials c LEFT JOIN identity.admin_accounts a ON a.id=c.admin_id WHERE a.id IS NULL`},
		{identityapp.FindingOrphanRolePermission, `SELECT count(*) FROM identity.role_permissions rp LEFT JOIN identity.roles r ON r.id=rp.role_id LEFT JOIN identity.permissions p ON p.code=rp.permission_code WHERE r.id IS NULL OR p.code IS NULL`},
		{identityapp.FindingOrphanAdminRole, `SELECT count(*) FROM identity.admin_role_assignments ar LEFT JOIN identity.admin_accounts a ON a.id=ar.admin_id LEFT JOIN identity.roles r ON r.id=ar.role_id WHERE a.id IS NULL OR r.id IS NULL`},
		{identityapp.FindingOrphanSession, `SELECT count(*) FROM identity.admin_sessions s LEFT JOIN identity.admin_accounts a ON a.id=s.admin_id WHERE a.id IS NULL`},
		{identityapp.FindingOrphanOneTimeToken, `SELECT count(*) FROM identity.admin_one_time_tokens t LEFT JOIN identity.admin_accounts a ON a.id=t.admin_id WHERE a.id IS NULL`},
		{identityapp.FindingIllegalSystemOnlyRelation, `SELECT count(*) FROM identity.role_permissions rp JOIN identity.permissions p ON p.code=rp.permission_code LEFT JOIN identity.roles r ON r.id=rp.role_id WHERE p.delegation_policy='system_only' OR r.kind='system_administrator'`},
		{identityapp.FindingMalformedProtectedRole, `SELECT 2-count(*) FROM identity.roles WHERE (kind='system_administrator' AND code='system_administrator' AND protected AND status='active') OR (kind='default_administrator' AND code='default_administrator' AND protected AND status='active')`},
		{identityapp.FindingZeroSystemAdministrators, `SELECT CASE WHEN EXISTS(SELECT 1 FROM identity.admin_accounts a JOIN identity.admin_role_assignments ar ON ar.admin_id=a.id JOIN identity.roles r ON r.id=ar.role_id WHERE a.status='active' AND r.kind='system_administrator' AND r.status='active' AND r.protected) THEN 0 ELSE 1 END`},
	}
	out := map[identityapp.FindingKind]int64{}
	for _, item := range queries {
		var count int64
		if err := s.pool.QueryRow(ctx, item.sql).Scan(&count); err != nil {
			return nil, err
		}
		out[item.kind] = count
	}
	catalog, err := domain.DefaultPermissionCatalog()
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT code,module,description,delegation_policy,status FROM identity.permissions`)
	if err != nil {
		return nil, err
	}
	seen := map[domain.PermissionCode]domain.Permission{}
	for rows.Next() {
		var p domain.Permission
		if err := rows.Scan(&p.Code, &p.Module, &p.Description, &p.DelegationPolicy, &p.Status); err != nil {
			rows.Close()
			return nil, err
		}
		seen[p.Code] = p
	}
	rows.Close()
	drift := int64(0)
	if len(seen) != len(catalog.ActiveCodes()) {
		drift = 1
	}
	for _, code := range catalog.ActiveCodes() {
		want, _ := catalog.Lookup(code)
		got, ok := seen[code]
		if !ok || got.Module != want.Module || got.Description != want.Description || got.DelegationPolicy != want.DelegationPolicy || got.Status != want.Status {
			drift = 1
		}
	}
	out[identityapp.FindingPermissionCatalogDrift] = drift
	return out, nil
}

var _ identityapp.ReconciliationStore = (*Store)(nil)
