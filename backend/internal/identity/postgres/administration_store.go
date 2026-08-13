package postgres

import (
	"context"
	"errors"
	"sort"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/postgres/dbgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Store) CreateAdmin(ctx context.Context, in identityapp.CreateAdminInput) (identityapp.CreateAdminResult, error) {
	var out identityapp.CreateAdminResult
	err := s.tx(ctx, func(tx pgx.Tx) error {
		if err := acquireIdempotencyLock(ctx, tx, in.IdempotencyDigest); err != nil {
			return err
		}
		existing, err := loadIdempotency(ctx, tx, in.Actor, "admin.create", in.IdempotencyDigest)
		if err != nil {
			return err
		}
		if err := requireSameRequest(existing, in.RequestDigest); err != nil {
			return err
		}
		if existing != nil {
			if err := validateReplayToken(ctx, tx, existing.Token, in.Now); err != nil {
				return err
			}
			admin, err := decodeAdminSnapshot(existing.Snapshot)
			if err != nil {
				return err
			}
			out = identityapp.CreateAdminResult{Admin: admin, Token: existing.Token}
			return nil
		}
		if err := validateActiveRoles(ctx, tx, in.RoleIDs); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO identity.admin_accounts(id,email,email_normalized,display_name,locale,note,status,created_at,created_by_id,updated_at,updated_by_id)VALUES($1,$2,$3,$4,$5,$6,'invited',$7,$8,$7,$8)`, in.AdminID, in.Email, in.EmailNormalized, in.DisplayName, in.Locale, in.Note, in.Now, in.Actor)
		if err != nil {
			if uniqueViolation(err) {
				return &domain.Error{Code: domain.CodeAdminEmailExists}
			}
			return err
		}
		for _, roleID := range in.RoleIDs {
			if _, err = tx.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id,assigned_at)VALUES($1,$2,$3,$4)`, in.AdminID, roleID, in.Actor, in.Now); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_by_id,issued_at,expires_at,issuance_context)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, uuid.New(), in.AdminID, string(in.Token.Purpose), int(in.Token.KeyVersion), in.Token.TokenID, in.TokenDigest[:], in.IdempotencyDigest[:], in.Actor, in.Now, in.Token.ExpiresAt, in.Token.Context)
		if err != nil {
			return err
		}
		if err = insertSecurityEvent(ctx, dbgen.New(tx), securityEvent{Kind: "identity.invitation.issued", Result: "succeeded", At: in.Now, Target: in.AdminID, Actor: in.Actor, Session: in.ActorSessionID, Metadata: in.Metadata}); err != nil {
			return err
		}
		actor := identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: in.Actor, DisplayName: in.ActorName, SessionID: in.ActorSessionID, RoleCodes: in.ActorRoleCodes}, Metadata: in.Metadata}
		out.Admin, err = loadAdminView(ctx, tx, in.AdminID)
		if err != nil {
			return err
		}
		out.Token = in.Token
		if err = insertManagementAudit(ctx, tx, actor, "identity.admin.created", "admin_account", in.AdminID, nil, out.Admin, in.Now); err != nil {
			return err
		}
		return insertIdempotency(ctx, tx, in.Actor, "admin.create", in.IdempotencyDigest, in.RequestDigest, "token", adminSnapshot(out.Admin), &out.Token, in.Now)
	})
	return out, err
}

