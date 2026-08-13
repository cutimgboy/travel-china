package postgres

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/netip"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestAuthenticationLoginWritesSanitizedImmutableAuditWithRequestContext(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "audit-login@example.com", "phc")
	roleID := insertReconciliationRole(t, ctx, pool, "audit_operator", nil)
	if _, err := pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id) VALUES($1,$2,$1)`, adminID, roleID); err != nil {
		t.Fatal(err)
	}
	metadata := identityapp.RequestMetadata{RequestID: "audit-login-request", ClientIP: netip.MustParseAddr("203.0.113.7"), UserAgent: "audit-agent"}
	sessionID := uuid.New()
	if _, err := store.CommitSuccessfulLogin(ctx, identityapp.CommitLogin{EmailNormalized: "audit-login@example.com", AdminID: adminID, ExpectedPasswordHash: "phc", SessionID: sessionID, TokenDigest: [32]byte{91}, Now: now, IdleExpiresAt: now.Add(30 * time.Minute), AbsoluteExpiresAt: now.Add(8 * time.Hour), Metadata: metadata}); err != nil {
		t.Fatal(err)
	}
	var actor, auditSession, objectID uuid.UUID
	var actorName, action, objectKind, requestID, clientIP, userAgent string
	var roles []string
	var summary []byte
	if err := pool.QueryRow(ctx, `SELECT actor_id,actor_name,session_id,role_codes,action,object_kind,object_id,request_id,host(client_ip),user_agent,query_summary FROM platform.audit_log WHERE action='identity.login.succeeded' AND object_id=$1`, adminID).Scan(&actor, &actorName, &auditSession, &roles, &action, &objectKind, &objectID, &requestID, &clientIP, &userAgent, &summary); err != nil {
		t.Fatal(err)
	}
	if actor != adminID || actorName != "Operator" || auditSession != sessionID || len(roles) != 1 || roles[0] != "audit_operator" || objectKind != "admin_account" || objectID != adminID || requestID != metadata.RequestID || clientIP != metadata.ClientIP.String() || userAgent != metadata.UserAgent {
		t.Fatalf("login audit context = actor:%s/%q session:%s roles:%v object:%s/%s request:%q ip:%q agent:%q action:%q", actor, actorName, auditSession, roles, objectKind, objectID, requestID, clientIP, userAgent, action)
	}
	var decoded map[string]any
	if err := json.Unmarshal(summary, &decoded); err != nil || len(decoded) != 1 || decoded["outcome"] != "authenticated" {
		t.Fatalf("login audit summary = %s err=%v", summary, err)
	}
}

func TestAuthenticationLockedLoginSuccessfulCommitObservesConcurrentAccountLock(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "concurrent-lock@example.com", "phc")
	if _, err := pool.Exec(ctx, `UPDATE identity.admin_accounts SET failed_login_count=5,failed_window_started_at=$2,locked_until=$3 WHERE id=$1`, adminID, now.Add(-time.Minute), now.Add(15*time.Minute)); err != nil {
		t.Fatal(err)
	}
	sessionID := uuid.New()
	metadata := authenticationTestMetadata("concurrent-lock-commit")
	_, err := store.CommitSuccessfulLogin(ctx, identityapp.CommitLogin{EmailNormalized: "concurrent-lock@example.com", AdminID: adminID, ExpectedPasswordHash: "phc", SessionID: sessionID, TokenDigest: [32]byte{92}, Now: now, IdleExpiresAt: now.Add(30 * time.Minute), AbsoluteExpiresAt: now.Add(8 * time.Hour), Metadata: metadata})
	if !identityapp.IsAccountLocked(err) || !domain.IsCode(err, domain.CodeInvalidCredentials) {
		t.Fatalf("commit-time lock err=%v locked=%v invalid=%v", err, identityapp.IsAccountLocked(err), domain.IsCode(err, domain.CodeInvalidCredentials))
	}
	var sessions, events, audits int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_sessions WHERE id=$1`, sessionID).Scan(&sessions)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1 AND request_id=$2 AND event_kind='identity.login' AND reason_code='ACCOUNT_LOCKED'`, adminID, metadata.RequestID).Scan(&events)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log WHERE object_id=$1 AND request_id=$2 AND action='identity.login.failed' AND failure_code='ACCOUNT_LOCKED'`, adminID, metadata.RequestID).Scan(&audits)
	if sessions != 0 || events != 1 || audits != 1 {
		t.Fatalf("commit-time lock sessions=%d events=%d audits=%d", sessions, events, audits)
	}
}

func TestAuthenticationAuditFailureRollsBackConcurrentLockObservation(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "concurrent-lock-rollback@example.com", "phc")
	if _, err := pool.Exec(ctx, `UPDATE identity.admin_accounts SET failed_login_count=5,failed_window_started_at=$2,locked_until=$3 WHERE id=$1`, adminID, now.Add(-time.Minute), now.Add(15*time.Minute)); err != nil {
		t.Fatal(err)
	}
	installRejectIdentityAuditTrigger(t, ctx, pool)
	metadata := authenticationTestMetadata("concurrent-lock-audit-rollback")
	_, err := store.CommitSuccessfulLogin(ctx, identityapp.CommitLogin{EmailNormalized: "concurrent-lock-rollback@example.com", AdminID: adminID, ExpectedPasswordHash: "phc", SessionID: uuid.New(), TokenDigest: [32]byte{93}, Now: now, IdleExpiresAt: now.Add(30 * time.Minute), AbsoluteExpiresAt: now.Add(8 * time.Hour), Metadata: metadata})
	if err == nil || identityapp.IsAccountLocked(err) {
		t.Fatalf("audit failure err=%v locked=%v", err, identityapp.IsAccountLocked(err))
	}
	var events, audits int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1 AND request_id=$2`, adminID, metadata.RequestID).Scan(&events)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log WHERE object_id=$1 AND request_id=$2`, adminID, metadata.RequestID).Scan(&audits)
	if events != 0 || audits != 0 {
		t.Fatalf("concurrent lock audit failure partially committed events=%d audits=%d", events, audits)
	}
}

