package postgres

import (
	"context"
	"errors"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/postgres/dbgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Store) SessionMetricSnapshot(ctx context.Context, now time.Time) (active, revoked int64, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE revoked_at IS NULL AND idle_expires_at > $1 AND absolute_expires_at > $1 AND issued_auth_version=a.auth_version AND a.status='active'),
			count(*) FILTER (WHERE revoked_at IS NOT NULL)
		FROM identity.admin_sessions s
		JOIN identity.admin_accounts a ON a.id=s.admin_id`, now).Scan(&active, &revoked)
	return active, revoked, err
}

func (s *Store) Resolve(ctx context.Context, in identityapp.ResolveSessionInput) (*identityapp.ResolvedSession, error) {
	var out *identityapp.ResolvedSession
	err := s.tx(ctx, func(tx pgx.Tx) error {
		var adminID, sessionID uuid.UUID
		var display, status string
		var authVersion, issued int64
		var created, lastSeen, idle, absolute time.Time
		var revoked *time.Time
		err := tx.QueryRow(ctx, `SELECT a.id,a.display_name,a.status,a.auth_version,s.id,s.issued_auth_version,s.created_at,s.last_seen_at,s.idle_expires_at,s.absolute_expires_at,s.revoked_at FROM identity.admin_sessions s JOIN identity.admin_accounts a ON a.id=s.admin_id WHERE s.token_digest=$1 FOR UPDATE OF s`, in.TokenDigest[:]).Scan(&adminID, &display, &status, &authVersion, &sessionID, &issued, &created, &lastSeen, &idle, &absolute, &revoked)
		if errors.Is(err, pgx.ErrNoRows) {
			return sessionInvalid()
		}
		if err != nil {
			return err
		}
		if status != string(domain.AccountActive) || revoked != nil || issued != authVersion || !in.Now.Before(idle) || !in.Now.Before(absolute) {
			return sessionInvalid()
		}
		if in.Touch {
			if !in.Now.Before(lastSeen.Add(identityapp.TouchInterval)) {
				next := in.Now.Add(identityapp.IdleLifetime)
				if next.After(absolute) {
					next = absolute
				}
				_, err = tx.Exec(ctx, `UPDATE identity.admin_sessions SET last_seen_at=$2,idle_expires_at=$3,last_ip=$4,user_agent=$5 WHERE id=$1`, sessionID, in.Now, next, nullableAddr(in.Metadata.ClientIP), in.Metadata.UserAgent)
				if err != nil {
					return err
				}
				lastSeen, idle = in.Now, next
			}
		}
		q := dbgen.New(tx)
		var orphanRoles, illegalPermissions int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM identity.admin_role_assignments a LEFT JOIN identity.roles r ON r.id=a.role_id WHERE a.admin_id=$1 AND r.id IS NULL`, adminID).Scan(&orphanRoles); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM identity.admin_role_assignments a JOIN identity.role_permissions rp ON rp.role_id=a.role_id LEFT JOIN identity.permissions p ON p.code=rp.permission_code WHERE a.admin_id=$1 AND (p.code IS NULL OR p.status<>'active' OR p.delegation_policy<>'assignable')`, adminID).Scan(&illegalPermissions); err != nil {
			return err
		}
		if s.observer != nil && orphanRoles != 0 {
			s.observer.ObserveUnexpected(context.Background(), identityapp.UnexpectedOrphanRoleRelation)
		}
		if s.observer != nil && illegalPermissions != 0 {
			s.observer.ObserveUnexpected(context.Background(), identityapp.UnexpectedIllegalPermissionRelation)
		}
		permissions, err := q.ListActivePermissions(ctx)
		if err != nil {
			return err
		}
		catalogItems := make([]domain.Permission, 0, len(permissions))
		for _, p := range permissions {
			catalogItems = append(catalogItems, domain.Permission{Code: domain.PermissionCode(p.Code), Module: p.Module, Description: p.Description, DelegationPolicy: domain.DelegationPolicy(p.DelegationPolicy), Status: domain.PermissionStatus(p.Status)})
		}
		catalog, err := domain.NewPermissionCatalog(catalogItems)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT r.id,r.code,r.kind,r.status,rp.permission_code FROM identity.admin_role_assignments a JOIN identity.roles r ON r.id=a.role_id LEFT JOIN identity.role_permissions rp ON rp.role_id=r.id WHERE a.admin_id=$1 ORDER BY r.code,rp.permission_code`, adminID)
		if err != nil {
			return err
		}
		defer rows.Close()
		grants := []domain.RoleGrant{}
		index := map[uuid.UUID]int{}
		for rows.Next() {
			var id uuid.UUID
			var code, kind, roleStatus string
			var permission *string
			if err := rows.Scan(&id, &code, &kind, &roleStatus, &permission); err != nil {
				return err
			}
			position, ok := index[id]
			if !ok {
				position = len(grants)
				index[id] = position
				grants = append(grants, domain.RoleGrant{ID: id, Code: code, Kind: domain.RoleKind(kind), Status: domain.RoleStatus(roleStatus)})
			}
			if permission != nil {
				grants[position].Permissions = append(grants[position].Permissions, domain.PermissionCode(*permission))
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		out = &identityapp.ResolvedSession{AdminID: adminID, DisplayName: display, SessionID: sessionID, AuthVersion: authVersion, RoleGrants: grants, Catalog: catalog, CreatedAt: created, LastSeenAt: lastSeen, IdleExpiresAt: idle, AbsoluteExpiresAt: absolute}
		return nil
	})
	return out, err
}