func (s *Store) MutateAdmin(ctx context.Context, in identityapp.AdminMutationInput) (identityapp.AdminView, error) {
	var out identityapp.AdminView
	operation := "admin." + string(in.Operation)
	err := s.tx(ctx, func(tx pgx.Tx) error {
		if err := acquireIdempotencyLock(ctx, tx, in.IdempotencyDigest); err != nil {
			return err
		}
		existing, err := loadIdempotency(ctx, tx, in.Actor.Principal.AdminID, operation, in.IdempotencyDigest)
		if err != nil {
			return err
		}
		if err = requireSameRequest(existing, in.RequestDigest); err != nil {
			return err
		}
		if existing != nil {
			out, err = decodeAdminSnapshot(existing.Snapshot)
			return err
		}
		if in.Operation == identityapp.AdminDisable || in.Operation == identityapp.AdminReplaceRoles {
			if err = acquireSystemAdministratorLock(ctx, tx); err != nil {
				return err
			}
		}
		before, err := loadAdminView(ctx, tx, in.AdminID)
		if err != nil {
			return err
		}
		var currentVersion int64
		var status string
		if err = tx.QueryRow(ctx, `SELECT version,status FROM identity.admin_accounts WHERE id=$1 FOR UPDATE`, in.AdminID).Scan(&currentVersion, &status); err != nil {
			return err
		}
		if currentVersion != in.ExpectedVersion {
			return &domain.Error{Code: domain.CodeVersionConflict}
		}
		switch in.Operation {
		case identityapp.AdminUpdateProfile:
			_, err = tx.Exec(ctx, `UPDATE identity.admin_accounts SET display_name=$2,locale=$3,note=$4,version=version+1,updated_at=$5,updated_by_id=$6 WHERE id=$1`, in.AdminID, in.DisplayName, in.Locale, in.Note, in.Now, in.Actor.Principal.AdminID)
		case identityapp.AdminReplaceRoles:
			if err = validateActiveRoles(ctx, tx, in.RoleIDs); err != nil {
				return err
			}
			wasSystem, e := effectiveSystemHolder(ctx, tx, in.AdminID)
			if e != nil {
				return e
			}
			nextSystem := false
			for _, id := range in.RoleIDs {
				var kind string
				if e = tx.QueryRow(ctx, `SELECT kind FROM identity.roles WHERE id=$1`, id).Scan(&kind); e != nil {
					return e
				}
				if kind == "system_administrator" {
					nextSystem = true
				}
			}
			if wasSystem && !nextSystem {
				count, e := effectiveSystemHolderCount(ctx, tx)
				if e != nil {
					return e
				}
				if count <= 1 {
					return &domain.Error{Code: domain.CodeLastSystemAdminRequired}
				}
			}
			if _, err = tx.Exec(ctx, `DELETE FROM identity.admin_role_assignments WHERE admin_id=$1`, in.AdminID); err != nil {
				return err
			}
			for _, id := range in.RoleIDs {
				if _, err = tx.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id,assigned_at)VALUES($1,$2,$3,$4)`, in.AdminID, id, in.Actor.Principal.AdminID, in.Now); err != nil {
					return err
				}
			}
			err = updateAdminAuthAndRevoke(ctx, tx, in.AdminID, in.Actor.Principal.AdminID, in.Now, "roles_changed")
		case identityapp.AdminDisable:
			if status != "active" && status != "invited" {
				return &domain.Error{Code: domain.CodeIdentityInvalid}
			}
			wasSystem, e := effectiveSystemHolder(ctx, tx, in.AdminID)
			if e != nil {
				return e
			}
			if wasSystem {
				count, e := effectiveSystemHolderCount(ctx, tx)
				if e != nil {
					return e
				}
				if count <= 1 {
					return &domain.Error{Code: domain.CodeLastSystemAdminRequired}
				}
			}
			_, err = tx.Exec(ctx, `UPDATE identity.admin_accounts SET status='disabled',disabled_at=$2,disabled_by_id=$3,failed_login_count=0,failed_window_started_at=NULL,locked_until=NULL,version=version+1,auth_version=auth_version+1,updated_at=$2,updated_by_id=$3 WHERE id=$1`, in.AdminID, in.Now, in.Actor.Principal.AdminID)
			if err == nil {
				err = revokeAdminSecurity(ctx, tx, in.AdminID, in.Actor.Principal.AdminID, in.Now, "admin_disabled")
			}
		case identityapp.AdminEnable:
			if status != "disabled" {
				return &domain.Error{Code: domain.CodeIdentityInvalid}
			}
			_, err = tx.Exec(ctx, `UPDATE identity.admin_accounts SET status='active',disabled_at=NULL,disabled_by_id=NULL,failed_login_count=0,failed_window_started_at=NULL,locked_until=NULL,version=version+1,auth_version=auth_version+1,updated_at=$2,updated_by_id=$3 WHERE id=$1`, in.AdminID, in.Now, in.Actor.Principal.AdminID)
		default:
			return &domain.Error{Code: domain.CodeIdentityInvalid}
		}
		if err != nil {
			return err
		}
		if err = insertSecurityEvent(ctx, dbgen.New(tx), securityEvent{Kind: "identity.admin." + string(in.Operation), Result: "succeeded", At: in.Now, Target: in.AdminID, Actor: in.Actor.Principal.AdminID, Session: in.Actor.Principal.SessionID, Metadata: in.Actor.Metadata}); err != nil {
			return err
		}
		out, err = loadAdminView(ctx, tx, in.AdminID)
		if err != nil {
			return err
		}
		if err = insertManagementAudit(ctx, tx, in.Actor, "identity.admin."+string(in.Operation), "admin_account", in.AdminID, before, out, in.Now); err != nil {
			return err
		}
		return insertIdempotency(ctx, tx, in.Actor.Principal.AdminID, operation, in.IdempotencyDigest, in.RequestDigest, "admin", adminSnapshot(out), nil, in.Now)
	})
	return out, err
}

func (s *Store) IssueAdminToken(ctx context.Context, in identityapp.IssueAdminTokenInput) (identityapp.IssuedToken, error) {
	var out identityapp.IssuedToken
	op := "admin.invitation"
	if in.Purpose == domain.TokenPasswordReset {
		op = "admin.password_reset"
	}
	err := s.tx(ctx, func(tx pgx.Tx) error {
		if err := acquireIdempotencyLock(ctx, tx, in.IdempotencyDigest); err != nil {
			return err
		}
		existing, err := loadIdempotency(ctx, tx, in.Actor.Principal.AdminID, op, in.IdempotencyDigest)
		if err != nil {
			return err
		}
		if err = requireSameRequest(existing, in.RequestDigest); err != nil {
			return err
		}
		if existing != nil {
			if err := validateReplayToken(ctx, tx, existing.Token, in.Now); err != nil {
				return err
			}
			out = existing.Token
			return nil
		}
		var status string
		var version int64
		if err = tx.QueryRow(ctx, `SELECT status,version FROM identity.admin_accounts WHERE id=$1 FOR UPDATE`, in.AdminID).Scan(&status, &version); errors.Is(err, pgx.ErrNoRows) {
			return &domain.Error{Code: domain.CodeNotFound}
		} else if err != nil {
			return err
		}
		if version != in.ExpectedVersion {
			return &domain.Error{Code: domain.CodeVersionConflict}
		}
		if in.Purpose == domain.TokenActivation && status != "invited" || in.Purpose == domain.TokenPasswordReset && status != "active" {
			return &domain.Error{Code: domain.CodeIdentityInvalid}
		}
		if _, err = tx.Exec(ctx, `UPDATE identity.admin_one_time_tokens SET revoked_at=$3 WHERE admin_id=$1 AND purpose=$2 AND used_at IS NULL AND revoked_at IS NULL`, in.AdminID, string(in.Purpose), in.Now); err != nil {
			return err
		}
		out = in.Candidate
		if _, err = tx.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_by_id,issued_at,expires_at,issuance_context)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, uuid.New(), in.AdminID, string(in.Purpose), int(out.KeyVersion), out.TokenID, in.TokenDigest[:], in.IdempotencyDigest[:], in.Actor.Principal.AdminID, in.Now, out.ExpiresAt, out.Context); err != nil {
			return err
		}
		if err = insertSecurityEvent(ctx, dbgen.New(tx), securityEvent{Kind: "identity." + string(in.Purpose) + ".issued", Result: "succeeded", At: in.Now, Target: in.AdminID, Actor: in.Actor.Principal.AdminID, Session: in.Actor.Principal.SessionID, Metadata: in.Actor.Metadata}); err != nil {
			return err
		}
		if err = insertManagementAudit(ctx, tx, in.Actor, "identity."+string(in.Purpose)+".issued", "admin_account", in.AdminID, nil, map[string]any{"expiresAt": out.ExpiresAt}, in.Now); err != nil {
			return err
		}
		return insertIdempotency(ctx, tx, in.Actor.Principal.AdminID, op, in.IdempotencyDigest, in.RequestDigest, "token", []byte(`{}`), &out, in.Now)
	})
	return out, err
}

func (s *Store) CreateRole(ctx context.Context, in identityapp.CreateRoleInput) (identityapp.RoleView, error) {
	var out identityapp.RoleView
	err := s.tx(ctx, func(tx pgx.Tx) error {
		if err := acquireIdempotencyLock(ctx, tx, in.IdempotencyDigest); err != nil {
			return err
		}
		existing, err := loadIdempotency(ctx, tx, in.Actor.Principal.AdminID, "role.create", in.IdempotencyDigest)
		if err != nil {
			return err
		}
		if err = requireSameRequest(existing, in.RequestDigest); err != nil {
			return err
		}
		if existing != nil {
			out, err = decodeRoleSnapshot(existing.Snapshot)
			return err
		}
		if err = validateAssignablePermissions(ctx, tx, in.PermissionCodes); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO identity.roles(id,code,display_name,description,kind,status,protected,created_at,created_by_id,updated_at,updated_by_id)VALUES($1,$2,$3,$4,'custom','active',false,$5,$6,$5,$6)`, in.RoleID, in.Code, in.DisplayName, in.Description, in.Now, in.Actor.Principal.AdminID)
		if err != nil {
			return err
		}
		if err = replaceRolePermissions(ctx, tx, in.RoleID, in.PermissionCodes, in.Actor.Principal.AdminID, in.Now); err != nil {
			return err
		}
		out, err = loadRoleView(ctx, tx, in.RoleID)
		if err != nil {
			return err
		}
		if err = insertManagementAudit(ctx, tx, in.Actor, "identity.role.created", "role", in.RoleID, nil, out, in.Now); err != nil {
			return err
		}
		if err = insertSecurityEvent(ctx, dbgen.New(tx), securityEvent{Kind: "identity.role.created", Result: "succeeded", At: in.Now, Actor: in.Actor.Principal.AdminID, Session: in.Actor.Principal.SessionID, Metadata: in.Actor.Metadata}); err != nil {
			return err
		}
		return insertIdempotency(ctx, tx, in.Actor.Principal.AdminID, "role.create", in.IdempotencyDigest, in.RequestDigest, "role", roleSnapshot(out), nil, in.Now)
	})
	return out, err
}

