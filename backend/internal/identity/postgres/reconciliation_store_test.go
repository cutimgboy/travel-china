package postgres

import (
	"context"
	"testing"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/google/uuid"
)

func TestReconciliationFindingsAreReportOnly(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	orphan := uuid.New()
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at)VALUES($1,$2,$3,1,now(),now(),now()+interval '30 minute',now()+interval '8 hour')`, uuid.New(), orphan, bytesOf(21))
	seedAdmin(t, ctx, pool, domain.AccountActive, "no-credential@example.com", "")
	counts, err := store.FindingCounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if counts[identityapp.FindingOrphanSession] != 1 || counts[identityapp.FindingActiveWithoutCredential] != 1 {
		t.Fatalf("counts=%#v", counts)
	}
	var sessions int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_sessions WHERE admin_id=$1`, orphan).Scan(&sessions)
	if sessions != 1 {
		t.Fatal("reconciliation repaired data")
	}
}
