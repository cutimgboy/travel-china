package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/postgres/dbgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Store) FindLogin(ctx context.Context, email string) (*identityapp.LoginRecord, error) {
	row, err := dbgen.New(s.pool).FindAdminLogin(ctx, pgText(email))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	record := &identityapp.LoginRecord{AdminID: uuid.UUID(row.ID.Bytes), DisplayName: row.DisplayName.String, Status: domain.AccountStatus(row.Status), PasswordHash: row.PasswordHash.String, AuthVersion: row.AuthVersion}
	if row.LockedUntil.Valid {
		value := row.LockedUntil.Time
		record.LockedUntil = &value
	}
	return record, nil
}

func (s *Store) RecordLoginFailure(ctx context.Context, in identityapp.LoginFailure) (identityapp.LoginFailureOutcome, error) {
	outcome := identityapp.LoginFailureOrdinary
	err := s.tx(ctx, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		target := uuid.Nil
		if in.AdminID != uuid.Nil {
			var status string
			var count int
			var started, locked *time.Time
			err := tx.QueryRow(ctx, `SELECT status,failed_login_count,failed_window_started_at,locked_until FROM identity.admin_accounts WHERE id=$1 FOR UPDATE`, in.AdminID).Scan(&status, &count, &started, &locked)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			if err == nil {
				target = in.AdminID
				if status == string(domain.AccountActive) {
					if locked != nil && in.Now.Before(*locked) {
						outcome = identityapp.LoginFailureAlreadyLocked
						if err := insertSecurityEvent(ctx, q, securityEvent{Kind: "identity.login", Result: "failed", Reason: "ACCOUNT_LOCKED", At: in.Now, Target: target, Metadata: in.Metadata}); err != nil {
							return err
						}
						return insertAuthenticationAudit(ctx, tx, authenticationAudit{Action: "identity.login.failed", Result: "failed", FailureCode: "ACCOUNT_LOCKED", ObjectKind: "admin_account", ObjectID: target, Metadata: in.Metadata, Summary: map[string]any{"outcome": "locked"}, At: in.Now})
					}
					if started == nil || !in.Now.Before(started.Add(15*time.Minute)) {
						count = 1
						started = &in.Now
						locked = nil
					} else {
						count++
					}
					if count >= 5 {
						value := in.Now.Add(15 * time.Minute)
						locked = &value
						outcome = identityapp.LoginFailureNewlyLocked
					}
					_, err = tx.Exec(ctx, `UPDATE identity.admin_accounts SET failed_login_count=$2,failed_window_started_at=$3,locked_until=$4,updated_at=$5 WHERE id=$1`, in.AdminID, count, started, locked, in.Now)
					if err != nil {
						return err
					}
				}
			}
		}
		kind, reason, auditAction, auditFailureCode, auditOutcome := "identity.login", "INVALID_CREDENTIALS", "identity.login.failed", "INVALID_CREDENTIALS", "invalid_credentials"
		if outcome == identityapp.LoginFailureNewlyLocked {
			kind, reason, auditAction, auditFailureCode, auditOutcome = "identity.account.locked", "LOCK_THRESHOLD_REACHED", "identity.account.locked", "LOCK_THRESHOLD_REACHED", "locked"
		}
		if err := insertSecurityEvent(ctx, q, securityEvent{Kind: kind, Result: "failed", Reason: reason, At: in.Now, Target: target, Metadata: in.Metadata, Fingerprint: in.SubjectFingerprint[:]}); err != nil {
			return err
		}
		return insertAuthenticationAudit(ctx, tx, authenticationAudit{Action: auditAction, Result: "failed", FailureCode: auditFailureCode, ObjectKind: "admin_account", ObjectID: target, Metadata: in.Metadata, Summary: map[string]any{"outcome": auditOutcome}, At: in.Now})
	})
	if err != nil {
		return identityapp.LoginFailureOrdinary, err
	}
	return outcome, nil
}