func (s *Store) MutateRole(ctx context.Context, in identityapp.RoleMutationInput) (identityapp.RoleView, error) {
	var out identityapp.RoleView
	operation := "role." + string(in.Operation)
	err := s.tx(ctx, func(tx pgx.Tx) error {
		if err := acquireIdempotencyLock(ctx, tx, in.IdempotencyDigest); err != nil {
			return err
		}
		existing, err := loadIdempotency(ctx, tx, in.Actor.Principal.AdminID, operation, in.IdempotencyDigest)
		if err != nil {
			return err
		}
		if err = requireSameRequest(existing, in.RequestDigest); err != nil {
			return err
		}
		if existing != nil {
			out, err = decodeRoleSnapshot(existing.Snapshot)
			return err
		}
		var lockedVersion int64
		if err = tx.QueryRow(ctx, `SELECT version FROM identity.roles WHERE id=$1 FOR UPDATE`, in.RoleID).Scan(&lockedVersion); errors.Is(err, pgx.ErrNoRows) {
			return &domain.Error{Code: domain.CodeNotFound}
		} else if err != nil {
			return err
		}
		if lockedVersion != in.ExpectedVersion {
			return &domain.Error{Code: domain.CodeVersionConflict}
		}
		before, err := loadRoleView(ctx, tx, in.RoleID)
		if err != nil {
			return err
		}
		if before.Kind == domain.RoleSystemAdministrator || in.Operation != identityapp.RoleReplacePermissions && before.Protected {
			return &domain.Error{Code: domain.CodeRoleProtected}
		}
		switch in.Operation {
		case identityapp.RoleUpdateProfile:
			_, err = tx.Exec(ctx, `UPDATE identity.roles SET display_name=$2,description=$3,version=version+1,updated_at=$4,updated_by_id=$5 WHERE id=$1`, in.RoleID, in.DisplayName, in.Description, in.Now, in.Actor.Principal.AdminID)
		case identityapp.RoleReplacePermissions:
			if err = validateAssignablePermissions(ctx, tx, in.PermissionCodes); err == nil {
				err = replaceRolePermissions(ctx, tx, in.RoleID, in.PermissionCodes, in.Actor.Principal.AdminID, in.Now)
			}
			if err == nil {
				_, err = tx.Exec(ctx, `UPDATE identity.roles SET version=version+1,updated_at=$2,updated_by_id=$3 WHERE id=$1`, in.RoleID, in.Now, in.Actor.Principal.AdminID)
			}
		case identityapp.RoleDisable:
			if before.Kind != domain.RoleCustom || before.Status != domain.RoleActive {
				return &domain.Error{Code: domain.CodeRoleProtected}
			}
			_, err = tx.Exec(ctx, `UPDATE identity.roles SET status='disabled',disabled_at=$2,disabled_by_id=$3,version=version+1,updated_at=$2,updated_by_id=$3 WHERE id=$1`, in.RoleID, in.Now, in.Actor.Principal.AdminID)
		case identityapp.RoleEnable:
			if before.Kind != domain.RoleCustom || before.Status != domain.RoleDisabled {
				return &domain.Error{Code: domain.CodeRoleProtected}
			}
			_, err = tx.Exec(ctx, `UPDATE identity.roles SET status='active',disabled_at=NULL,disabled_by_id=NULL,version=version+1,updated_at=$2,updated_by_id=$3 WHERE id=$1`, in.RoleID, in.Now, in.Actor.Principal.AdminID)
		default:
			return &domain.Error{Code: domain.CodeIdentityInvalid}
		}
		if err != nil {
			return err
		}
		if in.Operation != identityapp.RoleUpdateProfile {
			if err = revokeAssignedRoleSessions(ctx, tx, in.RoleID, in.Actor.Principal.AdminID, in.Now); err != nil {
				return err
			}
		}
		if err = insertSecurityEvent(ctx, dbgen.New(tx), securityEvent{Kind: "identity.role." + string(in.Operation), Result: "succeeded", At: in.Now, Actor: in.Actor.Principal.AdminID, Session: in.Actor.Principal.SessionID, Metadata: in.Actor.Metadata}); err != nil {
			return err
		}
		out, err = loadRoleView(ctx, tx, in.RoleID)
		if err != nil {
			return err
		}
		if err = insertManagementAudit(ctx, tx, in.Actor, "identity.role."+string(in.Operation), "role", in.RoleID, before, out, in.Now); err != nil {
			return err
		}
		return insertIdempotency(ctx, tx, in.Actor.Principal.AdminID, operation, in.IdempotencyDigest, in.RequestDigest, "role", roleSnapshot(out), nil, in.Now)
	})
	return out, err
}

