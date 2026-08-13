package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"sort"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const SystemAdministratorAdvisoryLock int64 = 0x54524341444d494e

func acquireSystemAdministratorLock(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, SystemAdministratorAdvisoryLock)
	return err
}

func acquireIdempotencyLock(ctx context.Context, tx pgx.Tx, digest [sha256.Size]byte) error {
	key := int64(binary.BigEndian.Uint64(digest[:8]))
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, key)
	return err
}

type idempotencyRecord struct {
	RequestDigest [sha256.Size]byte
	Kind          string
	Snapshot      []byte
	Token         identityapp.IssuedToken
}

func loadIdempotency(ctx context.Context, tx pgx.Tx, actor uuid.UUID, operation string, key [sha256.Size]byte) (*idempotencyRecord, error) {
	var request []byte
	var record idempotencyRecord
	var tokenID []byte
	var keyVersion *int
	var purpose, tokenContext *string
	var expires *time.Time
	err := tx.QueryRow(ctx, `SELECT request_digest,response_kind,response_snapshot,token_id,token_key_version,token_purpose,token_context,token_expires_at FROM identity.management_idempotency WHERE actor_admin_id=$1 AND operation=$2 AND key_digest=$3 FOR UPDATE`, actor, operation, key[:]).Scan(&request, &record.Kind, &record.Snapshot, &tokenID, &keyVersion, &purpose, &tokenContext, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(request) != sha256.Size {
		return nil, errors.New("invalid idempotency request digest")
	}
	copy(record.RequestDigest[:], request)
	if keyVersion != nil && purpose != nil && tokenContext != nil && expires != nil {
		record.Token = identityapp.IssuedToken{TokenID: append([]byte(nil), tokenID...), KeyVersion: uint32(*keyVersion), Purpose: domain.TokenPurpose(*purpose), Context: *tokenContext, ExpiresAt: expires.UTC()}
	}
	return &record, nil
}

func insertIdempotency(ctx context.Context, tx pgx.Tx, actor uuid.UUID, operation string, key, request [sha256.Size]byte, kind string, snapshot []byte, token *identityapp.IssuedToken, now time.Time) error {
	var tokenID any
	var keyVersion any
	var purpose any
	var tokenContext any
	var expires any
	if token != nil {
		tokenID = token.TokenID
		keyVersion = int(token.KeyVersion)
		purpose = string(token.Purpose)
		tokenContext = token.Context
		expires = token.ExpiresAt
	}
	_, err := tx.Exec(ctx, `INSERT INTO identity.management_idempotency(actor_admin_id,operation,key_digest,request_digest,response_kind,response_snapshot,token_id,token_key_version,token_purpose,token_context,token_expires_at,created_at)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, actor, operation, key[:], request[:], kind, snapshot, tokenID, keyVersion, purpose, tokenContext, expires, now)
	return err
}

func requireSameRequest(record *idempotencyRecord, request [sha256.Size]byte) error {
	if record != nil && record.RequestDigest != request {
		return &domain.Error{Code: domain.CodeVersionConflict}
	}
	return nil
}

func adminSnapshot(value identityapp.AdminView) []byte { raw, _ := json.Marshal(value); return raw }
func roleSnapshot(value identityapp.RoleView) []byte   { raw, _ := json.Marshal(value); return raw }

func decodeAdminSnapshot(raw []byte) (identityapp.AdminView, error) {
	var v identityapp.AdminView
	err := json.Unmarshal(raw, &v)
	return v, err
}
func decodeRoleSnapshot(raw []byte) (identityapp.RoleView, error) {
	var v identityapp.RoleView
	err := json.Unmarshal(raw, &v)
	return v, err
}

func loadAdminView(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, id uuid.UUID) (identityapp.AdminView, error) {
	var out identityapp.AdminView
	var status string
	err := q.QueryRow(ctx, `SELECT id,email,display_name,status,locale,note,last_login_at,version FROM identity.admin_accounts WHERE id=$1 AND status<>'anonymized'`, id).Scan(&out.ID, &out.Email, &out.DisplayName, &status, &out.Locale, &out.Note, &out.LastLoginAt, &out.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, &domain.Error{Code: domain.CodeNotFound}
	}
	if err != nil {
		return out, err
	}
	out.Status = domain.AccountStatus(status)
	rows, err := q.Query(ctx, `SELECT r.id,r.code,r.display_name,r.description,r.kind,r.status,r.protected,r.version,rp.permission_code FROM identity.admin_role_assignments ar JOIN identity.roles r ON r.id=ar.role_id LEFT JOIN identity.role_permissions rp ON rp.role_id=r.id WHERE ar.admin_id=$1 ORDER BY r.code,rp.permission_code`, id)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	index := map[uuid.UUID]int{}
	for rows.Next() {
		var role identityapp.RoleView
		var kind, status string
		var permission *string
		if err := rows.Scan(&role.ID, &role.Code, &role.DisplayName, &role.Description, &kind, &status, &role.Protected, &role.Version, &permission); err != nil {
			return out, err
		}
		pos, ok := index[role.ID]
		if !ok {
			role.Kind = domain.RoleKind(kind)
			role.Status = domain.RoleStatus(status)
			pos = len(out.Roles)
			index[role.ID] = pos
			out.Roles = append(out.Roles, role)
		}
		if permission != nil {
			out.Roles[pos].PermissionCodes = append(out.Roles[pos].PermissionCodes, domain.PermissionCode(*permission))
		}
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	rows.Close()
	out.EffectivePermissions, err = effectiveAdminPermissions(ctx, q, out.Roles)
	return out, err
}

func effectiveAdminPermissions(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, roles []identityapp.RoleView) ([]domain.PermissionCode, error) {
	system := false
	activeRoles := make(map[uuid.UUID]struct{}, len(roles))
	for _, role := range roles {
		if role.Status != domain.RoleActive {
			continue
		}
		activeRoles[role.ID] = struct{}{}
		if role.Kind == domain.RoleSystemAdministrator && role.Code == domain.SystemAdministratorRoleCode {
			system = true
		}
	}
	rows, err := q.Query(ctx, `SELECT code,delegation_policy FROM identity.permissions WHERE status='active' ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	active := map[domain.PermissionCode]domain.DelegationPolicy{}
	for rows.Next() {
		var code domain.PermissionCode
		var policy domain.DelegationPolicy
		if err := rows.Scan(&code, &policy); err != nil {
			return nil, err
		}
		active[code] = policy
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	set := map[domain.PermissionCode]struct{}{}
	if system {
		for code := range active {
			set[code] = struct{}{}
		}
	} else {
		for _, role := range roles {
			if _, ok := activeRoles[role.ID]; !ok {
				continue
			}
			for _, code := range role.PermissionCodes {
				if active[code] == domain.DelegationAssignable {
					set[code] = struct{}{}
				}
			}
		}
	}
	out := make([]domain.PermissionCode, 0, len(set))
	for code := range set {
		out = append(out, code)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

func loadRoleView(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, id uuid.UUID) (identityapp.RoleView, error) {
	var out identityapp.RoleView
	var kind, status string
	err := q.QueryRow(ctx, `SELECT id,code,display_name,description,kind,status,protected,version FROM identity.roles WHERE id=$1`, id).Scan(&out.ID, &out.Code, &out.DisplayName, &out.Description, &kind, &status, &out.Protected, &out.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, &domain.Error{Code: domain.CodeNotFound}
	}
	if err != nil {
		return out, err
	}
	out.Kind = domain.RoleKind(kind)
	out.Status = domain.RoleStatus(status)
	rows, err := q.Query(ctx, `SELECT permission_code FROM identity.role_permissions WHERE role_id=$1 ORDER BY permission_code`, id)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return out, err
		}
		out.PermissionCodes = append(out.PermissionCodes, domain.PermissionCode(code))
	}
	return out, rows.Err()
}

func validateActiveRoles(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) error {
	for _, id := range ids {
		var status string
		if err := tx.QueryRow(ctx, `SELECT status FROM identity.roles WHERE id=$1 FOR UPDATE`, id).Scan(&status); errors.Is(err, pgx.ErrNoRows) {
			return &domain.Error{Code: domain.CodeIdentityInvalid}
		} else if err != nil {
			return err
		}
		if status != "active" {
			return &domain.Error{Code: domain.CodeIdentityInvalid}
		}
	}
	return nil
}
func effectiveSystemHolder(ctx context.Context, tx pgx.Tx, adminID uuid.UUID) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM identity.admin_accounts a JOIN identity.admin_role_assignments ar ON ar.admin_id=a.id JOIN identity.roles r ON r.id=ar.role_id WHERE a.id=$1 AND a.status='active' AND r.kind='system_administrator' AND r.status='active' AND r.protected)`, adminID).Scan(&exists)
	return exists, err
}
func effectiveSystemHolderCount(ctx context.Context, tx pgx.Tx) (int, error) {
	var count int
	err := tx.QueryRow(ctx, `SELECT count(DISTINCT a.id) FROM identity.admin_accounts a JOIN identity.admin_role_assignments ar ON ar.admin_id=a.id JOIN identity.roles r ON r.id=ar.role_id WHERE a.status='active' AND r.kind='system_administrator' AND r.status='active' AND r.protected`).Scan(&count)
	return count, err
}

func insertManagementAudit(ctx context.Context, tx pgx.Tx, actor identityapp.ManagementActor, action, objectKind string, objectID uuid.UUID, before, after any, now time.Time) error {
	beforeJSON, afterJSON := any(nil), any(nil)
	if before != nil {
		raw, _ := json.Marshal(before)
		beforeJSON = raw
	}
	if after != nil {
		raw, _ := json.Marshal(after)
		afterJSON = raw
	}
	roles := append([]string(nil), actor.Principal.RoleCodes...)
	sort.Strings(roles)
	_, err := tx.Exec(ctx, `INSERT INTO platform.audit_log(id,actor_id,actor_name,session_id,role_codes,module,action,result,object_kind,object_id,before_state,after_state,request_id,client_ip,user_agent,occurred_at)VALUES($1,$2,$3,$4,$5,'identity',$6,'succeeded',$7,$8,$9,$10,$11,$12,$13,$14)`, uuid.New(), actor.Principal.AdminID, actor.Principal.DisplayName, nullableUUID(actor.Principal.SessionID), roles, action, objectKind, nullableUUID(objectID), beforeJSON, afterJSON, actor.Metadata.RequestID, nullableAddr(actor.Metadata.ClientIP), actor.Metadata.UserAgent, now)
	return err
}
func nullableUUID(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}