func (s *Store) CommitSuccessfulLogin(ctx context.Context, in identityapp.CommitLogin) (view identityapp.SessionView, err error) {
	lockedOutcome := false
	err = s.tx(ctx, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		var status, passwordHash, displayName string
		var authVersion int64
		var locked *time.Time
		err := tx.QueryRow(ctx, `SELECT a.status,a.auth_version,a.locked_until,c.password_hash,a.display_name FROM identity.admin_accounts a JOIN identity.admin_password_credentials c ON c.admin_id=a.id WHERE a.id=$1 AND a.email_normalized=$2 FOR UPDATE OF a,c`, in.AdminID, in.EmailNormalized).Scan(&status, &authVersion, &locked, &passwordHash, &displayName)
		if errors.Is(err, pgx.ErrNoRows) {
			return credentialsInvalid()
		}
		if err != nil {
			return err
		}
		if status != string(domain.AccountActive) || passwordHash != in.ExpectedPasswordHash {
			return credentialsInvalid()
		}
		if locked != nil && in.Now.Before(*locked) {
			if err := insertSecurityEvent(ctx, q, securityEvent{Kind: "identity.login", Result: "failed", Reason: "ACCOUNT_LOCKED", At: in.Now, Target: in.AdminID, Metadata: in.Metadata}); err != nil {
				return err
			}
			if err := insertAuthenticationAudit(ctx, tx, authenticationAudit{Action: "identity.login.failed", Result: "failed", FailureCode: "ACCOUNT_LOCKED", ObjectKind: "admin_account", ObjectID: in.AdminID, Metadata: in.Metadata, Summary: map[string]any{"outcome": "locked"}, At: in.Now}); err != nil {
				return err
			}
			lockedOutcome = true
			return nil
		}
		if in.UpgradedPasswordHash != "" {
			tag, err := tx.Exec(ctx, `UPDATE identity.admin_password_credentials SET password_hash=$2,password_changed_at=$3,updated_at=$3 WHERE admin_id=$1 AND password_hash=$4`, in.AdminID, in.UpgradedPasswordHash, in.Now, in.ExpectedPasswordHash)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return credentialsInvalid()
			}
		}
		_, err = tx.Exec(ctx, `UPDATE identity.admin_accounts SET failed_login_count=0,failed_window_started_at=NULL,locked_until=NULL,last_login_at=$2,updated_at=$2 WHERE id=$1`, in.AdminID, in.Now)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at,last_ip,user_agent)VALUES($1,$2,$3,$4,$5,$5,$6,$7,$8,$9)`, in.SessionID, in.AdminID, in.TokenDigest[:], authVersion, in.Now, in.IdleExpiresAt, in.AbsoluteExpiresAt, nullableAddr(in.Metadata.ClientIP), in.Metadata.UserAgent)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `WITH victim AS (SELECT id FROM identity.admin_sessions WHERE admin_id=$1 AND revoked_at IS NULL AND idle_expires_at>$2 AND absolute_expires_at>$2 ORDER BY last_seen_at DESC,created_at DESC,id DESC OFFSET 5 LIMIT 1 FOR UPDATE) UPDATE identity.admin_sessions s SET revoked_at=$2,revoked_reason='session_limit' FROM victim WHERE s.id=victim.id`, in.AdminID, in.Now)
		if err != nil {
			return err
		}
		if err := insertSecurityEvent(ctx, q, securityEvent{Kind: "identity.login", Result: "succeeded", At: in.Now, Target: in.AdminID, Actor: in.AdminID, Session: in.SessionID, Metadata: in.Metadata}); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT r.code FROM identity.admin_role_assignments a JOIN identity.roles r ON r.id=a.role_id WHERE a.admin_id=$1 AND r.status='active' ORDER BY r.code`, in.AdminID)
		if err != nil {
			return err
		}
		roles := []string{}
		for rows.Next() {
			var code string
			if err := rows.Scan(&code); err != nil {
				rows.Close()
				return err
			}
			roles = append(roles, code)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		actor := domain.AdminPrincipal{AdminID: in.AdminID, DisplayName: displayName, SessionID: in.SessionID, AuthVersion: authVersion, RoleCodes: roles}
		if err := insertAuthenticationAudit(ctx, tx, authenticationAudit{Action: "identity.login.succeeded", Result: "succeeded", ObjectKind: "admin_account", ObjectID: in.AdminID, Actor: &actor, Metadata: in.Metadata, Summary: map[string]any{"outcome": "authenticated"}, At: in.Now}); err != nil {
			return err
		}
		view = identityapp.SessionView{ID: in.SessionID, CreatedAt: in.Now, LastSeenAt: in.Now, IdleExpiresAt: in.IdleExpiresAt, AbsoluteExpiresAt: in.AbsoluteExpiresAt, Current: true}
		return nil
	})
	if err == nil && lockedOutcome {
		err = identityapp.NewAccountLockedError()
	}
	return view, err
}