func TestAuthenticationAuditFailureRollsBackLoginFailureCounterAndSecurityEvent(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "audit-rollback@example.com", "phc")
	installRejectIdentityAuditTrigger(t, ctx, pool)
	_, err := store.RecordLoginFailure(ctx, identityapp.LoginFailure{AdminID: adminID, EmailNormalized: "audit-rollback@example.com", Now: now, Metadata: identityapp.RequestMetadata{RequestID: "audit-rollback-request"}})
	if err == nil {
		t.Fatal("audit insertion failure accepted")
	}
	var failures, events, audits int
	if err := pool.QueryRow(ctx, `SELECT failed_login_count FROM identity.admin_accounts WHERE id=$1`, adminID).Scan(&failures); err != nil {
		t.Fatal(err)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`, adminID).Scan(&events)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log WHERE object_id=$1`, adminID).Scan(&audits)
	if failures != 0 || events != 0 || audits != 0 {
		t.Fatalf("audit failure partially committed failures:%d events:%d audits:%d", failures, events, audits)
	}
}

func TestAuthenticationAuditFailureRollsBackCriticalTransactionClasses(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	installRejectIdentityAuditTrigger(t, ctx, pool)

	t.Run("new session insertion", func(t *testing.T) {
		adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "audit-session-rollback@example.com", "old-phc")
		sessionID := uuid.New()
		_, err := store.CommitSuccessfulLogin(ctx, identityapp.CommitLogin{EmailNormalized: "audit-session-rollback@example.com", AdminID: adminID, ExpectedPasswordHash: "old-phc", SessionID: sessionID, TokenDigest: [32]byte{81}, Now: now, IdleExpiresAt: now.Add(30 * time.Minute), AbsoluteExpiresAt: now.Add(8 * time.Hour), Metadata: authenticationTestMetadata("session-audit-rollback")})
		if err == nil {
			t.Fatal("audit insertion failure accepted")
		}
		var sessions, events int
		var lastLogin *time.Time
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_sessions WHERE id=$1`, sessionID).Scan(&sessions)
		_ = pool.QueryRow(ctx, `SELECT last_login_at FROM identity.admin_accounts WHERE id=$1`, adminID).Scan(&lastLogin)
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`, adminID).Scan(&events)
		if sessions != 0 || lastLogin != nil || events != 0 {
			t.Fatalf("audit failure partially committed sessions:%d lastLogin:%v events:%d", sessions, lastLogin, events)
		}
	})

	t.Run("activation token and credential", func(t *testing.T) {
		adminID := seedAdmin(t, ctx, pool, domain.AccountInvited, "audit-activation-rollback@example.com", "")
		digest, tokenID := [32]byte{82}, bytes.Repeat([]byte{82}, 32)
		_, err := pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at,issuance_context)VALUES($1,$2,'activation',1,$3,$4,$5,$6,$7,'audit-activation')`, uuid.New(), adminID, tokenID, digest[:], bytes.Repeat([]byte{83}, 32), now, now.Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		err = store.ConsumePasswordToken(ctx, identityapp.ConsumePasswordToken{AdminID: adminID, Purpose: domain.TokenActivation, TokenDigest: digest, TokenID: tokenID, KeyVersion: 1, IssuanceContext: "audit-activation", PasswordHash: "new-phc", Now: now, Metadata: authenticationTestMetadata("activation-audit-rollback")})
		if err == nil {
			t.Fatal("audit insertion failure accepted")
		}
		var status string
		var credentials, events int
		var used *time.Time
		_ = pool.QueryRow(ctx, `SELECT status FROM identity.admin_accounts WHERE id=$1`, adminID).Scan(&status)
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_password_credentials WHERE admin_id=$1`, adminID).Scan(&credentials)
		_ = pool.QueryRow(ctx, `SELECT used_at FROM identity.admin_one_time_tokens WHERE token_digest=$1`, digest[:]).Scan(&used)
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`, adminID).Scan(&events)
		if status != "invited" || credentials != 0 || used != nil || events != 0 {
			t.Fatalf("audit failure partially committed status:%s credentials:%d used:%v events:%d", status, credentials, used, events)
		}
	})

	t.Run("password reset token credential sessions and sibling token", func(t *testing.T) {
		adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "audit-reset-rollback@example.com", "old-phc")
		primaryDigest, siblingDigest := [32]byte{89}, [32]byte{90}
		primaryID, siblingID := bytes.Repeat([]byte{89}, 32), bytes.Repeat([]byte{90}, 32)
		for index, token := range []struct {
			digest [32]byte
			id     []byte
		}{{primaryDigest, primaryID}, {siblingDigest, siblingID}} {
			idem := bytes.Repeat([]byte{byte(91 + index)}, 32)
			if _, err := pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at,issuance_context)VALUES($1,$2,'password_reset',1,$3,$4,$5,$6,$7,'audit-reset')`, uuid.New(), adminID, token.id, token.digest[:], idem, now, now.Add(time.Hour)); err != nil {
				t.Fatal(err)
			}
		}
		sessionID := insertAuthenticationTestSession(t, ctx, pool, adminID, [32]byte{93}, now)
		err := store.ConsumePasswordToken(ctx, identityapp.ConsumePasswordToken{AdminID: adminID, Purpose: domain.TokenPasswordReset, TokenDigest: primaryDigest, TokenID: primaryID, KeyVersion: 1, IssuanceContext: "audit-reset", PasswordHash: "new-phc", Now: now, Metadata: authenticationTestMetadata("reset-audit-rollback")})
		if err == nil {
			t.Fatal("audit insertion failure accepted")
		}
		var hash string
		var authVersion int64
		var revoked, used, siblingRevoked *time.Time
		var events int
		_ = pool.QueryRow(ctx, `SELECT password_hash FROM identity.admin_password_credentials WHERE admin_id=$1`, adminID).Scan(&hash)
		_ = pool.QueryRow(ctx, `SELECT auth_version FROM identity.admin_accounts WHERE id=$1`, adminID).Scan(&authVersion)
		_ = pool.QueryRow(ctx, `SELECT revoked_at FROM identity.admin_sessions WHERE id=$1`, sessionID).Scan(&revoked)
		_ = pool.QueryRow(ctx, `SELECT used_at FROM identity.admin_one_time_tokens WHERE token_digest=$1`, primaryDigest[:]).Scan(&used)
		_ = pool.QueryRow(ctx, `SELECT revoked_at FROM identity.admin_one_time_tokens WHERE token_digest=$1`, siblingDigest[:]).Scan(&siblingRevoked)
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`, adminID).Scan(&events)
		if hash != "old-phc" || authVersion != 1 || revoked != nil || used != nil || siblingRevoked != nil || events != 0 {
			t.Fatalf("audit failure partially committed hash:%s auth:%d session:%v used:%v sibling:%v events:%d", hash, authVersion, revoked, used, siblingRevoked, events)
		}
	})

	t.Run("password change", func(t *testing.T) {
		adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "audit-password-rollback@example.com", "old-phc")
		sessionID := insertAuthenticationTestSession(t, ctx, pool, adminID, [32]byte{84}, now)
		actor := authenticationTestActor(adminID, sessionID, "password-audit-rollback")
		err := store.CommitPasswordChange(ctx, identityapp.CommitPasswordChange{Actor: actor, ExpectedPasswordHash: "old-phc", NewPasswordHash: "new-phc", Now: now, RevokeAllSessions: true})
		if err == nil {
			t.Fatal("audit insertion failure accepted")
		}
		var hash string
		var authVersion int64
		var revoked *time.Time
		var events int
		_ = pool.QueryRow(ctx, `SELECT password_hash FROM identity.admin_password_credentials WHERE admin_id=$1`, adminID).Scan(&hash)
		_ = pool.QueryRow(ctx, `SELECT auth_version FROM identity.admin_accounts WHERE id=$1`, adminID).Scan(&authVersion)
		_ = pool.QueryRow(ctx, `SELECT revoked_at FROM identity.admin_sessions WHERE id=$1`, sessionID).Scan(&revoked)
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`, adminID).Scan(&events)
		if hash != "old-phc" || authVersion != 1 || revoked != nil || events != 0 {
			t.Fatalf("audit failure partially committed hash:%s auth:%d revoked:%v events:%d", hash, authVersion, revoked, events)
		}
	})

	t.Run("single session revoke", func(t *testing.T) {
		adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "audit-revoke-rollback@example.com", "phc")
		actorSession := insertAuthenticationTestSession(t, ctx, pool, adminID, [32]byte{85}, now)
		targetSession := insertAuthenticationTestSession(t, ctx, pool, adminID, [32]byte{86}, now)
		revoked, err := store.RevokeOwnSession(ctx, identityapp.RevokeSessionInput{Actor: authenticationTestActor(adminID, actorSession, "revoke-audit-rollback"), SessionID: targetSession, Now: now})
		if err == nil || revoked {
			t.Fatalf("audit insertion failure = revoked:%v err:%v", revoked, err)
		}
		var revokedAt *time.Time
		var events int
		_ = pool.QueryRow(ctx, `SELECT revoked_at FROM identity.admin_sessions WHERE id=$1`, targetSession).Scan(&revokedAt)
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`, adminID).Scan(&events)
		if revokedAt != nil || events != 0 {
			t.Fatalf("audit failure partially committed revoked:%v events:%d", revokedAt, events)
		}
	})

	t.Run("all sessions revoke", func(t *testing.T) {
		adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "audit-revoke-all-rollback@example.com", "phc")
		actorSession := insertAuthenticationTestSession(t, ctx, pool, adminID, [32]byte{87}, now)
		_ = insertAuthenticationTestSession(t, ctx, pool, adminID, [32]byte{88}, now)
		err := store.RevokeAllOwnSessions(ctx, identityapp.RevokeAllSessionsInput{Actor: authenticationTestActor(adminID, actorSession, "revoke-all-audit-rollback"), Now: now})
		if err == nil {
			t.Fatal("audit insertion failure accepted")
		}
		var active, events int
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_sessions WHERE admin_id=$1 AND revoked_at IS NULL`, adminID).Scan(&active)
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`, adminID).Scan(&events)
		if active != 2 || events != 0 {
			t.Fatalf("audit failure partially committed active:%d events:%d", active, events)
		}
	})
}

func installRejectIdentityAuditTrigger(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `CREATE OR REPLACE FUNCTION identity.reject_authentication_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'reject identity audit'; END $$; CREATE TRIGGER reject_authentication_audit BEFORE INSERT ON platform.audit_log FOR EACH ROW WHEN (NEW.module='identity') EXECUTE FUNCTION identity.reject_authentication_audit()`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS reject_authentication_audit ON platform.audit_log; DROP FUNCTION IF EXISTS identity.reject_authentication_audit()`)
	})
}

