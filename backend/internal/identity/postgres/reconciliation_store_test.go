package postgres

import (
	"context"
	"fmt"
	"testing"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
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

func TestReconciliationReportsEveryIdentityReferenceFamilyWithoutRepair(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	validAdmin := seedAdmin(t, ctx, pool, domain.AccountActive, "reference-owner@example.com", "phc")
	validRole := insertReconciliationRole(t, ctx, pool, "reference_owner", nil)
	orphan := func() uuid.UUID { return uuid.New() }

	for index, column := range []string{"created_by_id", "activated_by_id", "disabled_by_id", "anonymized_by_id", "updated_by_id"} {
		_, err := pool.Exec(ctx, fmt.Sprintf(`INSERT INTO identity.admin_accounts(id,email,email_normalized,display_name,locale,note,status,%s) VALUES($1,$2,$2,'Reference fixture','zh-CN','','invited',$3)`, column), uuid.New(), fmt.Sprintf("account-reference-%d@example.com", index), orphan())
		if err != nil {
			t.Fatalf("insert admin account %s reference: %v", column, err)
		}
	}
	for index, column := range []string{"created_by_id", "updated_by_id", "disabled_by_id"} {
		insertReconciliationRole(t, ctx, pool, fmt.Sprintf("role_actor_%d", index), map[string]uuid.UUID{column: orphan()})
	}

	orphanRole := orphan()
	permissionRole := insertReconciliationRole(t, ctx, pool, "orphan_permission", nil)
	grantRole := insertReconciliationRole(t, ctx, pool, "orphan_grant_actor", nil)
	_, _ = pool.Exec(ctx, `INSERT INTO identity.role_permissions(role_id,permission_code) VALUES($1,'content.poi.read')`, orphanRole)
	_, _ = pool.Exec(ctx, `INSERT INTO identity.role_permissions(role_id,permission_code) VALUES($1,'missing.permission.code')`, permissionRole)
	_, _ = pool.Exec(ctx, `INSERT INTO identity.role_permissions(role_id,permission_code,granted_by_id) VALUES($1,'content.poi.read',$2)`, grantRole, orphan())

	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id) VALUES($1,$2,$3)`, orphan(), validRole, validAdmin)
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id) VALUES($1,$2,$3)`, validAdmin, orphan(), validAdmin)
	assignmentAdmin := seedAdmin(t, ctx, pool, domain.AccountActive, "assignment-actor@example.com", "phc")
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id) VALUES($1,$2,$3)`, assignmentAdmin, validRole, orphan())

	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_password_credentials(id,admin_id,password_hash,password_changed_at,created_at,updated_at) VALUES($1,$2,'phc',now(),now(),now())`, uuid.New(), orphan())
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at) VALUES($1,$2,$3,1,now(),now(),now()+interval '30 minutes',now()+interval '8 hours')`, uuid.New(), orphan(), bytesOf(101))
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at,revoked_at,revoked_reason,revoked_by_id) VALUES($1,$2,$3,1,now()-interval '1 minute',now()-interval '1 minute',now()+interval '29 minutes',now()+interval '8 hours',now(),'review fixture',$4)`, uuid.New(), validAdmin, bytesOf(102), orphan())
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at) VALUES($1,$2,'activation',1,$3,$4,$5,now(),now()+interval '1 hour')`, uuid.New(), orphan(), bytesOf(103), bytesOf(104), bytesOf(105))
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_by_id,issued_at,expires_at,issuance_context) VALUES($1,$2,'password_reset',1,$3,$4,$5,$6,now(),now()+interval '1 hour','fixture')`, uuid.New(), validAdmin, bytesOf(106), bytesOf(107), bytesOf(108), orphan())

	_, _ = pool.Exec(ctx, `INSERT INTO identity.security_events(id,event_kind,result,target_admin_id) VALUES($1,'reference.target','succeeded',$2)`, uuid.New(), orphan())
	_, _ = pool.Exec(ctx, `INSERT INTO identity.security_events(id,event_kind,result,actor_admin_id) VALUES($1,'reference.actor','succeeded',$2)`, uuid.New(), orphan())
	_, _ = pool.Exec(ctx, `INSERT INTO identity.security_events(id,event_kind,result,session_id) VALUES($1,'reference.session','succeeded',$2)`, uuid.New(), orphan())

	_, _ = pool.Exec(ctx, `INSERT INTO identity.management_idempotency(actor_admin_id,operation,key_digest,request_digest,response_kind,response_snapshot) VALUES($1,'reference.actor',$2,$3,'admin','{}')`, orphan(), bytesOf(109), bytesOf(110))
	_, _ = pool.Exec(ctx, `INSERT INTO identity.management_idempotency(actor_admin_id,operation,key_digest,request_digest,response_kind,response_snapshot,token_id,token_key_version,token_purpose,token_context,token_expires_at) VALUES($1,'reference.token',$2,$3,'token','{}',$4,1,'activation','fixture',now()+interval '1 hour')`, validAdmin, bytesOf(111), bytesOf(112), bytesOf(113))
	for index, selectMetadata := range []string{
		`token_id,key_version,purpose,issuance_context,expires_at`,
		`token_id,key_version,'activation',issuance_context,expires_at`,
		`token_id,key_version+1,purpose,issuance_context,expires_at`,
		`token_id,key_version,purpose,'mismatched fixture',expires_at`,
		`token_id,key_version,purpose,issuance_context,expires_at+interval '1 second'`,
	} {
		_, err := pool.Exec(ctx, fmt.Sprintf(`INSERT INTO identity.management_idempotency(actor_admin_id,operation,key_digest,request_digest,response_kind,response_snapshot,token_id,token_key_version,token_purpose,token_context,token_expires_at) SELECT $1,$2,$3,$4,'token','{}',%s FROM identity.admin_one_time_tokens WHERE token_id=$5`, selectMetadata), validAdmin, fmt.Sprintf("reference.token_metadata_%d", index), bytesOf(byte(114+index)), bytesOf(byte(124+index)), bytesOf(106))
		if err != nil {
			t.Fatalf("insert idempotency metadata fixture %d: %v", index, err)
		}
	}

	insertReconciliationAudit(t, ctx, pool, orphan(), uuid.Nil, "", "admin_account", validAdmin)
	insertReconciliationAudit(t, ctx, pool, uuid.Nil, uuid.Nil, orphan().String(), "admin_account", validAdmin)
	insertReconciliationAudit(t, ctx, pool, uuid.Nil, uuid.Nil, "", "admin_account", orphan())
	insertReconciliationAudit(t, ctx, pool, uuid.Nil, uuid.Nil, "", "role", orphan())
	insertReconciliationAudit(t, ctx, pool, uuid.Nil, uuid.Nil, "", "admin_session", orphan())
	_, _ = pool.Exec(ctx, `INSERT INTO platform.audit_log(id,actor_id,actor_name,module,action,result,object_kind,object_id,query_summary,request_id,user_agent) VALUES($1,$2,'fixture','content','reference.test','succeeded','admin_account',$3,'{}',$4,'')`, uuid.New(), orphan(), orphan(), uuid.NewString())
	_, _ = pool.Exec(ctx, `INSERT INTO platform.audit_log(id,actor_id,actor_name,module,action,result,object_kind,object_id,query_summary,request_id,user_agent) VALUES($1,$2,'fixture','identity','reference.test','succeeded','unknown_identity_kind',$3,'{}',$4,'')`, uuid.New(), validAdmin, orphan(), uuid.NewString())

	counts, err := store.FindingCounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := map[identityapp.FindingKind]int64{
		identityapp.FindingOrphanCredential:             1,
		identityapp.FindingOrphanAdminAccountActor:      5,
		identityapp.FindingOrphanRoleActor:              3,
		identityapp.FindingOrphanRolePermission:         3,
		identityapp.FindingOrphanAdminRole:              3,
		identityapp.FindingOrphanSession:                2,
		identityapp.FindingOrphanOneTimeToken:           2,
		identityapp.FindingOrphanSecurityEventReference: 3,
		identityapp.FindingOrphanIdempotencyReference:   6,
		identityapp.FindingOrphanIdentityAuditReference: 5,
	}
	for kind, expected := range want {
		if counts[kind] != expected {
			t.Errorf("%s=%d, want %d (all counts=%#v)", kind, counts[kind], expected, counts)
		}
	}
	var retained int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE event_kind LIKE 'reference.%'`).Scan(&retained); err != nil || retained != 3 {
		t.Fatalf("report-only reconciliation mutated fixtures: retained=%d err=%v", retained, err)
	}
}

func TestReconciliationPermissionCatalogParityIgnoresRetiredHistory(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	if _, err := pool.Exec(ctx, `INSERT INTO identity.permissions(code,module,description,delegation_policy,status,retired_at) VALUES('historic.poi.read','content','Retained historic permission','assignable','retired',now())`); err != nil {
		t.Fatal(err)
	}
	counts, err := store.FindingCounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if counts[identityapp.FindingPermissionCatalogDrift] != 0 {
		t.Fatalf("retired history created active catalog drift: %#v", counts)
	}

	for name, fixture := range map[string]struct{ mutate, restore string }{
		"required retired": {
			`UPDATE identity.permissions SET status='retired',retired_at=now() WHERE code='content.poi.read'`,
			`UPDATE identity.permissions SET status='active',retired_at=NULL WHERE code='content.poi.read'`,
		},
		"active field drift": {
			`UPDATE identity.permissions SET description='Drifted' WHERE code='content.poi.write'`,
			`UPDATE identity.permissions SET description='Create and edit POI content' WHERE code='content.poi.write'`,
		},
		"extra active": {
			`INSERT INTO identity.permissions(code,module,description,delegation_policy) VALUES('content.poi.extra','content','Unexpected active permission','assignable')`,
			`DELETE FROM identity.permissions WHERE code='content.poi.extra'`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := pool.Exec(ctx, fixture.mutate); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if _, err := pool.Exec(ctx, fixture.restore); err != nil {
					t.Fatalf("restore catalog fixture: %v", err)
				}
			}()
			got, err := store.FindingCounts(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if got[identityapp.FindingPermissionCatalogDrift] != 1 {
				t.Fatalf("mutation was not active catalog drift: %#v", got)
			}
		})
	}
}

func insertReconciliationRole(t *testing.T, ctx context.Context, pool interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}, code string, actor map[string]uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.New()
	columns := ""
	values := ""
	args := []any{id, code}
	for _, column := range []string{"created_by_id", "updated_by_id", "disabled_by_id"} {
		if value, ok := actor[column]; ok {
			columns += "," + column
			values += fmt.Sprintf(",$%d", len(args)+1)
			args = append(args, value)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO identity.roles(id,code,display_name,kind,status,protected`+columns+`) VALUES($1,$2,'Reference role','custom','active',false`+values+`)`, args...); err != nil {
		t.Fatalf("insert role %s: %v", code, err)
	}
	return id
}

func insertReconciliationAudit(t *testing.T, ctx context.Context, pool interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}, actor, session uuid.UUID, rawSession, objectKind string, objectID uuid.UUID) {
	t.Helper()
	var actorValue, sessionValue any
	if actor != uuid.Nil {
		actorValue = actor
	}
	if session != uuid.Nil {
		sessionValue = session
	} else if rawSession != "" {
		sessionValue = rawSession
	}
	_, err := pool.Exec(ctx, `INSERT INTO platform.audit_log(id,actor_id,actor_name,session_id,module,action,result,object_kind,object_id,query_summary,request_id,user_agent) VALUES($1,$2,'fixture',$3,'identity','reference.test','succeeded',$4,$5,'{}',$6,'')`, uuid.New(), actorValue, sessionValue, objectKind, objectID, uuid.NewString())
	if err != nil {
		t.Fatalf("insert identity audit reference: %v", err)
	}
}