func (s *Store) FindCredential(ctx context.Context, id uuid.UUID) (*identityapp.CredentialRecord, error) {
	row, err := dbgen.New(s.pool).FindAdminCredential(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &identityapp.CredentialRecord{AdminID: id, PasswordHash: row.PasswordHash, EmailNormalized: row.EmailNormalized.String}, nil
}

func (s *Store) CommitPasswordChange(ctx context.Context, in identityapp.CommitPasswordChange) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		adminID := in.Actor.Principal.AdminID
		var status string
		var current string
		err := tx.QueryRow(ctx, `SELECT a.status,c.password_hash FROM identity.admin_accounts a JOIN identity.admin_password_credentials c ON c.admin_id=a.id WHERE a.id=$1 FOR UPDATE OF a,c`, adminID).Scan(&status, &current)
		if err != nil {
			return err
		}
		if status != string(domain.AccountActive) || current != in.ExpectedPasswordHash {
			return credentialsInvalid()
		}
		_, err = tx.Exec(ctx, `UPDATE identity.admin_password_credentials SET password_hash=$2,password_changed_at=$3,updated_at=$3 WHERE admin_id=$1`, adminID, in.NewPasswordHash, in.Now)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE identity.admin_accounts SET auth_version=auth_version+1,version=version+1,failed_login_count=0,failed_window_started_at=NULL,locked_until=NULL,updated_at=$2 WHERE id=$1`, adminID, in.Now)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE identity.admin_sessions SET revoked_at=$2,revoked_reason='password_changed' WHERE admin_id=$1 AND revoked_at IS NULL`, adminID, in.Now)
		if err != nil {
			return err
		}
		if err := insertSecurityEvent(ctx, q, securityEvent{Kind: "identity.password.changed", Result: "succeeded", At: in.Now, Target: adminID, Actor: adminID, Session: in.Actor.Principal.SessionID, Metadata: in.Actor.Metadata}); err != nil {
			return err
		}
		return insertAuthenticationAudit(ctx, tx, authenticationAudit{Action: "identity.password.changed", Result: "succeeded", ObjectKind: "admin_account", ObjectID: adminID, Actor: &in.Actor.Principal, Metadata: in.Actor.Metadata, Summary: map[string]any{"sessionsRevoked": true}, At: in.Now})
	})
}

func (s *Store) FindOneTimeToken(ctx context.Context, digest [sha256.Size]byte) (*identityapp.OneTimeTokenRecord, error) {
	var record identityapp.OneTimeTokenRecord
	var purpose, status string
	err := s.pool.QueryRow(ctx, `SELECT admin_id,purpose,token_id,key_version,COALESCE(issuance_context,''),CASE WHEN used_at IS NOT NULL THEN 'used' WHEN revoked_at IS NOT NULL THEN 'revoked' ELSE 'issued' END,expires_at,COALESCE((SELECT email_normalized FROM identity.admin_accounts WHERE id=t.admin_id),'') FROM identity.admin_one_time_tokens t WHERE token_digest=$1`, digest[:]).Scan(&record.AdminID, &purpose, &record.TokenID, &record.KeyVersion, &record.IssuanceContext, &status, &record.ExpiresAt, &record.EmailNormalized)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	record.Purpose = domain.TokenPurpose(purpose)
	record.Status = domain.TokenStatus(status)
	return &record, nil
}

