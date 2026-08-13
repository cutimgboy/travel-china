package postgres

import (
	"context"
	"testing"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/google/uuid"
)

func TestBootstrapConcurrentExactlyOne(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func(i int) {
			_, err := store.Bootstrap(ctx, identityapp.BootstrapInput{AdminID: uuid.New(), CredentialID: uuid.New(), Email: "root@example.com", EmailNormalized: "root@example.com", DisplayName: "Root", PasswordHash: "safe-phc", Now: now, Metadata: identityapp.RequestMetadata{RequestID: "bootstrap"}})
			errs <- err
		}(i)
	}
	e1, e2 := <-errs, <-errs
	if (e1 == nil) == (e2 == nil) {
		t.Fatalf("bootstrap errors=%v,%v", e1, e2)
	}
	var accounts, credentials, assignments, events, audits int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_accounts`).Scan(&accounts)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_password_credentials`).Scan(&credentials)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_role_assignments`).Scan(&assignments)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE event_kind='identity.bootstrap'`).Scan(&events)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log WHERE action='identity.bootstrap'`).Scan(&audits)
	if accounts != 1 || credentials != 1 || assignments != 1 || events != 1 || audits != 1 {
		t.Fatalf("effects=%d,%d,%d,%d,%d", accounts, credentials, assignments, events, audits)
	}
}
