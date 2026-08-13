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
		{identityapp.FindingOrphanAdminAccountActor, `SELECT count(*) FROM identity.admin_accounts source WHERE
			(source.created_by_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.created_by_id)) OR
			(source.activated_by_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.activated_by_id)) OR
			(source.disabled_by_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.disabled_by_id)) OR
			(source.anonymized_by_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.anonymized_by_id)) OR
			(source.updated_by_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.updated_by_id))`},
		{identityapp.FindingOrphanRoleActor, `SELECT count(*) FROM identity.roles source WHERE
			(source.created_by_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.created_by_id)) OR
			(source.updated_by_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.updated_by_id)) OR
			(source.disabled_by_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.disabled_by_id))`},
		{identityapp.FindingOrphanRolePermission, `SELECT count(*) FROM identity.role_permissions source WHERE
			NOT EXISTS(SELECT 1 FROM identity.roles target WHERE target.id=source.role_id) OR
			NOT EXISTS(SELECT 1 FROM identity.permissions target WHERE target.code=source.permission_code) OR
			(source.granted_by_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.granted_by_id))`},
		{identityapp.FindingOrphanAdminRole, `SELECT count(*) FROM identity.admin_role_assignments source WHERE
			NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.admin_id) OR
			NOT EXISTS(SELECT 1 FROM identity.roles target WHERE target.id=source.role_id) OR
			NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.assigned_by_id)`},
		{identityapp.FindingOrphanSession, `SELECT count(*) FROM identity.admin_sessions source WHERE
			NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.admin_id) OR
			(source.revoked_by_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.revoked_by_id))`},
		{identityapp.FindingOrphanOneTimeToken, `SELECT count(*) FROM identity.admin_one_time_tokens source WHERE
			NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.admin_id) OR
			(source.issued_by_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.issued_by_id))`},
		{identityapp.FindingOrphanSecurityEventReference, `SELECT count(*) FROM identity.security_events source WHERE
			(source.target_admin_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.target_admin_id)) OR
			(source.actor_admin_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.actor_admin_id)) OR
			(source.session_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_sessions target WHERE target.id=source.session_id))`},
		{identityapp.FindingOrphanIdempotencyReference, `SELECT count(*) FROM identity.management_idempotency source WHERE
			NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.actor_admin_id) OR
			(source.response_kind='token' AND NOT EXISTS(
				SELECT 1 FROM identity.admin_one_time_tokens target
				WHERE target.token_id=source.token_id AND target.key_version=source.token_key_version AND target.purpose=source.token_purpose
				  AND target.issuance_context IS NOT DISTINCT FROM source.token_context AND target.expires_at=source.token_expires_at
			))`},
		{identityapp.FindingOrphanIdentityAuditReference, `SELECT count(*) FROM platform.audit_log source WHERE source.module='identity' AND (
			(source.actor_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.actor_id)) OR
			(source.session_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_sessions target WHERE target.id=source.session_id)) OR
			(source.object_kind='admin_account' AND source.object_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_accounts target WHERE target.id=source.object_id)) OR
			(source.object_kind='admin_session' AND source.object_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.admin_sessions target WHERE target.id=source.object_id)) OR
			(source.object_kind='role' AND source.object_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM identity.roles target WHERE target.id=source.object_id))
		)`},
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
	rows, err := s.pool.Query(ctx, `SELECT code,module,description,delegation_policy,status FROM identity.permissions WHERE status='active'`)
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
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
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