func updateAdminAuthAndRevoke(ctx context.Context, tx pgx.Tx, id, actor uuid.UUID, now time.Time, reason string) error {
	if _, err := tx.Exec(ctx, `UPDATE identity.admin_accounts SET version=version+1,auth_version=auth_version+1,updated_at=$2,updated_by_id=$3 WHERE id=$1`, id, now, actor); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE identity.admin_sessions SET revoked_at=$2,revoked_reason=$3,revoked_by_id=$4 WHERE admin_id=$1 AND revoked_at IS NULL`, id, now, reason, actor)
	return err
}
func revokeAdminSecurity(ctx context.Context, tx pgx.Tx, id, actor uuid.UUID, now time.Time, reason string) error {
	if _, err := tx.Exec(ctx, `UPDATE identity.admin_sessions SET revoked_at=$2,revoked_reason=$3,revoked_by_id=$4 WHERE admin_id=$1 AND revoked_at IS NULL`, id, now, reason, actor); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE identity.admin_one_time_tokens SET revoked_at=$2 WHERE admin_id=$1 AND used_at IS NULL AND revoked_at IS NULL`, id, now)
	return err
}
func validateAssignablePermissions(ctx context.Context, tx pgx.Tx, codes []domain.PermissionCode) error {
	for _, code := range codes {
		var policy, status string
		err := tx.QueryRow(ctx, `SELECT delegation_policy,status FROM identity.permissions WHERE code=$1 FOR UPDATE`, string(code)).Scan(&policy, &status)
		if errors.Is(err, pgx.ErrNoRows) || policy != "assignable" || status != "active" {
			return &domain.Error{Code: domain.CodeRolePermissionInvalid}
		}
		if err != nil {
			return err
		}
	}
	return nil
}
func replaceRolePermissions(ctx context.Context, tx pgx.Tx, roleID uuid.UUID, codes []domain.PermissionCode, actor uuid.UUID, now time.Time) error {
	if _, err := tx.Exec(ctx, `DELETE FROM identity.role_permissions WHERE role_id=$1`, roleID); err != nil {
		return err
	}
	for _, code := range codes {
		if _, err := tx.Exec(ctx, `INSERT INTO identity.role_permissions(role_id,permission_code,granted_by_id,granted_at)VALUES($1,$2,$3,$4)`, roleID, string(code), actor, now); err != nil {
			return err
		}
	}
	return nil
}
func revokeAssignedRoleSessions(ctx context.Context, tx pgx.Tx, roleID, actor uuid.UUID, now time.Time) error {
	_, err := tx.Exec(ctx, `WITH affected AS (SELECT admin_id FROM identity.admin_role_assignments WHERE role_id=$1), bumped AS (UPDATE identity.admin_accounts a SET auth_version=auth_version+1,updated_at=$3,updated_by_id=$2 FROM affected WHERE a.id=affected.admin_id RETURNING a.id) UPDATE identity.admin_sessions s SET revoked_at=$3,revoked_reason='role_changed',revoked_by_id=$2 FROM bumped WHERE s.admin_id=bumped.id AND s.revoked_at IS NULL`, roleID, actor, now)
	return err
}