func TestAuthenticationConcurrentFailuresLockOnFifthAttempt(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "active@example.com", "phc")
	var wait sync.WaitGroup
	errs := make(chan error, 5)
	for range 5 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			_, err := store.RecordLoginFailure(ctx, identityapp.LoginFailure{AdminID: adminID, EmailNormalized: "active@example.com", Now: now, Metadata: authenticationTestMetadata("concurrent-failure")})
			errs <- err
		}()
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var count int
	var locked time.Time
	if err := pool.QueryRow(ctx, `SELECT failed_login_count,locked_until FROM identity.admin_accounts WHERE id=$1`, adminID).Scan(&count, &locked); err != nil {
		t.Fatal(err)
	}
	if count != 5 || !locked.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("lock state = %d %v", count, locked)
	}
}

func TestAuthenticationApplicationAndPostgresExposeLockedOutcomeWithoutChangingCredentialError(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "lock-outcome@example.com", "stored-phc")
	key, _ := secret.NewKey(1, make([]byte, 32))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &fixedReader{value: 3})
	service, err := identityapp.NewService(store, &lockOutcomeHasher{}, "virtual-phc", codec, func() time.Time { return now }, uuid.New, &fixedReader{value: 4}, []byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatal(err)
	}
	wrong, _ := secret.NewPassword("wrong password value")
	correct, _ := secret.NewPassword("correct password value")
	for attempt := 1; attempt <= 4; attempt++ {
		_, err = service.Login(ctx, identityapp.LoginCommand{Email: "lock-outcome@example.com", Password: wrong, Metadata: authenticationTestMetadata(fmt.Sprintf("lock-%d", attempt))})
		if !domain.IsCode(err, domain.CodeInvalidCredentials) || identityapp.IsAccountLocked(err) {
			t.Fatalf("attempt %d err=%v locked=%v", attempt, err, identityapp.IsAccountLocked(err))
		}
	}
	for _, attempt := range []struct {
		name     string
		password secret.Password
	}{{"fifth-wrong", wrong}, {"sixth-wrong", wrong}, {"locked-correct", correct}} {
		_, err = service.Login(ctx, identityapp.LoginCommand{Email: "lock-outcome@example.com", Password: attempt.password, Metadata: authenticationTestMetadata(attempt.name)})
		if !domain.IsCode(err, domain.CodeInvalidCredentials) || !identityapp.IsAccountLocked(err) {
			t.Fatalf("%s err=%v invalid=%v locked=%v", attempt.name, err, domain.IsCode(err, domain.CodeInvalidCredentials), identityapp.IsAccountLocked(err))
		}
	}
	rows, err := pool.Query(ctx, `SELECT request_id,event_kind,reason_code FROM identity.security_events WHERE target_admin_id=$1`, adminID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type event struct{ kind, reason string }
	events := map[string]event{}
	for rows.Next() {
		var requestID string
		var value event
		if err := rows.Scan(&requestID, &value.kind, &value.reason); err != nil {
			t.Fatal(err)
		}
		events[requestID] = value
	}
	if len(events) != 7 || events["test-fifth-wrong"] != (event{"identity.account.locked", "LOCK_THRESHOLD_REACHED"}) || events["test-sixth-wrong"] != (event{"identity.login", "ACCOUNT_LOCKED"}) || events["test-locked-correct"] != (event{"identity.login", "ACCOUNT_LOCKED"}) {
		t.Fatalf("lock events=%#v", events)
	}
	var sessions int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_sessions WHERE admin_id=$1`, adminID).Scan(&sessions)
	if sessions != 0 {
		t.Fatalf("locked authentication created %d sessions", sessions)
	}
}

func TestAuthenticationSixthSessionEvictsLeastRecentAndRollbackOnEventFailure(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "sessions@example.com", "phc")
	var oldest uuid.UUID
	for i := 0; i < 5; i++ {
		id := uuid.New()
		if i == 0 {
			oldest = id
		}
		created := now.Add(time.Duration(i) * time.Minute)
		digest := [32]byte{byte(i + 10)}
		_, err := pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at) VALUES($1,$2,$3,1,$4,$4,$5,$6)`, id, adminID, digest[:], created, created.Add(30*time.Minute), created.Add(8*time.Hour))
		if err != nil {
			t.Fatal(err)
		}
	}
	newID := uuid.New()
	view, err := store.CommitSuccessfulLogin(ctx, identityapp.CommitLogin{EmailNormalized: "sessions@example.com", AdminID: adminID, ExpectedPasswordHash: "phc", SessionID: newID, TokenDigest: [32]byte{1}, Now: now.Add(10 * time.Minute), IdleExpiresAt: now.Add(40 * time.Minute), AbsoluteExpiresAt: now.Add(8*time.Hour + 10*time.Minute), Metadata: authenticationTestMetadata("session-limit")})
	if err != nil || view.ID != newID {
		t.Fatalf("commit = %#v %v", view, err)
	}
	var revoked bool
	_ = pool.QueryRow(ctx, `SELECT revoked_at IS NOT NULL FROM identity.admin_sessions WHERE id=$1`, oldest).Scan(&revoked)
	if !revoked {
		t.Fatal("oldest session not evicted")
	}

	rollbackAdmin := seedAdmin(t, ctx, pool, domain.AccountActive, "rollback@example.com", "phc")
	_, err = store.CommitSuccessfulLogin(ctx, identityapp.CommitLogin{EmailNormalized: "rollback@example.com", AdminID: rollbackAdmin, ExpectedPasswordHash: "phc", SessionID: uuid.New(), TokenDigest: [32]byte{2}, Now: now, IdleExpiresAt: now.Add(30 * time.Minute), AbsoluteExpiresAt: now.Add(8 * time.Hour), Metadata: identityapp.RequestMetadata{RequestID: string(make([]byte, 201))}})
	if err == nil {
		t.Fatal("invalid event accepted")
	}
	var sessions int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_sessions WHERE admin_id=$1`, rollbackAdmin).Scan(&sessions)
	if sessions != 0 {
		t.Fatalf("rollback sessions=%d", sessions)
	}
}

func TestAuthenticationSessionMetricSnapshotIsGlobalAndTracksRevocation(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	firstAdmin := seedAdmin(t, ctx, pool, domain.AccountActive, "metrics-first@example.com", "phc")
	secondAdmin := seedAdmin(t, ctx, pool, domain.AccountActive, "metrics-second@example.com", "phc")
	ids := []uuid.UUID{uuid.New(), uuid.New(), uuid.New(), uuid.New()}
	for index, fixture := range []struct {
		adminID           uuid.UUID
		idle              time.Time
		issuedAuthVersion int
		revoked           *time.Time
	}{{firstAdmin, now.Add(time.Hour), 1, nil}, {secondAdmin, now.Add(time.Hour), 1, nil}, {secondAdmin, now.Add(-time.Second), 1, nil}, {firstAdmin, now.Add(time.Hour), 2, nil}} {
		digest := [32]byte{byte(index + 80)}
		created := now.Add(-time.Hour)
		lastSeen := now.Add(-time.Minute)
		absolute := now.Add(7 * time.Hour)
		if _, err := pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at,revoked_at,revoked_reason) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,CASE WHEN $9::timestamptz IS NULL THEN NULL ELSE 'test_revoked' END)`, ids[index], fixture.adminID, digest[:], fixture.issuedAuthVersion, created, lastSeen, fixture.idle, absolute, fixture.revoked); err != nil {
			t.Fatal(err)
		}
	}
	active, revoked, err := store.SessionMetricSnapshot(ctx, now)
	if err != nil || active != 2 || revoked != 0 {
		t.Fatalf("initial snapshot active=%d revoked=%d err=%v", active, revoked, err)
	}
	actor := identityapp.AuthenticatedActor{Principal: domain.AdminPrincipal{AdminID: secondAdmin, DisplayName: "Operator", SessionID: ids[1], RoleCodes: []string{"operator"}}, Metadata: authenticationTestMetadata("metric-revoke")}
	if changed, err := store.RevokeOwnSession(ctx, identityapp.RevokeSessionInput{Actor: actor, SessionID: ids[1], Now: now}); err != nil || !changed {
		t.Fatalf("revoke = %v/%v", changed, err)
	}
	active, revoked, err = store.SessionMetricSnapshot(ctx, now)
	if err != nil || active != 1 || revoked != 1 {
		t.Fatalf("revoked snapshot active=%d revoked=%d err=%v", active, revoked, err)
	}
}

