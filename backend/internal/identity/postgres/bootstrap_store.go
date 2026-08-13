package postgres

import (
	"context"
	"errors"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/postgres/dbgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Store) Bootstrap(ctx context.Context, in identityapp.BootstrapInput) (identityapp.AdminView, error) {
	var out identityapp.AdminView
	err := s.tx(ctx, func(tx pgx.Tx) error {
		if err := acquireSystemAdministratorLock(ctx, tx); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM identity.admin_accounts`).Scan(&count); err != nil {
			return err
		}
		if count != 0 {
			return errors.New("administrator bootstrap already completed")
		}
		if err := validateBootstrapCatalog(ctx, tx); err != nil {
			return err
		}
		var roleID uuid.UUID
		var roleStatus string
		var protected bool
		if err := tx.QueryRow(ctx, `SELECT id,status,protected FROM identity.roles WHERE kind='system_administrator' FOR UPDATE`).Scan(&roleID, &roleStatus, &protected); err != nil {
			return err
		}
		if roleStatus != "active" || !protected {
			return errors.New("system administrator role drift")
		}
		var defaultCount int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM identity.roles WHERE kind='default_administrator' AND code='default_administrator' AND status='active' AND protected`).Scan(&defaultCount); err != nil {
			return err
		}
		if defaultCount != 1 {
			return errors.New("default administrator role drift")
		}
		_, err := tx.Exec(ctx, `INSERT INTO identity.admin_accounts(id,email,email_normalized,display_name,status,created_at,activated_at,updated_at)VALUES($1,$2,$3,$4,'active',$5,$5,$5)`, in.AdminID, in.Email, in.EmailNormalized, in.DisplayName, in.Now)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO identity.admin_password_credentials(id,admin_id,password_hash,password_changed_at,created_at,updated_at)VALUES($1,$2,$3,$4,$4,$4)`, in.CredentialID, in.AdminID, in.PasswordHash, in.Now); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id,assigned_at)VALUES($1,$2,$1,$3)`, in.AdminID, roleID, in.Now); err != nil {
			return err
		}
		if err = insertSecurityEvent(ctx, dbgen.New(tx), securityEvent{Kind: "identity.bootstrap", Result: "succeeded", At: in.Now, Target: in.AdminID, Actor: in.AdminID, Metadata: in.Metadata}); err != nil {
			return err
		}
		actor := identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: in.AdminID, DisplayName: in.DisplayName, SessionID: uuid.Nil, RoleCodes: []string{domain.SystemAdministratorRoleCode}}, Metadata: in.Metadata}
		out, err = loadAdminView(ctx, tx, in.AdminID)
		if err != nil {
			return err
		}
		return insertManagementAudit(ctx, tx, actor, "identity.bootstrap", "admin_account", in.AdminID, nil, out, in.Now)
	})
	return out, err
}

func validateBootstrapCatalog(ctx context.Context, tx pgx.Tx) error {
	catalog, err := domain.DefaultPermissionCatalog()
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT code,module,description,delegation_policy,status FROM identity.permissions WHERE status='active' ORDER BY code`)
	if err != nil {
		return err
	}
	defer rows.Close()
	seen := map[domain.PermissionCode]domain.Permission{}
	for rows.Next() {
		var p domain.Permission
		if err := rows.Scan(&p.Code, &p.Module, &p.Description, &p.DelegationPolicy, &p.Status); err != nil {
			return err
		}
		seen[p.Code] = p
	}
	if err := rows.Err(); err != nil {
		return err
	}
	codes := catalog.ActiveCodes()
	if len(seen) != len(codes) {
		return errors.New("permission catalog drift")
	}
	for _, code := range codes {
		want, _ := catalog.Lookup(code)
		got, ok := seen[code]
		if !ok || got.Module != want.Module || got.Description != want.Description || got.DelegationPolicy != want.DelegationPolicy || got.Status != want.Status {
			return errors.New("permission catalog drift")
		}
	}
	return nil
}

var _ identityapp.BootstrapStore = (*Store)(nil)