func validateReplayToken(ctx context.Context, tx pgx.Tx, token identityapp.IssuedToken, now time.Time) error {
	var used, revoked *time.Time
	var expires time.Time
	var purpose, issuanceContext string
	var keyVersion int
	err := tx.QueryRow(ctx, `SELECT purpose,key_version,COALESCE(issuance_context,''),used_at,revoked_at,expires_at FROM identity.admin_one_time_tokens WHERE token_id=$1 FOR UPDATE`, token.TokenID).Scan(&purpose, &keyVersion, &issuanceContext, &used, &revoked, &expires)
	if err != nil || purpose != string(token.Purpose) || keyVersion != int(token.KeyVersion) || issuanceContext != token.Context || !expires.Equal(token.ExpiresAt) || used != nil || revoked != nil || !now.Before(expires) {
		return &domain.Error{Code: domain.CodeOneTimeTokenInvalid}
	}
	return nil
}
func uniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (s *Store) ListAdmins(ctx context.Context, in identityapp.ListInput, actor identityapp.ManagementActor) (identityapp.AdminPage, error) {
	rows, err := s.pool.Query(ctx, `SELECT id FROM identity.admin_accounts WHERE status<>'anonymized' AND ($1::uuid IS NULL OR id>$1) ORDER BY id LIMIT $2`, nullableUUID(in.AfterID), in.Limit+1)
	if err != nil {
		return identityapp.AdminPage{}, err
	}
	defer rows.Close()
	ids := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return identityapp.AdminPage{}, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return identityapp.AdminPage{}, err
	}
	page := identityapp.AdminPage{}
	for _, id := range ids {
		view, err := loadAdminView(ctx, s.pool, id)
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, view)
	}
	if len(page.Items) > in.Limit {
		next := page.Items[in.Limit-1].ID
		page.Items = page.Items[:in.Limit]
		page.Next = &next
	}
	if err := s.insertReadAudit(ctx, actor, "identity.admin.listed", "admin_collection", uuid.Nil, in.Limit, len(page.Items)); err != nil {
		return identityapp.AdminPage{}, err
	}
	return page, nil
}
func (s *Store) GetAdmin(ctx context.Context, id uuid.UUID, actor identityapp.ManagementActor) (identityapp.AdminView, error) {
	out, err := loadAdminView(ctx, s.pool, id)
	if err != nil {
		return out, err
	}
	if err = s.insertReadAudit(ctx, actor, "identity.admin.viewed", "admin_account", id, 0, 1); err != nil {
		return identityapp.AdminView{}, err
	}
	return out, nil
}
func (s *Store) ListPermissions(ctx context.Context, in identityapp.ListInput, actor identityapp.ManagementActor) (identityapp.PermissionPage, error) {
	after := string(in.AfterCode)
	rows, err := s.pool.Query(ctx, `SELECT code,module,description,delegation_policy,status FROM identity.permissions WHERE code>$1 ORDER BY code LIMIT $2`, after, in.Limit+1)
	if err != nil {
		return identityapp.PermissionPage{}, err
	}
	defer rows.Close()
	out := identityapp.PermissionPage{}
	for rows.Next() {
		var p domain.Permission
		if err := rows.Scan(&p.Code, &p.Module, &p.Description, &p.DelegationPolicy, &p.Status); err != nil {
			return out, err
		}
		out.Items = append(out.Items, p)
	}
	if len(out.Items) > in.Limit {
		next := out.Items[in.Limit-1].Code
		out.Items = out.Items[:in.Limit]
		out.Next = &next
	}
	if err := s.insertReadAudit(ctx, actor, "identity.permission.listed", "permission_collection", uuid.Nil, in.Limit, len(out.Items)); err != nil {
		return identityapp.PermissionPage{}, err
	}
	return out, rows.Err()
}
func (s *Store) ListRoles(ctx context.Context, in identityapp.ListInput, actor identityapp.ManagementActor) (identityapp.RolePage, error) {
	rows, err := s.pool.Query(ctx, `SELECT id FROM identity.roles WHERE ($1::uuid IS NULL OR id>$1) ORDER BY id LIMIT $2`, nullableUUID(in.AfterID), in.Limit+1)
	if err != nil {
		return identityapp.RolePage{}, err
	}
	defer rows.Close()
	ids := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return identityapp.RolePage{}, err
		}
		ids = append(ids, id)
	}
	out := identityapp.RolePage{}
	for _, id := range ids {
		v, err := loadRoleView(ctx, s.pool, id)
		if err != nil {
			return out, err
		}
		out.Items = append(out.Items, v)
	}
	if len(out.Items) > in.Limit {
		next := out.Items[in.Limit-1].ID
		out.Items = out.Items[:in.Limit]
		out.Next = &next
	}
	if err := s.insertReadAudit(ctx, actor, "identity.role.listed", "role_collection", uuid.Nil, in.Limit, len(out.Items)); err != nil {
		return identityapp.RolePage{}, err
	}
	return out, nil
}
func (s *Store) GetRole(ctx context.Context, id uuid.UUID, actor identityapp.ManagementActor) (identityapp.RoleView, error) {
	out, err := loadRoleView(ctx, s.pool, id)
	if err != nil {
		return out, err
	}
	if err = s.insertReadAudit(ctx, actor, "identity.role.viewed", "role", id, 0, 1); err != nil {
		return identityapp.RoleView{}, err
	}
	return out, nil
}
func (s *Store) insertReadAudit(ctx context.Context, actor identityapp.ManagementActor, action, kind string, id uuid.UUID, limit, count int) error {
	roles := append([]string(nil), actor.Principal.RoleCodes...)
	sort.Strings(roles)
	_, err := s.pool.Exec(ctx, `INSERT INTO platform.audit_log(id,actor_id,actor_name,session_id,role_codes,module,action,result,object_kind,object_id,query_summary,request_id,client_ip,user_agent,occurred_at)VALUES($1,$2,$3,$4,$5,'identity',$6,'succeeded',$7,$8,$9,$10,$11,$12,now())`, uuid.New(), actor.Principal.AdminID, actor.Principal.DisplayName, actor.Principal.SessionID, roles, action, kind, nullableUUID(id), map[string]any{"limit": limit, "count": count}, actor.Metadata.RequestID, nullableAddr(actor.Metadata.ClientIP), actor.Metadata.UserAgent)
	return err
}

var _ identityapp.AdministrationStore = (*Store)(nil)
var _ = sort.Strings
