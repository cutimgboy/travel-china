package postgres

import (
	"context"
	"database/sql"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestAuthenticationConcurrentFailuresLockOnFifthAttempt(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Date(2026, 8, 12, 11, 0, 0, 0, time.UTC)
	adminID := seedAdmin(t, ctx, pool, domain.AccountActive, "active@example.com", "phc")
	var wait sync.WaitGroup
	errs := make(chan error, 5)
	for range 5 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			errs <- store.RecordLoginFailure(ctx, identityapp.LoginFailure{AdminID: adminID, EmailNormalized: "active@example.com", Now: now, Reason: "INVALID_CREDENTIALS"})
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

func TestAuthenticationSixthSessionEvictsLeastRecentAndRollbackOnEventFailure(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Date(2026, 8, 12, 11, 0, 0, 0, time.UTC)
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
	view, err := store.CommitSuccessfulLogin(ctx, identityapp.CommitLogin{EmailNormalized: "sessions@example.com", AdminID: adminID, ExpectedPasswordHash: "phc", SessionID: newID, TokenDigest: [32]byte{1}, Now: now.Add(10 * time.Minute), IdleExpiresAt: now.Add(40 * time.Minute), AbsoluteExpiresAt: now.Add(8*time.Hour + 10*time.Minute)})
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

func TestAuthenticationResolveUsesCurrentRolesAndIgnoresIllegalOrphans(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Date(2026, 8, 12, 11, 0, 0, 0, time.UTC)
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
	now := time.Date(2026, 8, 12, 11, 0, 0, 0, time.UTC)
	adminID := seedAdmin(t, ctx, pool, domain.AccountInvited, "invite@example.com", "")
	digest := [32]byte{4}
	tokenID := make([]byte, 32)
	tokenID[0] = 1
	idempotency := [32]byte{5}
	_, err := pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at) VALUES($1,$2,'activation',1,$3,$4,$5,$6,$7)`, uuid.New(), adminID, tokenID, digest[:], idempotency[:], now, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	in := identityapp.ConsumePasswordToken{AdminID: adminID, Purpose: domain.TokenActivation, TokenDigest: digest, TokenID: tokenID, KeyVersion: 1, PasswordHash: "new-phc", Now: now}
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
	now := time.Date(2026, 8, 12, 11, 0, 0, 0, time.UTC)
	adminID := seedAdmin(t, ctx, pool, domain.AccountInvited, "event-rollback@example.com", "")
	digest := [32]byte{6}
	tokenID := make([]byte, 32)
	tokenID[0] = 2
	idempotency := [32]byte{7}
	_, err := pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at)VALUES($1,$2,'activation',1,$3,$4,$5,$6,$7)`, uuid.New(), adminID, tokenID, digest[:], idempotency[:], now, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	err = store.ConsumePasswordToken(ctx, identityapp.ConsumePasswordToken{AdminID: adminID, Purpose: domain.TokenActivation, TokenDigest: digest, TokenID: tokenID, KeyVersion: 1, PasswordHash: "new-phc", Now: now, Metadata: identityapp.RequestMetadata{RequestID: string(make([]byte, 201))}})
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

func TestAuthenticationSessionExpiryVersionAndTouchSuppression(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Date(2026, 8, 12, 11, 0, 0, 0, time.UTC)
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
	if _, err := store.Resolve(ctx, identityapp.ResolveSessionInput{TokenDigest: digest, Now: now.Add(6 * time.Minute)}); !domain.IsCode(err, domain.CodeSessionInvalid) {
		t.Fatalf("auth version err=%v", err)
	}
	_, _ = pool.Exec(ctx, `UPDATE identity.admin_accounts SET auth_version=1 WHERE id=$1; UPDATE identity.admin_sessions SET revoked_at=$2,revoked_reason='test' WHERE id=$3`, adminID, now.Add(7*time.Minute), sessionID)
	if _, err := store.Resolve(ctx, identityapp.ResolveSessionInput{TokenDigest: digest, Now: now.Add(8 * time.Minute)}); !domain.IsCode(err, domain.CodeSessionInvalid) {
		t.Fatalf("revoked err=%v", err)
	}
}

func seedAdmin(t testing.TB, ctx context.Context, pool *pgxpool.Pool, status domain.AccountStatus, email, hash string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	activated := any(nil)
	_, err := pool.Exec(ctx, `INSERT INTO identity.admin_accounts(id,email,email_normalized,display_name,status,activated_at)VALUES($1,$2,$2,'Operator',$3,$4)`, id, email, string(status), activated)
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