func (s *Store) ListOwnSessions(ctx context.Context, adminID uuid.UUID, now time.Time) ([]identityapp.SessionView, error) {
	rows, err := dbgen.New(s.pool).ListActiveAdminSessions(ctx, dbgen.ListActiveAdminSessionsParams{AdminID: pgUUID(adminID), IdleExpiresAt: pgTime(now)})
	if err != nil {
		return nil, err
	}
	views := make([]identityapp.SessionView, 0, len(rows))
	for _, row := range rows {
		views = append(views, identityapp.SessionView{ID: uuid.UUID(row.ID.Bytes), CreatedAt: row.CreatedAt.Time, LastSeenAt: row.LastSeenAt.Time, IdleExpiresAt: row.IdleExpiresAt.Time, AbsoluteExpiresAt: row.AbsoluteExpiresAt.Time})
	}
	return views, nil
}
func (s *Store) RevokeOwnSession(ctx context.Context, in identityapp.RevokeSessionInput) (bool, error) {
	var revoked bool
	err := s.tx(ctx, func(tx pgx.Tx) error {
		adminID := in.Actor.Principal.AdminID
		tag, err := tx.Exec(ctx, `UPDATE identity.admin_sessions SET revoked_at=$3,revoked_reason='owner_revoked',revoked_by_id=$1 WHERE id=$2 AND admin_id=$1 AND revoked_at IS NULL`, adminID, in.SessionID, in.Now)
		if err != nil {
			return err
		}
		revoked = tag.RowsAffected() == 1
		if !revoked {
			return nil
		}
		if err := insertSecurityEvent(ctx, dbgen.New(tx), securityEvent{Kind: "identity.session.revoked", Result: "succeeded", At: in.Now, Target: adminID, Actor: adminID, Session: in.Actor.Principal.SessionID, Metadata: in.Actor.Metadata}); err != nil {
			return err
		}
		return insertAuthenticationAudit(ctx, tx, authenticationAudit{Action: "identity.session.revoked", Result: "succeeded", ObjectKind: "admin_session", ObjectID: in.SessionID, Actor: &in.Actor.Principal, Metadata: in.Actor.Metadata, Summary: map[string]any{"scope": "single"}, At: in.Now})
	})
	if err != nil {
		revoked = false
	}
	return revoked, err
}
func (s *Store) RevokeAllOwnSessions(ctx context.Context, in identityapp.RevokeAllSessionsInput) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		adminID := in.Actor.Principal.AdminID
		_, err := tx.Exec(ctx, `UPDATE identity.admin_sessions SET revoked_at=$2,revoked_reason='owner_revoked_all',revoked_by_id=$1 WHERE admin_id=$1 AND revoked_at IS NULL`, adminID, in.Now)
		if err != nil {
			return err
		}
		if err := insertSecurityEvent(ctx, dbgen.New(tx), securityEvent{Kind: "identity.sessions.revoked_all", Result: "succeeded", At: in.Now, Target: adminID, Actor: adminID, Session: in.Actor.Principal.SessionID, Metadata: in.Actor.Metadata}); err != nil {
			return err
		}
		return insertAuthenticationAudit(ctx, tx, authenticationAudit{Action: "identity.sessions.revoked_all", Result: "succeeded", ObjectKind: "admin_account", ObjectID: adminID, Actor: &in.Actor.Principal, Metadata: in.Actor.Metadata, Summary: map[string]any{"scope": "all"}, At: in.Now})
	})
}
