package postgres

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/google/uuid"
)

func TestAdministrationCreateAdminDurableReplayAndMismatch(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "actor@example.com", "phc")
	input := identityapp.CreateAdminInput{Actor: actorID, ActorName: "Actor", ActorSessionID: uuid.New(), ActorRoleCodes: []string{"system_administrator"}, AdminID: uuid.New(), Email: "new@example.com", EmailNormalized: "new@example.com", DisplayName: "New", RoleIDs: []uuid.UUID{uuid.MustParse("10000000-0000-4000-8000-000000000002")}, Token: identityapp.IssuedToken{TokenID: bytesOf(11), KeyVersion: 1, Purpose: domain.TokenActivation, Context: "safe-context", ExpiresAt: now.Add(30 * time.Minute)}, TokenDigest: sha256.Sum256([]byte("bearer")), IdempotencyDigest: sha256.Sum256([]byte("idem")), RequestDigest: sha256.Sum256([]byte("request")), Now: now, Metadata: identityapp.RequestMetadata{RequestID: "request-1"}}
	first, err := store.CreateAdmin(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateAdmin(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if first.Admin.ID != second.Admin.ID || string(first.Token.TokenID) != string(second.Token.TokenID) {
		t.Fatalf("replay first=%#v second=%#v", first, second)
	}
	var admins, tokens, events, audits int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_accounts WHERE email_normalized='new@example.com'`).Scan(&admins)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_one_time_tokens WHERE admin_id=$1`, input.AdminID).Scan(&tokens)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`, input.AdminID).Scan(&events)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log WHERE object_id=$1`, input.AdminID).Scan(&audits)
	if admins != 1 || tokens != 1 || events != 1 || audits != 1 {
		t.Fatalf("side effects admins=%d tokens=%d events=%d audits=%d", admins, tokens, events, audits)
	}
	input.RequestDigest = sha256.Sum256([]byte("different"))
	if _, err := store.CreateAdmin(ctx, input); !domain.IsCode(err, domain.CodeVersionConflict) {
		t.Fatalf("mismatch err=%v", err)
	}
}

func TestAdministrationConcurrentDisablePreservesLastSystemAdministrator(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	roleID := uuid.MustParse("10000000-0000-4000-8000-000000000001")
	first := seedAdmin(t, ctx, pool, domain.AccountActive, "first-root@example.com", "phc")
	second := seedAdmin(t, ctx, pool, domain.AccountActive, "second-root@example.com", "phc")
	now := time.Now().UTC().Add(time.Second).Truncate(time.Microsecond)
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id)VALUES($1,$3,$1),($2,$3,$2)`, first, second, roleID)
	errs := make(chan error, 2)
	for i, id := range []uuid.UUID{first, second} {
		go func(i int, id uuid.UUID) {
			_, err := store.MutateAdmin(ctx, identityapp.AdminMutationInput{Actor: identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: id, DisplayName: "Root", SessionID: uuid.New(), RoleCodes: []string{"system_administrator"}}, Metadata: identityapp.RequestMetadata{RequestID: "disable-concurrent"}}, Operation: identityapp.AdminDisable, AdminID: id, ExpectedVersion: 1, IdempotencyDigest: sha256.Sum256([]byte{byte(i + 1)}), RequestDigest: sha256.Sum256([]byte{byte(i + 3)}), Now: now})
			errs <- err
		}(i, id)
	}
	e1, e2 := <-errs, <-errs
	if (e1 == nil) == (e2 == nil) {
		t.Fatalf("errors=%v,%v", e1, e2)
	}
	if !(domain.IsCode(e1, domain.CodeLastSystemAdminRequired) || domain.IsCode(e2, domain.CodeLastSystemAdminRequired)) {
		t.Fatalf("missing final-holder error: %v,%v", e1, e2)
	}
	var holders int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_accounts a JOIN identity.admin_role_assignments ar ON ar.admin_id=a.id JOIN identity.roles r ON r.id=ar.role_id WHERE a.status='active' AND r.kind='system_administrator' AND r.status='active'`).Scan(&holders)
	if holders != 1 {
		t.Fatalf("holders=%d", holders)
	}
}

func TestAdministrationCreateRollsBackAllEffectsWhenAuditFails(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "rollback-actor@example.com", "phc")
	now := time.Now().UTC().Add(time.Second).Truncate(time.Microsecond)
	adminID := uuid.New()
	input := identityapp.CreateAdminInput{Actor: actorID, ActorName: "Actor", ActorSessionID: uuid.New(), ActorRoleCodes: []string{"system_administrator"}, AdminID: adminID, Email: "rollback-target@example.com", EmailNormalized: "rollback-target@example.com", DisplayName: "Target", RoleIDs: []uuid.UUID{uuid.MustParse("10000000-0000-4000-8000-000000000002")}, Token: identityapp.IssuedToken{TokenID: bytesOf(31), KeyVersion: 1, Purpose: domain.TokenActivation, Context: "rollback-context", ExpiresAt: now.Add(30 * time.Minute)}, TokenDigest: sha256.Sum256([]byte("rollback-bearer")), IdempotencyDigest: sha256.Sum256([]byte("rollback-idem")), RequestDigest: sha256.Sum256([]byte("rollback-request")), Now: now, Metadata: identityapp.RequestMetadata{RequestID: string(make([]byte, 201))}}
	if _, err := store.CreateAdmin(ctx, input); err == nil {
		t.Fatal("invalid audit metadata accepted")
	}
	for _, query := range []string{`SELECT count(*) FROM identity.admin_accounts WHERE id=$1`, `SELECT count(*) FROM identity.admin_role_assignments WHERE admin_id=$1`, `SELECT count(*) FROM identity.admin_one_time_tokens WHERE admin_id=$1`, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`} {
		var count int
		if err := pool.QueryRow(ctx, query, adminID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("partial side effect query=%s count=%d", query, count)
		}
	}
	var idempotency int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM identity.management_idempotency WHERE actor_admin_id=$1`, actorID).Scan(&idempotency); err != nil || idempotency != 0 {
		t.Fatalf("idempotency=%d err=%v", idempotency, err)
	}
}

func bytesOf(value byte) []byte {
	out := make([]byte, 32)
	for i := range out {
		out[i] = value
	}
	return out
}
