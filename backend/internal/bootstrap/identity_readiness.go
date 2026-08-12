package bootstrap

import (
	"context"
	"errors"

	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errIdentityReadiness = errors.New("administrator identity catalog is not ready")

func validateIdentityReadiness(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return errIdentityReadiness
	}
	catalog, err := domain.DefaultPermissionCatalog()
	if err != nil {
		return errIdentityReadiness
	}
	rows, err := pool.Query(ctx, `SELECT code,module,description,delegation_policy,status FROM identity.permissions ORDER BY code`)
	if err != nil {
		return errIdentityReadiness
	}
	defer rows.Close()
	active := make(map[domain.PermissionCode]domain.Permission)
	for rows.Next() {
		var permission domain.Permission
		if err := rows.Scan(&permission.Code, &permission.Module, &permission.Description, &permission.DelegationPolicy, &permission.Status); err != nil {
			return errIdentityReadiness
		}
		if permission.Status == domain.PermissionActive {
			active[permission.Code] = permission
		}
	}
	if rows.Err() != nil || len(active) != len(catalog.ActiveCodes()) {
		return errIdentityReadiness
	}
	for _, code := range catalog.ActiveCodes() {
		want, _ := catalog.Lookup(code)
		if got, ok := active[code]; !ok || got != want {
			return errIdentityReadiness
		}
	}
	type builtInRole struct {
		id, code, kind, status string
		protected              bool
	}
	roleRows, err := pool.Query(ctx, `SELECT id::text,code,kind,status,protected FROM identity.roles WHERE kind IN ('system_administrator','default_administrator') ORDER BY kind`)
	if err != nil {
		return errIdentityReadiness
	}
	defer roleRows.Close()
	roles := map[string]builtInRole{}
	for roleRows.Next() {
		var role builtInRole
		if err := roleRows.Scan(&role.id, &role.code, &role.kind, &role.status, &role.protected); err != nil {
			return errIdentityReadiness
		}
		roles[role.kind] = role
	}
	if roleRows.Err() != nil || len(roles) != 2 || !validBuiltInRole(roles[string(domain.RoleSystemAdministrator)], "10000000-0000-4000-8000-000000000001", domain.SystemAdministratorRoleCode, string(domain.RoleSystemAdministrator)) || !validBuiltInRole(roles[string(domain.RoleDefaultAdministrator)], "10000000-0000-4000-8000-000000000002", domain.DefaultAdministratorRoleCode, string(domain.RoleDefaultAdministrator)) {
		return errIdentityReadiness
	}
	var invalid int64
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM identity.role_permissions rp JOIN identity.roles r ON r.id=rp.role_id LEFT JOIN identity.permissions p ON p.code=rp.permission_code WHERE (r.kind='system_administrator') OR (r.kind='default_administrator' AND (p.code IS NULL OR p.status<>'active' OR p.delegation_policy<>'assignable'))`).Scan(&invalid); err != nil || invalid != 0 {
		return errIdentityReadiness
	}
	return nil
}

func validBuiltInRole(role struct {
	id, code, kind, status string
	protected              bool
}, id, code, kind string) bool {
	return role.id == id && role.code == code && role.kind == kind && role.status == string(domain.RoleActive) && role.protected
}