func (s *Store) ConsumePasswordToken(ctx context.Context, in identityapp.ConsumePasswordToken) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		var adminID uuid.UUID
		var purpose string
		var tokenID []byte
		var keyVersion int
		var issuanceContext *string
		var used, revoked *time.Time
		var expires time.Time
		err := tx.QueryRow(ctx, `SELECT admin_id,purpose,token_id,key_version,issuance_context,used_at,revoked_at,expires_at FROM identity.admin_one_time_tokens WHERE token_digest=$1 FOR UPDATE`, in.TokenDigest[:]).Scan(&adminID, &purpose, &tokenID, &keyVersion, &issuanceContext, &used, &revoked, &expires)
		if errors.Is(err, pgx.ErrNoRows) {
			return tokenInvalid()
		}
		if err != nil {
			return err
		}
		if adminID != in.AdminID || purpose != string(in.Purpose) || keyVersion != int(in.KeyVersion) || issuanceContext == nil || *issuanceContext != in.IssuanceContext || !bytes.Equal(tokenID, in.TokenID) || used != nil || revoked != nil || !in.Now.Before(expires) {
			return tokenInvalid()
		}
		var status string
		err = tx.QueryRow(ctx, `SELECT status FROM identity.admin_accounts WHERE id=$1 FOR UPDATE`, adminID).Scan(&status)
		if err != nil {
			return err
		}
		if in.Purpose == domain.TokenActivation && status != string(domain.AccountInvited) || in.Purpose == domain.TokenPasswordReset && status != string(domain.AccountActive) {
			return tokenInvalid()
		}
		if in.Purpose == domain.TokenActivation {
			_, err = tx.Exec(ctx, `INSERT INTO identity.admin_password_credentials(id,admin_id,password_hash,password_changed_at,created_at,updated_at)VALUES($1,$2,$3,$4,$4,$4)`, uuid.New(), adminID, in.PasswordHash, in.Now)
			if err == nil {
				_, err = tx.Exec(ctx, `UPDATE identity.admin_accounts SET status='active',activated_at=$2,auth_version=auth_version+1,version=version+1,failed_login_count=0,failed_window_started_at=NULL,locked_until=NULL,updated_at=$2 WHERE id=$1`, adminID, in.Now)
			}
		} else {
			var tag pgconn.CommandTag
			tag, err = tx.Exec(ctx, `UPDATE identity.admin_password_credentials SET password_hash=$2,password_changed_at=$3,updated_at=$3 WHERE admin_id=$1`, adminID, in.PasswordHash, in.Now)
			if err == nil && tag.RowsAffected() != 1 {
				return tokenInvalid()
			}
			if err == nil {
				_, err = tx.Exec(ctx, `UPDATE identity.admin_accounts SET auth_version=auth_version+1,version=version+1,failed_login_count=0,failed_window_started_at=NULL,locked_until=NULL,updated_at=$2 WHERE id=$1`, adminID, in.Now)
			}
			if err == nil {
				_, err = tx.Exec(ctx, `UPDATE identity.admin_sessions SET revoked_at=$2,revoked_reason='password_reset' WHERE admin_id=$1 AND revoked_at IS NULL`, adminID, in.Now)
			}
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE identity.admin_one_time_tokens SET used_at=$2 WHERE token_digest=$1`, in.TokenDigest[:], in.Now)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE identity.admin_one_time_tokens SET revoked_at=$3 WHERE admin_id=$1 AND purpose=$2 AND token_digest<>$4 AND used_at IS NULL AND revoked_at IS NULL`, adminID, string(in.Purpose), in.Now, in.TokenDigest[:])
		if err != nil {
			return err
		}
		action := "identity." + string(in.Purpose) + ".consumed"
		if err := insertSecurityEvent(ctx, q, securityEvent{Kind: action, Result: "succeeded", At: in.Now, Target: adminID, Metadata: in.Metadata}); err != nil {
			return err
		}
		return insertAuthenticationAudit(ctx, tx, authenticationAudit{Action: action, Result: "succeeded", ObjectKind: "admin_account", ObjectID: adminID, Metadata: in.Metadata, Summary: map[string]any{"purpose": string(in.Purpose)}, At: in.Now})
	})
}
