package postgres

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	identityobservability "github.com/cutimgboy/travel-china/backend/internal/identity/observability"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
)

func TestSessionMetricCollectorScrapesImmediatelyAfterBypassMutations(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
	registry := prometheus.NewRegistry()
	collector, err := identityobservability.NewSessionCollector(store, func() time.Time { return now }, 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(collector); err != nil {
		t.Fatal(err)
	}

	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "metrics-actor@example.com", "phc")
	resetID := seedAdmin(t, ctx, pool, domain.AccountActive, "metrics-reset@example.com", "phc")
	disableID := seedAdmin(t, ctx, pool, domain.AccountActive, "metrics-disable@example.com", "phc")
	roleID := uuid.New()
	roleAdminID := seedAdmin(t, ctx, pool, domain.AccountActive, "metrics-role@example.com", "phc")
	if _, err := pool.Exec(ctx, `INSERT INTO identity.roles(id,code,display_name,kind,status,protected,version)VALUES($1,'metrics_role','Metrics Role','custom','active',false,1)`, roleID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id)VALUES($1,$2,$3)`, roleAdminID, roleID, actorID); err != nil {
		t.Fatal(err)
	}
	for index, adminID := range []uuid.UUID{resetID, disableID, roleAdminID} {
		digest := sha256.Sum256([]byte{byte(index + 1)})
		if _, err := pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at)VALUES($1,$2,$3,1,$4,$4,$5,$6)`, uuid.New(), adminID, digest[:], now.Add(-time.Minute), now.Add(time.Hour), now.Add(2*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	expiredID := seedAdmin(t, ctx, pool, domain.AccountActive, "metrics-expired@example.com", "phc")
	expiredDigest := sha256.Sum256([]byte("expired"))
	if _, err := pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at)VALUES($1,$2,$3,1,$4,$4,$5,$6)`, uuid.New(), expiredID, expiredDigest[:], now.Add(-2*time.Hour), now.Add(-time.Second), now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	assertSessionCollectorSnapshot(t, registry, 3, 0)

	resetDigest := sha256.Sum256([]byte("reset-token"))
	resetTokenID := sha256.Sum256([]byte("reset-token-id"))
	resetIdempotency := sha256.Sum256([]byte("reset-idempotency"))
	if _, err := pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at,issuance_context)VALUES($1,$2,'password_reset',1,$3,$4,$5,$6,$7,'metrics-reset')`, uuid.New(), resetID, resetTokenID[:], resetDigest[:], resetIdempotency[:], now.Add(-time.Minute), now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := store.ConsumePasswordToken(ctx, identityapp.ConsumePasswordToken{AdminID: resetID, Purpose: domain.TokenPasswordReset, TokenDigest: resetDigest, TokenID: resetTokenID[:], KeyVersion: 1, IssuanceContext: "metrics-reset", PasswordHash: "new-phc", Now: now, Metadata: authenticationTestMetadata("metrics-reset")}); err != nil {
		t.Fatal(err)
	}
	assertSessionCollectorSnapshot(t, registry, 2, 1)

	actor := identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: actorID, DisplayName: "Actor", SessionID: uuid.New(), RoleCodes: []string{"system_administrator"}}, Metadata: identityapp.RequestMetadata{RequestID: "metrics-bypass"}}
	if _, err := store.MutateAdmin(ctx, identityapp.AdminMutationInput{Actor: actor, Operation: identityapp.AdminDisable, AdminID: disableID, ExpectedVersion: 1, IdempotencyDigest: sha256.Sum256([]byte("disable-idem")), RequestDigest: sha256.Sum256([]byte("disable-request")), Now: now}); err != nil {
		t.Fatal(err)
	}
	assertSessionCollectorSnapshot(t, registry, 1, 2)

	if _, err := store.MutateRole(ctx, identityapp.RoleMutationInput{Actor: actor, Operation: identityapp.RoleReplacePermissions, RoleID: roleID, ExpectedVersion: 1, PermissionCodes: []domain.PermissionCode{domain.PermissionPOIRead}, IdempotencyDigest: sha256.Sum256([]byte("role-idem")), RequestDigest: sha256.Sum256([]byte("role-request")), Now: now}); err != nil {
		t.Fatal(err)
	}
	assertSessionCollectorSnapshot(t, registry, 0, 3)
}

func assertSessionCollectorSnapshot(t *testing.T, registry *prometheus.Registry, wantActive, wantRevoked float64) {
	t.Helper()
	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]float64{"active": wantActive, "revoked": wantRevoked}
	seen := map[string]float64{}
	for _, family := range families {
		if family.GetName() != "travel_china_identity_sessions" {
			continue
		}
		for _, metric := range family.Metric {
			for _, label := range metric.Label {
				if label.GetName() == "state" {
					seen[label.GetValue()] = metric.GetGauge().GetValue()
				}
			}
		}
	}
	for state, want := range wanted {
		if got, ok := seen[state]; !ok || got != want {
			t.Fatalf("Session metric %s=%v present=%t, want %v; all=%v", state, got, ok, want, seen)
		}
	}
	if len(seen) != len(wanted) {
		t.Fatalf("Session metric labels=%v, want fixed %v", seen, wanted)
	}
}