func TestAuthenticationResolveUsesCurrentRolesAndIgnoresIllegalOrphans(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "rbac@example.com", "phc")
	sessionID := uuid.New()
	digest := [32]byte{8}
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at) VALUES($1,$2,$3,1,$4,$4,$5,$6)`, sessionID, adminID, digest[:], now, now.Add(30*time.Minute), now.Add(8*time.Hour))
	roleID := uuid.New()
	_, _ = pool.Exec(ctx, `INSERT INTO identity.roles(id,code,display_name,kind,status,protected) VALUES($1,'custom_role','Custom','custom','active',false)`, roleID)
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id) VALUES($1,$2,$1),($1,$3,$1)`, adminID, roleID, uuid.New())
	_, _ = pool.Exec(ctx, `INSERT INTO identity.role_permissions(role_id,permission_code) VALUES($1,'content.poi.read'),($1,'identity.admin.manage'),($1,'orphan.permission')`, roleID)
	resolved, err := store.Resolve(ctx, identityapp.ResolveSessionInput{TokenDigest: digest, Now: now.Add(time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	principal, err := domain.NewAdminPrincipal(resolved.AdminID, resolved.DisplayName, resolved.SessionID, resolved.AuthVersion, resolved.RoleGrants, resolved.Catalog)
	if err != nil {
		t.Fatal(err)
	}
	if !principal.Allows(domain.PermissionPOIRead) || principal.Allows(domain.PermissionAdminManage) {
		t.Fatalf("permissions=%v", principal.Permissions)
	}
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id) VALUES($1,'10000000-0000-4000-8000-000000000001',$1)`, adminID)
	_, _ = pool.Exec(ctx, `INSERT INTO identity.permissions(code,module,description,delegation_policy) VALUES('platform.config.manage','platform','Manage config','system_only')`)
	resolved, err = store.Resolve(ctx, identityapp.ResolveSessionInput{TokenDigest: digest, Now: now.Add(2 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	principal, err = domain.NewAdminPrincipal(resolved.AdminID, resolved.DisplayName, resolved.SessionID, resolved.AuthVersion, resolved.RoleGrants, resolved.Catalog)
	if err != nil || !principal.Allows("platform.config.manage") {
		t.Fatalf("system principal=%#v err=%v", principal, err)
	}
}

func TestAuthenticationPasswordTokenSingleConsumerAndRollback(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountInvited, "invite@example.com", "")
	digest := [32]byte{4}
	tokenID := make([]byte, 32)
	tokenID[0] = 1
	idempotency := [32]byte{5}
	_, err := pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at,issuance_context) VALUES($1,$2,'activation',1,$3,$4,$5,$6,$7,$8)`, uuid.New(), adminID, tokenID, digest[:], idempotency[:], now, now.Add(time.Hour), "test-context")
	if err != nil {
		t.Fatal(err)
	}
	in := identityapp.ConsumePasswordToken{AdminID: adminID, Purpose: domain.TokenActivation, TokenDigest: digest, TokenID: tokenID, KeyVersion: 1, IssuanceContext: "test-context", PasswordHash: "new-phc", Now: now, Metadata: authenticationTestMetadata("activation")}
	errCh := make(chan error, 2)
	go func() { errCh <- store.ConsumePasswordToken(ctx, in) }()
	go func() { errCh <- store.ConsumePasswordToken(ctx, in) }()
	first, second := <-errCh, <-errCh
	if (first == nil) == (second == nil) {
		t.Fatalf("consume errors=%v,%v", first, second)
	}
	var status string
	var credentials int
	_ = pool.QueryRow(ctx, `SELECT status FROM identity.admin_accounts WHERE id=$1`, adminID).Scan(&status)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_password_credentials WHERE admin_id=$1`, adminID).Scan(&credentials)
	if status != "active" || credentials != 1 {
		t.Fatalf("state=%s credentials=%d", status, credentials)
	}
}

func TestAuthenticationPasswordTokenRollsBackWhenSecurityEventFails(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountInvited, "event-rollback@example.com", "")
	digest := [32]byte{6}
	tokenID := make([]byte, 32)
	tokenID[0] = 2
	idempotency := [32]byte{7}
	_, err := pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at,issuance_context)VALUES($1,$2,'activation',1,$3,$4,$5,$6,$7,$8)`, uuid.New(), adminID, tokenID, digest[:], idempotency[:], now, now.Add(time.Hour), "rollback-context")
	if err != nil {
		t.Fatal(err)
	}
	err = store.ConsumePasswordToken(ctx, identityapp.ConsumePasswordToken{AdminID: adminID, Purpose: domain.TokenActivation, TokenDigest: digest, TokenID: tokenID, KeyVersion: 1, IssuanceContext: "rollback-context", PasswordHash: "new-phc", Now: now, Metadata: identityapp.RequestMetadata{RequestID: string(make([]byte, 201))}})
	if err == nil {
		t.Fatal("event failure accepted")
	}
	var status string
	var credentials int
	var used *time.Time
	_ = pool.QueryRow(ctx, `SELECT status FROM identity.admin_accounts WHERE id=$1`, adminID).Scan(&status)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_password_credentials WHERE admin_id=$1`, adminID).Scan(&credentials)
	_ = pool.QueryRow(ctx, `SELECT used_at FROM identity.admin_one_time_tokens WHERE token_digest=$1`, digest[:]).Scan(&used)
	if status != "invited" || credentials != 0 || used != nil {
		t.Fatalf("partial commit status=%s credentials=%d used=%v", status, credentials, used)
	}
}

func TestAuthenticationPasswordResetSingleConsumerRevokesSessionsTokensAndRollsBackEventFailure(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "reset@example.com", "old-phc")
	primary := [32]byte{40}
	other := [32]byte{41}
	primaryID := bytes.Repeat([]byte{3}, 32)
	otherID := bytes.Repeat([]byte{4}, 32)
	for index, item := range []struct {
		digest  [32]byte
		tokenID []byte
	}{{primary, primaryID}, {other, otherID}} {
		idem := [32]byte{byte(50 + index)}
		_, err := pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at,issuance_context)VALUES($1,$2,'password_reset',1,$3,$4,$5,$6,$7,$8)`, uuid.New(), adminID, item.tokenID, item.digest[:], idem[:], now, now.Add(time.Hour), "reset-context")
		if err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		digest := [32]byte{byte(60 + i)}
		_, err := pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at)VALUES($1,$2,$3,1,$4,$4,$5,$6)`, uuid.New(), adminID, digest[:], now, now.Add(30*time.Minute), now.Add(8*time.Hour))
		if err != nil {
			t.Fatal(err)
		}
	}
	in := identityapp.ConsumePasswordToken{AdminID: adminID, Purpose: domain.TokenPasswordReset, TokenDigest: primary, TokenID: primaryID, KeyVersion: 1, IssuanceContext: "reset-context", PasswordHash: "new-phc", Now: now, Metadata: authenticationTestMetadata("reset")}
	errs := make(chan error, 2)
	go func() { errs <- store.ConsumePasswordToken(ctx, in) }()
	go func() { errs <- store.ConsumePasswordToken(ctx, in) }()
	first, second := <-errs, <-errs
	if (first == nil) == (second == nil) {
		t.Fatalf("reset errors=%v,%v", first, second)
	}
	var hash string
	var authVersion int64
	var activeSessions, activeOther int
	_ = pool.QueryRow(ctx, `SELECT password_hash FROM identity.admin_password_credentials WHERE admin_id=$1`, adminID).Scan(&hash)
	_ = pool.QueryRow(ctx, `SELECT auth_version FROM identity.admin_accounts WHERE id=$1`, adminID).Scan(&authVersion)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_sessions WHERE admin_id=$1 AND revoked_at IS NULL`, adminID).Scan(&activeSessions)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_one_time_tokens WHERE token_digest=$1 AND used_at IS NULL AND revoked_at IS NULL`, other[:]).Scan(&activeOther)
	if hash != "new-phc" || authVersion != 2 || activeSessions != 0 || activeOther != 0 {
		t.Fatalf("reset state hash=%s auth=%d sessions=%d other=%d", hash, authVersion, activeSessions, activeOther)
	}

	rollbackID := seedAdmin(t, ctx, pool, domain.AccountActive, "reset-rollback@example.com", "old-phc")
	rollbackDigest := [32]byte{70}
	rollbackTokenID := bytes.Repeat([]byte{7}, 32)
	idem := [32]byte{71}
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at,issuance_context)VALUES($1,$2,'password_reset',1,$3,$4,$5,$6,$7,$8)`, uuid.New(), rollbackID, rollbackTokenID, rollbackDigest[:], idem[:], now, now.Add(time.Hour), "reset-rollback-context")
	sessionDigest := [32]byte{72}
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at)VALUES($1,$2,$3,1,$4,$4,$5,$6)`, uuid.New(), rollbackID, sessionDigest[:], now, now.Add(30*time.Minute), now.Add(8*time.Hour))
	err := store.ConsumePasswordToken(ctx, identityapp.ConsumePasswordToken{AdminID: rollbackID, Purpose: domain.TokenPasswordReset, TokenDigest: rollbackDigest, TokenID: rollbackTokenID, KeyVersion: 1, IssuanceContext: "reset-rollback-context", PasswordHash: "changed-phc", Now: now, Metadata: identityapp.RequestMetadata{RequestID: string(make([]byte, 201))}})
	if err == nil {
		t.Fatal("reset event failure accepted")
	}
	var rollbackHash string
	var rollbackAuth int64
	var sessionRevoked bool
	var used *time.Time
	_ = pool.QueryRow(ctx, `SELECT password_hash FROM identity.admin_password_credentials WHERE admin_id=$1`, rollbackID).Scan(&rollbackHash)
	_ = pool.QueryRow(ctx, `SELECT auth_version FROM identity.admin_accounts WHERE id=$1`, rollbackID).Scan(&rollbackAuth)
	_ = pool.QueryRow(ctx, `SELECT revoked_at IS NOT NULL FROM identity.admin_sessions WHERE admin_id=$1`, rollbackID).Scan(&sessionRevoked)
	_ = pool.QueryRow(ctx, `SELECT used_at FROM identity.admin_one_time_tokens WHERE token_digest=$1`, rollbackDigest[:]).Scan(&used)
	if rollbackHash != "old-phc" || rollbackAuth != 1 || sessionRevoked || used != nil {
		t.Fatalf("reset rollback hash=%s auth=%d revoked=%v used=%v", rollbackHash, rollbackAuth, sessionRevoked, used)
	}
}

func TestAuthenticationSessionExpiryVersionAndTouchSuppression(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "touch@example.com", "phc")
	sessionID := uuid.New()
	digest := [32]byte{9}
	_, err := pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at) VALUES($1,$2,$3,1,$4,$4,$5,$6)`, sessionID, adminID, digest[:], now, now.Add(30*time.Minute), now.Add(8*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Resolve(ctx, identityapp.ResolveSessionInput{TokenDigest: digest, Now: now.Add(4 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	var lastSeen time.Time
	_ = pool.QueryRow(ctx, `SELECT last_seen_at FROM identity.admin_sessions WHERE id=$1`, sessionID).Scan(&lastSeen)
	if !lastSeen.Equal(now) {
		t.Fatalf("unrequested touch wrote last_seen=%v", lastSeen)
	}
	resolved, err := store.Resolve(ctx, identityapp.ResolveSessionInput{TokenDigest: digest, Now: now.Add(5 * time.Minute), Touch: true})
	if err != nil {
		t.Fatal(err)
	}
	if !resolved.LastSeenAt.Equal(now.Add(5 * time.Minute)) {
		t.Fatalf("touch=%v", resolved.LastSeenAt)
	}
	_, _ = pool.Exec(ctx, `UPDATE identity.admin_accounts SET auth_version=2 WHERE id=$1`, adminID)
	views, err := store.ListOwnSessions(ctx, adminID, now.Add(6*time.Minute))
	if err != nil || len(views) != 0 {
		t.Fatalf("stale auth-version list=%v err=%v", views, err)
	}
	if _, err := store.Resolve(ctx, identityapp.ResolveSessionInput{TokenDigest: digest, Now: now.Add(6 * time.Minute)}); !domain.IsCode(err, domain.CodeSessionInvalid) {
		t.Fatalf("auth version err=%v", err)
	}
	_, _ = pool.Exec(ctx, `UPDATE identity.admin_accounts SET auth_version=1 WHERE id=$1; UPDATE identity.admin_sessions SET revoked_at=$2,revoked_reason='test' WHERE id=$3`, adminID, now.Add(7*time.Minute), sessionID)
	if _, err := store.Resolve(ctx, identityapp.ResolveSessionInput{TokenDigest: digest, Now: now.Add(8 * time.Minute)}); !domain.IsCode(err, domain.CodeSessionInvalid) {
		t.Fatalf("revoked err=%v", err)
	}
}

func TestAuthenticationResolveAndListRejectIdleAndAbsoluteExpiry(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "expiry@example.com", "phc")
	for index, absoluteExpired := range []bool{false, true} {
		id := uuid.New()
		digest := [32]byte{byte(30 + index)}
		created := now.Add(-9 * time.Hour)
		lastSeen := now.Add(-time.Hour)
		idle := now.Add(time.Hour)
		absolute := now.Add(time.Hour)
		if absoluteExpired {
			idle = now.Add(20 * time.Minute)
			absolute = now.Add(-time.Second)
		} else {
			created = now.Add(-time.Hour)
			lastSeen = now.Add(-31 * time.Minute)
			idle = now.Add(-time.Second)
			absolute = now.Add(7 * time.Hour)
		}
		if absoluteExpired && (!idle.After(now) || !absolute.Before(now)) {
			t.Fatalf("absolute-expiry fixture is not isolated: idle=%v absolute=%v now=%v", idle, absolute, now)
		}
		if !absoluteExpired && (!idle.Before(now) || !absolute.After(now)) {
			t.Fatalf("idle-expiry fixture is not isolated: idle=%v absolute=%v now=%v", idle, absolute, now)
		}
		if absoluteExpired {
			// The production schema correctly enforces idle_expires_at <= absolute_expires_at,
			// so an independently absolute-expired row can only represent corruption. Drop the
			// row-local check in this disposable database to prove reads still fail closed.
			if _, err := pool.Exec(ctx, `ALTER TABLE identity.admin_sessions DROP CONSTRAINT admin_sessions_check3`); err != nil {
				t.Fatalf("prepare isolated absolute-expiry corruption fixture: %v", err)
			}
		}
		_, err := pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at)VALUES($1,$2,$3,1,$4,$5,$6,$7)`, id, adminID, digest[:], created, lastSeen, idle, absolute)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Resolve(ctx, identityapp.ResolveSessionInput{TokenDigest: digest, Now: now}); !domain.IsCode(err, domain.CodeSessionInvalid) {
			t.Fatalf("expiry %d resolve err=%v", index, err)
		}
	}
	views, err := store.ListOwnSessions(ctx, adminID, now)
	if err != nil || len(views) != 0 {
		t.Fatalf("expired list=%v err=%v", views, err)
	}
}

func TestAuthenticationMissingAndMalformedCredentialUseVirtualPath(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "damaged@example.com", "")
	observer := &pgObserver{}
	hasher := &pgFakeHasher{}
	key, _ := secret.NewKey(1, make([]byte, 32))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &fixedReader{value: 8})
	service, err := identityapp.NewService(store, hasher, "virtual-phc", codec, func() time.Time { return now }, uuid.New, &fixedReader{value: 9}, []byte("01234567890123456789012345678901"), observer)
	if err != nil {
		t.Fatal(err)
	}
	passwordValue, _ := secret.NewPassword("wrong password value")
	for _, hash := range []string{"", "malformed-phc"} {
		if hash != "" {
			_, err = pool.Exec(ctx, `INSERT INTO identity.admin_password_credentials(id,admin_id,password_hash,password_changed_at)VALUES($1,$2,$3,now())`, uuid.New(), adminID, hash)
			if err != nil {
				t.Fatal(err)
			}
		}
		hasher.hashes = nil
		_, err = service.Login(ctx, identityapp.LoginCommand{Email: "damaged@example.com", Password: passwordValue, Metadata: authenticationTestMetadata("damaged-login")})
		if !domain.IsCode(err, domain.CodeInvalidCredentials) || len(hasher.hashes) != 1 || hasher.hashes[0] != "virtual-phc" {
			t.Fatalf("hash %q err=%v verified=%v", hash, err, hasher.hashes)
		}
		if hash == "" {
			_, _ = pool.Exec(ctx, `DELETE FROM identity.security_events; DELETE FROM identity.admin_password_credentials WHERE admin_id=$1`, adminID)
		}
	}
	if len(observer.codes) != 2 {
		t.Fatalf("observer=%v", observer.codes)
	}
}

type pgFakeHasher struct{ hashes []string }

func (h *pgFakeHasher) Verify(_ string, hash string) (bool, bool, error) {
	h.hashes = append(h.hashes, hash)
	return false, false, nil
}
func (*pgFakeHasher) Hash(string) (string, error) { return "", nil }
func (*pgFakeHasher) ValidHash(encoded string) bool {
	return encoded != "" && encoded != "malformed-phc"
}

type lockOutcomeHasher struct{}

func (*lockOutcomeHasher) Verify(value, encoded string) (bool, bool, error) {
	return value == "correct password value" && encoded == "stored-phc", false, nil
}
func (*lockOutcomeHasher) Hash(string) (string, error)   { return "stored-phc", nil }
func (*lockOutcomeHasher) ValidHash(encoded string) bool { return encoded == "stored-phc" }

type pgObserver struct{ codes []identityapp.UnexpectedCode }

func (o *pgObserver) ObserveUnexpected(_ context.Context, code identityapp.UnexpectedCode) {
	o.codes = append(o.codes, code)
}

type fixedReader struct{ value byte }

func (r *fixedReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = r.value
	}
	return len(p), nil
}

func seedAdmin(t testing.TB, ctx context.Context, pool *pgxpool.Pool, status domain.AccountStatus, email, hash string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	activated := any(nil)
	_, err := pool.Exec(ctx, `INSERT INTO identity.admin_accounts(id,email,email_normalized,display_name,locale,note,status,activated_at)VALUES($1,$2,$2,'Operator','zh-CN','',$3,$4)`, id, email, string(status), activated)
	if err != nil {
		t.Fatal(err)
	}
	if hash != "" {
		_, err = pool.Exec(ctx, `INSERT INTO identity.admin_password_credentials(id,admin_id,password_hash,password_changed_at)VALUES($1,$2,$3,now())`, uuid.New(), id, hash)
		if err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func authenticationTestMetadata(operation string) identityapp.RequestMetadata {
	return identityapp.RequestMetadata{RequestID: "test-" + operation, ClientIP: netip.MustParseAddr("192.0.2.10"), UserAgent: "identity-postgres-test"}
}

func authenticationTestActor(adminID, sessionID uuid.UUID, operation string) identityapp.AuthenticatedActor {
	return identityapp.AuthenticatedActor{Principal: domain.AdminPrincipal{AdminID: adminID, DisplayName: "Operator", SessionID: sessionID, AuthVersion: 1, RoleCodes: []string{"operator"}}, Metadata: authenticationTestMetadata(operation)}
}

func insertAuthenticationTestSession(t testing.TB, ctx context.Context, pool *pgxpool.Pool, adminID uuid.UUID, digest [32]byte, now time.Time) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at)VALUES($1,$2,$3,1,$4,$4,$5,$6)`, id, adminID, digest[:], now, now.Add(30*time.Minute), now.Add(8*time.Hour)); err != nil {
		t.Fatal(err)
	}
	return id
}

func identityTestPool(t testing.TB, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	container, err := tcpostgres.Run(ctx, "postgis/postgis:16-3.4", tcpostgres.WithDatabase("travel_china"), tcpostgres.WithUsername("travel"), tcpostgres.WithPassword("travel"), tcpostgres.BasicWaitStrategies())
	if err != nil {
		t.Fatal(err)
	}
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	_ = goose.SetDialect("postgres")
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../../../.."))
	if err := goose.UpContext(ctx, db, filepath.Join(root, "db/migrations")); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(); _ = db.Close(); _ = container.Terminate(context.Background()) })
	return pool
}
