package integration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestMigrations(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	postgres := StartPostgres(ctx, t)
	db, err := sql.Open("pgx", postgres.DSN)
	if err != nil {
		t.Fatalf("open migration database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping migration database: %v", err)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set Goose dialect: %v", err)
	}

	assertSortOrderMigrationRejectsDirtyUpgrade(t, ctx, db)
	applyMigrations(t, ctx, db)
	assertMigrationVersion(t, ctx, db, 13)
	assertDatabaseArchitecture(t, ctx, db)
	assertAdminIdentitySchema(t, ctx, db)
	assertAdminIdentitySeeds(t, ctx, db)
	assertExpandedAuditLog(t, ctx, db)
	assertPOIAuditSnapshotSchema(t, ctx, db)
	assertRowLocalPOIConstraints(t, ctx, db)
	assertPOIPhoneSchema(t, ctx, db)
	assertPOISortOrderSchema(t, ctx, db)
	assertPOIPublicationIdempotencySchema(t, ctx, db)
	assertJobReplayFunction(t, ctx, db)
	assertReviewSchemaRegressions(t, ctx, db)
	assertDictionaryBaseline(t, ctx, postgres.Pool)
	assertDevelopmentSeed(t, ctx, postgres.Pool)
	assertCityTranslationSchema(t, ctx, db, postgres.Pool)
	assertIdentityMigrationDownRejectsLossyAudit(t, ctx, db)

	if err := goose.DownToContext(ctx, db, migrationDir(t), 11); err != nil {
		t.Fatalf("migrate down to pre-identity version: %v", err)
	}
	assertMigrationVersion(t, ctx, db, 11)
	assertIdentityMigrationDown(t, ctx, db)

	if err := goose.DownToContext(ctx, db, migrationDir(t), 0); err != nil {
		t.Fatalf("migrate down to zero in disposable container: %v", err)
	}
	assertMigrationVersion(t, ctx, db, 0)
	var contentSchemaExists bool
	if err := db.QueryRowContext(ctx, `SELECT to_regnamespace('content') IS NOT NULL`).Scan(&contentSchemaExists); err != nil {
		t.Fatalf("inspect content schema after down: %v", err)
	}
	if contentSchemaExists {
		t.Fatal("content schema still exists after migrating down to zero")
	}
	var cityTranslationsExist bool
	if err := db.QueryRowContext(ctx, `SELECT to_regclass('content.city_translations') IS NOT NULL`).Scan(&cityTranslationsExist); err != nil {
		t.Fatalf("inspect city translations after down: %v", err)
	}
	if cityTranslationsExist {
		t.Fatal("city translations table still exists after migrating down to zero")
	}

	applyMigrations(t, ctx, db)
	assertMigrationVersion(t, ctx, db, 13)
	assertDatabaseArchitecture(t, ctx, db)
	assertAdminIdentitySchema(t, ctx, db)
	assertAdminIdentitySeeds(t, ctx, db)
	assertExpandedAuditLog(t, ctx, db)
	assertPOIAuditSnapshotSchema(t, ctx, db)
	assertPOIPublicationIdempotencySchema(t, ctx, db)
	assertJobReplayFunction(t, ctx, db)
}

func assertIdentityMigrationDownRejectsLossyAudit(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()
	err := goose.DownToContext(ctx, db, migrationDir(t), 11)
	if err == nil || !strings.Contains(err.Error(), "cannot roll back identity audit expansion without losing audit data") {
		t.Fatalf("identity migration Down error = %v, want explicit lossless rollback refusal", err)
	}
	assertMigrationVersion(t, ctx, db, 12)
	var retained int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM platform.audit_log WHERE request_id='identity-read' AND object_id IS NULL AND query_summary='{}'::jsonb`).Scan(&retained); err != nil {
		t.Fatalf("inspect identity read audit after rejected Down: %v", err)
	}
	if retained != 1 {
		t.Fatalf("identity read audits retained after rejected Down = %d, want 1", retained)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM platform.audit_log WHERE request_id='identity-read'`); err != nil {
		t.Fatalf("remove disposable unrepresentable audit before lossless rollback: %v", err)
	}
}

func assertJobReplayFunction(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()
	var securityDefiner bool
	var argumentCount int
	var configuration string
	var acl string
	if err := db.QueryRowContext(ctx, `
		SELECT procedure.prosecdef,procedure.pronargs,COALESCE(array_to_string(procedure.proconfig,'|'),''),COALESCE(procedure.proacl::text,'')
		FROM pg_proc AS procedure
		JOIN pg_namespace AS namespace ON namespace.oid=procedure.pronamespace
		WHERE namespace.nspname='platform' AND procedure.proname='replay_dead_job'`).Scan(&securityDefiner, &argumentCount, &configuration, &acl); err != nil {
		t.Fatalf("inspect replay function: %v", err)
	}
	publicExecute := strings.Contains(acl, "{=X/") || strings.Contains(acl, ",=X/")
	if !securityDefiner || argumentCount != 4 || configuration != "search_path=pg_catalog, pg_temp" || publicExecute {
		t.Fatalf("replay function security = definer:%v args:%d config:%v acl:%q", securityDefiner, argumentCount, configuration, acl)
	}
	if _, err := db.ExecContext(ctx, `SELECT platform.replay_dead_job('00000000-0000-0000-0000-000000000000',gen_random_uuid(),'operator','reason')`); err == nil {
		t.Fatal("replay function accepted zero job UUID")
	}
}

func assertCityTranslationSchema(t *testing.T, ctx context.Context, db *sql.DB, pool *pgxpool.Pool) {
	t.Helper()
	var names int
	err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM content.city_translations
		WHERE city_id = '60000000-0000-5000-8000-000000000001'
		  AND publication_status = 'published'
	`).Scan(&names)
	if err != nil || names != 13 {
		t.Fatalf("published Shenzhen names = %d, err = %v", names, err)
	}

	for _, test := range []struct {
		name  string
		query string
	}{
		{
			name:  "duplicate city locale",
			query: `INSERT INTO content.city_translations (id, city_id, locale, name) VALUES ('6a000000-0000-5000-8000-000000000001', '60000000-0000-5000-8000-000000000001', 'en', 'Duplicate Shenzhen')`,
		},
		{
			name:  "unsupported locale",
			query: `INSERT INTO content.city_translations (id, city_id, locale, name) VALUES ('6a000000-0000-5000-8000-000000000002', '60000000-0000-5000-8000-000000000001', 'de', 'Shenzhen')`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := db.ExecContext(ctx, test.query); err == nil {
				t.Fatal("insert succeeded, want city translation constraint failure")
			}
		})
	}
}

func assertPOIPublicationIdempotencySchema(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()
	var dataType, nullable string
	if err := db.QueryRowContext(ctx, `
		SELECT data_type, is_nullable
		FROM information_schema.columns
		WHERE table_schema='content' AND table_name='poi_publication_versions' AND column_name='idempotency_key'`).Scan(&dataType, &nullable); err != nil {
		t.Fatalf("inspect publication idempotency column: %v", err)
	}
	if dataType != "text" || nullable != "YES" {
		t.Fatalf("publication idempotency column = (%s,%s), want legacy-compatible nullable text", dataType, nullable)
	}
	var unique bool
	var predicate string
	if err := db.QueryRowContext(ctx, `
		SELECT i.indisunique, pg_get_expr(i.indpred, i.indrelid)
		FROM pg_index i
		WHERE i.indexrelid='content.poi_publication_versions_idempotency_key_uidx'::regclass`).Scan(&unique, &predicate); err != nil {
		t.Fatalf("inspect publication idempotency index: %v", err)
	}
	if !unique || predicate != "(idempotency_key IS NOT NULL)" {
		t.Fatalf("publication idempotency index = unique:%v predicate:%q", unique, predicate)
	}
	var listingIndex string
	if err := db.QueryRowContext(ctx, `SELECT pg_get_indexdef('content.poi_publication_versions_public_listing_idx'::regclass)`).Scan(&listingIndex); err != nil {
		t.Fatalf("inspect publication listing index: %v", err)
	}
	if !strings.Contains(listingIndex, "sort_order, poi_id") {
		t.Fatalf("publication listing index does not end with public cursor identity: %s", listingIndex)
	}

	const insert = `
		INSERT INTO content.poi_publication_versions (
			id,poi_id,publication_number,source_poi_version,schema_version,publication_status,
			city_id,poi_category,sort_order,snapshot,request_id,idempotency_key
		) VALUES ($1,$2,1,1,1,'online',gen_random_uuid(),'restaurant',0,'{}','migration-idempotency-test','same-global-key')`
	if _, err := db.ExecContext(ctx, insert, "93400000-0000-4000-8000-000000000001", "93400000-0000-4000-8000-000000000002"); err != nil {
		t.Fatalf("insert first globally keyed publication: %v", err)
	}
	if _, err := db.ExecContext(ctx, insert, "93400000-0000-4000-8000-000000000003", "93400000-0000-4000-8000-000000000004"); err == nil {
		t.Fatal("same publication idempotency key succeeded for a different POI")
	}

	const insertUnicode = `
		INSERT INTO content.poi_publication_versions (
			id,poi_id,publication_number,source_poi_version,schema_version,publication_status,
			city_id,poi_category,sort_order,snapshot,request_id,idempotency_key
		) VALUES ($1,$2,1,1,1,'online',gen_random_uuid(),'restaurant',0,'{}','migration-unicode-key-test',$3)`
	if _, err := db.ExecContext(ctx, insertUnicode,
		"93400000-0000-4000-8000-000000000005", "93400000-0000-4000-8000-000000000006", strings.Repeat("界", 200),
	); err != nil {
		t.Fatalf("insert 200-character Unicode idempotency key: %v", err)
	}
	if _, err := db.ExecContext(ctx, insertUnicode,
		"93400000-0000-4000-8000-000000000007", "93400000-0000-4000-8000-000000000008", strings.Repeat("界", 201),
	); err == nil {
		t.Fatal("201-character Unicode idempotency key passed database constraint")
	}
}

func assertSortOrderMigrationRejectsDirtyUpgrade(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()
	if err := goose.UpToContext(ctx, db, migrationDir(t), 7); err != nil {
		t.Fatalf("migrate to pre-sort-order-constraint version: %v", err)
	}
	assertMigrationVersion(t, ctx, db, 7)
	const dirtyPOIID = "90800000-0000-4000-8000-000000000001"
	if _, err := db.ExecContext(ctx, `
		INSERT INTO content.pois (id, city_id, poi_category, status, version, sort_order)
		VALUES ($1, gen_random_uuid(), 'attraction', 'draft', 1, -1)`, dirtyPOIID); err != nil {
		t.Fatalf("insert pre-migration negative sort_order: %v", err)
	}

	err := goose.UpToContext(ctx, db, migrationDir(t), 8)
	if err == nil || !strings.Contains(err.Error(), "contains negative sort_order values") {
		t.Fatalf("dirty migration error = %v, want explicit negative sort_order failure", err)
	}
	assertMigrationVersion(t, ctx, db, 7)
	var retainedSortOrder int
	if err := db.QueryRowContext(ctx, `SELECT sort_order FROM content.pois WHERE id = $1`, dirtyPOIID).Scan(&retainedSortOrder); err != nil {
		t.Fatalf("read dirty row after rejected migration: %v", err)
	}
	if retainedSortOrder != -1 {
		t.Fatalf("dirty sort_order = %d after rejected migration, want unchanged -1", retainedSortOrder)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM content.pois WHERE id = $1`, dirtyPOIID); err != nil {
		t.Fatalf("remove explicitly reviewed dirty row: %v", err)
	}
}

func assertPOISortOrderSchema(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()
	var definition string
	if err := db.QueryRowContext(ctx, `
		SELECT pg_get_constraintdef(oid)
		FROM pg_constraint
		WHERE conrelid = 'content.pois'::regclass
		  AND conname = 'pois_sort_order_nonnegative_check'`).Scan(&definition); err != nil {
		t.Fatalf("inspect POI sort_order constraint: %v", err)
	}
	if !strings.Contains(definition, "sort_order >= 0") {
		t.Fatalf("POI sort_order constraint = %q, want nonnegative check", definition)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO content.pois (id, city_id, poi_category, status, version, sort_order)
		VALUES (gen_random_uuid(), gen_random_uuid(), 'attraction', 'draft', 1, -1)`); err == nil {
		t.Fatal("negative POI sort_order insert succeeded after migration")
	}
}

func assertPOIPhoneSchema(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	for column, wantType := range map[string]string{
		"phone":            "text",
		"phone_normalized": "text",
	} {
		var gotType string
		if err := db.QueryRowContext(ctx, `
			SELECT udt_name FROM information_schema.columns
			WHERE table_schema = 'content' AND table_name = 'pois' AND column_name = $1`, column).Scan(&gotType); err != nil {
			t.Fatalf("read pois.%s type: %v", column, err)
		}
		if gotType != wantType {
			t.Errorf("pois.%s type = %s, want %s", column, gotType, wantType)
		}
	}

	for _, test := range []struct {
		name  string
		query string
	}{
		{"reject display phone without normalized phone", `INSERT INTO content.pois (id, city_id, poi_category, status, version, phone) VALUES ('91000000-0000-4000-8000-000000000007', '90000000-0000-4000-8000-000000000001', 'attraction', 'draft', 1, '+86 755 1234 5678')`},
		{"reject normalized phone without display phone", `INSERT INTO content.pois (id, city_id, poi_category, status, version, phone_normalized) VALUES ('91000000-0000-4000-8000-000000000008', '90000000-0000-4000-8000-000000000001', 'attraction', 'draft', 1, '+8675512345678')`},
		{"reject malformed normalized phone", `INSERT INTO content.pois (id, city_id, poi_category, status, version, phone, phone_normalized) VALUES ('91000000-0000-4000-8000-000000000009', '90000000-0000-4000-8000-000000000001', 'attraction', 'draft', 1, '+86 755 1234 5678', '+012345678')`},
		{"reject leading display whitespace", `INSERT INTO content.pois (id, city_id, poi_category, status, version, phone, phone_normalized) VALUES ('91000000-0000-4000-8000-000000000012', '90000000-0000-4000-8000-000000000001', 'attraction', 'draft', 1, ' +1 212 555 0100', '+12125550100')`},
		{"reject trailing display whitespace", `INSERT INTO content.pois (id, city_id, poi_category, status, version, phone, phone_normalized) VALUES ('91000000-0000-4000-8000-000000000013', '90000000-0000-4000-8000-000000000001', 'attraction', 'draft', 1, '+1 212 555 0100 ', '+12125550100')`},
		{"reject display shorter than eight characters", `INSERT INTO content.pois (id, city_id, poi_category, status, version, phone, phone_normalized) VALUES ('91000000-0000-4000-8000-000000000014', '90000000-0000-4000-8000-000000000001', 'attraction', 'draft', 1, '+123456', '+12345678')`},
		{"reject display longer than fifty characters", `INSERT INTO content.pois (id, city_id, poi_category, status, version, phone, phone_normalized) VALUES ('91000000-0000-4000-8000-000000000015', '90000000-0000-4000-8000-000000000001', 'attraction', 'draft', 1, '+12125550100' || repeat('-', 39), '+12125550100')`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := db.ExecContext(ctx, test.query); err == nil {
				t.Fatal("insert succeeded, want phone constraint failure")
			}
		})
	}

	for _, id := range []string{"91000000-0000-4000-8000-000000000010", "91000000-0000-4000-8000-000000000011"} {
		if _, err := db.ExecContext(ctx, `
			INSERT INTO content.pois (id, city_id, poi_category, status, version, phone, phone_normalized)
			VALUES ($1, '90000000-0000-4000-8000-000000000001', 'attraction', 'draft', 1, '+86 755 1234 5678', '+8675512345678')`, id); err != nil {
			t.Fatalf("insert shared normalized phone %s: %v", id, err)
		}
	}

	var unique bool
	var predicate string
	if err := db.QueryRowContext(ctx, `
		SELECT i.indisunique, pg_get_expr(i.indpred, i.indrelid)
		FROM pg_index i
		WHERE i.indexrelid = 'content.pois_phone_normalized_idx'::regclass`).Scan(&unique, &predicate); err != nil {
		t.Fatalf("inspect phone normalized index: %v", err)
	}
	if unique {
		t.Error("phone normalized index is unique, want non-unique")
	}
	if predicate != "(phone_normalized IS NOT NULL)" {
		t.Errorf("phone normalized index predicate = %q, want equivalent to phone_normalized IS NOT NULL", predicate)
	}
}

func assertPOIAuditSnapshotSchema(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()
	for column, wantType := range map[string]string{
		"before_state": "jsonb",
		"after_state":  "jsonb",
		"client_ip":    "inet",
	} {
		var gotType string
		if err := db.QueryRowContext(ctx, `
			SELECT udt_name FROM information_schema.columns
			WHERE table_schema = 'content' AND table_name = 'poi_status_log' AND column_name = $1`, column).Scan(&gotType); err != nil {
			t.Fatalf("read poi_status_log.%s type: %v", column, err)
		}
		if gotType != wantType {
			t.Errorf("poi_status_log.%s type = %s, want %s", column, gotType, wantType)
		}
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO content.poi_status_log (id, poi_id, action, request_id, occurred_at)
		VALUES (gen_random_uuid(), gen_random_uuid(), 'updated', 'req-empty-state', now())`); err == nil {
		t.Error("status log without before_state or after_state succeeded, want constraint failure")
	}
}

func applyMigrations(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()
	if err := goose.UpContext(ctx, db, migrationDir(t)); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
}

func assertMigrationVersion(t testing.TB, ctx context.Context, db *sql.DB, want int64) {
	t.Helper()
	got, err := goose.GetDBVersionContext(ctx, db)
	if err != nil {
		t.Fatalf("read Goose version: %v", err)
	}
	if got != want {
		t.Fatalf("Goose version = %d, want %d", got, want)
	}
}

func assertAdminIdentitySchema(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()

	columns := map[string]map[string]string{
		"admin_accounts": {
			"id": "uuid", "email": "text", "email_normalized": "text", "display_name": "text",
			"locale": "text", "note": "text", "status": "text", "auth_version": "int8",
			"failed_login_count": "int4", "failed_window_started_at": "timestamptz", "locked_until": "timestamptz",
			"version": "int8", "created_at": "timestamptz", "created_by_id": "uuid", "activated_at": "timestamptz",
			"activated_by_id": "uuid", "last_login_at": "timestamptz", "disabled_at": "timestamptz",
			"disabled_by_id": "uuid", "anonymized_at": "timestamptz", "anonymized_by_id": "uuid",
			"updated_at": "timestamptz", "updated_by_id": "uuid",
		},
		"admin_password_credentials": {"id": "uuid", "admin_id": "uuid", "password_hash": "text", "password_changed_at": "timestamptz", "created_at": "timestamptz", "updated_at": "timestamptz"},
		"permissions":                {"code": "text", "module": "text", "description": "text", "delegation_policy": "text", "status": "text", "introduced_at": "timestamptz", "retired_at": "timestamptz"},
		"roles":                      {"id": "uuid", "code": "text", "display_name": "text", "description": "text", "kind": "text", "status": "text", "protected": "bool", "version": "int8", "created_at": "timestamptz", "created_by_id": "uuid", "updated_at": "timestamptz", "updated_by_id": "uuid", "disabled_at": "timestamptz", "disabled_by_id": "uuid"},
		"role_permissions":           {"role_id": "uuid", "permission_code": "text", "granted_by_id": "uuid", "granted_at": "timestamptz"},
		"admin_role_assignments":     {"admin_id": "uuid", "role_id": "uuid", "assigned_by_id": "uuid", "assigned_at": "timestamptz"},
		"admin_sessions":             {"id": "uuid", "admin_id": "uuid", "token_digest": "bytea", "issued_auth_version": "int8", "created_at": "timestamptz", "last_seen_at": "timestamptz", "idle_expires_at": "timestamptz", "absolute_expires_at": "timestamptz", "last_ip": "inet", "user_agent": "text", "revoked_at": "timestamptz", "revoked_reason": "text", "revoked_by_id": "uuid"},
		"admin_one_time_tokens":      {"id": "uuid", "admin_id": "uuid", "purpose": "text", "key_version": "int4", "token_id": "bytea", "token_digest": "bytea", "idempotency_digest": "bytea", "issued_by_id": "uuid", "issued_at": "timestamptz", "expires_at": "timestamptz", "used_at": "timestamptz", "revoked_at": "timestamptz", "issuance_context": "text"},
		"security_events":            {"id": "uuid", "event_kind": "text", "occurred_at": "timestamptz", "result": "text", "reason_code": "text", "target_admin_id": "uuid", "actor_admin_id": "uuid", "session_id": "uuid", "request_id": "text", "client_ip": "inet", "user_agent": "text", "subject_fingerprint": "bytea", "metadata": "jsonb"},
	}
	for table, expected := range columns {
		rows, err := db.QueryContext(ctx, `SELECT column_name, udt_name FROM information_schema.columns WHERE table_schema='identity' AND table_name=$1`, table)
		if err != nil {
			t.Fatalf("list identity.%s columns: %v", table, err)
		}
		got := make(map[string]string)
		for rows.Next() {
			var name, typ string
			if err := rows.Scan(&name, &typ); err != nil {
				rows.Close()
				t.Fatalf("scan identity.%s column: %v", table, err)
			}
			got[name] = typ
		}
		if err := rows.Close(); err != nil {
			t.Fatalf("close identity.%s columns: %v", table, err)
		}
		if fmt.Sprint(got) != fmt.Sprint(expected) {
			t.Errorf("identity.%s columns = %v, want %v", table, got, expected)
		}
	}

	for _, index := range []string{
		"identity.admin_accounts_email_normalized_uidx", "identity.admin_password_credentials_admin_id_uidx",
		"identity.roles_system_administrator_kind_uidx", "identity.roles_default_administrator_kind_uidx",
		"identity.role_permissions_permission_code_idx", "identity.admin_role_assignments_role_id_idx",
		"identity.admin_sessions_token_digest_uidx", "identity.admin_sessions_active_admin_idx",
		"identity.admin_one_time_tokens_token_digest_uidx", "identity.admin_one_time_tokens_active_admin_purpose_idx",
		"identity.admin_one_time_tokens_token_id_uidx",
		"identity.security_events_target_admin_id_idx", "identity.security_events_request_id_idx",
	} {
		var exists bool
		if err := db.QueryRowContext(ctx, `SELECT to_regclass($1) IS NOT NULL`, index).Scan(&exists); err != nil || !exists {
			t.Errorf("required index %s exists = %v, err = %v", index, exists, err)
		}
	}

	rejects := []string{
		`INSERT INTO identity.admin_accounts (id,email,email_normalized,display_name,locale,note,status,auth_version,version) VALUES (gen_random_uuid(),'a@example.com','a@example.com','A','zh-CN','','unknown',1,1)`,
		`INSERT INTO identity.permissions (code,module,description,delegation_policy,status) VALUES ('bad','x','bad','delegated','active')`,
		`INSERT INTO identity.roles (id,code,display_name,description,kind,status,protected,version) VALUES (gen_random_uuid(),'bad','Bad','','system_administrator','disabled',true,1)`,
		`INSERT INTO identity.admin_sessions (id,admin_id,token_digest,issued_auth_version,last_seen_at,idle_expires_at,absolute_expires_at,user_agent) VALUES (gen_random_uuid(),gen_random_uuid(),decode('00','hex'),1,now(),now()+interval '30 minutes',now()+interval '8 hours','agent')`,
		`INSERT INTO identity.admin_one_time_tokens (id,admin_id,purpose,token_digest,idempotency_digest,issued_at,expires_at) VALUES (gen_random_uuid(),gen_random_uuid(),'other',decode(repeat('00',32),'hex'),decode(repeat('11',32),'hex'),now(),now()+interval '1 hour')`,
		`INSERT INTO identity.security_events (id,event_kind,result,metadata) VALUES (gen_random_uuid(),'login','maybe','{}')`,
	}
	for _, query := range rejects {
		if _, err := db.ExecContext(ctx, query); err == nil {
			t.Errorf("identity constraint accepted invalid insert: %s", query)
		}
	}
}

func assertAdminIdentitySeeds(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()
	wantPermissions := []string{
		"content.poi.import|assignable", "content.poi.publish|assignable", "content.poi.read|assignable", "content.poi.write|assignable",
		"identity.admin.manage|system_only", "identity.admin.read|system_only", "identity.rbac.manage|system_only", "identity.rbac.read|system_only",
	}
	rows, err := db.QueryContext(ctx, `SELECT code || '|' || delegation_policy FROM identity.permissions WHERE status='active' ORDER BY code`)
	if err != nil {
		t.Fatalf("list seeded permissions: %v", err)
	}
	var gotPermissions []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			t.Fatalf("scan permission: %v", err)
		}
		gotPermissions = append(gotPermissions, value)
	}
	_ = rows.Close()
	if strings.Join(gotPermissions, ",") != strings.Join(wantPermissions, ",") {
		t.Fatalf("seeded permissions = %v, want %v", gotPermissions, wantPermissions)
	}

	rows, err = db.QueryContext(ctx, `SELECT code || '|' || kind || '|' || protected::text || '|' || status FROM identity.roles ORDER BY code`)
	if err != nil {
		t.Fatalf("list seeded roles: %v", err)
	}
	var roles []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			t.Fatalf("scan role: %v", err)
		}
		roles = append(roles, value)
	}
	_ = rows.Close()
	wantRoles := []string{"default_administrator|default_administrator|true|active", "system_administrator|system_administrator|true|active"}
	if strings.Join(roles, ",") != strings.Join(wantRoles, ",") {
		t.Fatalf("seeded roles = %v, want %v", roles, wantRoles)
	}

	rows, err = db.QueryContext(ctx, `SELECT p.permission_code FROM identity.role_permissions p JOIN identity.roles r ON r.id=p.role_id WHERE r.code='default_administrator' AND p.granted_by_id IS NULL ORDER BY p.permission_code`)
	if err != nil {
		t.Fatalf("list default role permissions: %v", err)
	}
	var defaultPermissions []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			t.Fatalf("scan default permission: %v", err)
		}
		defaultPermissions = append(defaultPermissions, value)
	}
	_ = rows.Close()
	if strings.Join(defaultPermissions, ",") != "content.poi.import,content.poi.publish,content.poi.read,content.poi.write" {
		t.Fatalf("default permissions = %v", defaultPermissions)
	}
	var systemRelations int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM identity.role_permissions p JOIN identity.roles r ON r.id=p.role_id WHERE r.code='system_administrator'`).Scan(&systemRelations); err != nil || systemRelations != 0 {
		t.Fatalf("system administrator relation rows = %d, err = %v", systemRelations, err)
	}
}

func assertExpandedAuditLog(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()
	for column, wantType := range map[string]string{
		"session_id": "uuid", "role_codes": "_text", "module": "text", "result": "text",
		"failure_code": "text", "user_agent": "text", "query_summary": "jsonb",
	} {
		var gotType string
		if err := db.QueryRowContext(ctx, `SELECT udt_name FROM information_schema.columns WHERE table_schema='platform' AND table_name='audit_log' AND column_name=$1`, column).Scan(&gotType); err != nil || gotType != wantType {
			t.Errorf("audit_log.%s type = %q, want %q, err = %v", column, gotType, wantType, err)
		}
	}
	var objectNullable string
	if err := db.QueryRowContext(ctx, `SELECT is_nullable FROM information_schema.columns WHERE table_schema='platform' AND table_name='audit_log' AND column_name='object_id'`).Scan(&objectNullable); err != nil || objectNullable != "YES" {
		t.Errorf("audit object_id nullable = %q, err = %v", objectNullable, err)
	}

	if _, err := db.ExecContext(ctx, `INSERT INTO platform.audit_log (id,action,object_kind,object_id,before_state,request_id,occurred_at) VALUES (gen_random_uuid(),'legacy.poi.updated','poi',gen_random_uuid(),'{}','legacy-poi',now())`); err != nil {
		t.Fatalf("legacy POI audit insert: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO platform.audit_log (id,action,object_kind,object_id,after_state,request_id,occurred_at) VALUES (gen_random_uuid(),'platform.job.replayed','job',gen_random_uuid(),'{}','legacy-job',now())`); err != nil {
		t.Fatalf("legacy job audit insert: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO platform.audit_log (id,session_id,role_codes,module,action,result,object_kind,object_id,request_id,user_agent,query_summary,occurred_at) VALUES (gen_random_uuid(),gen_random_uuid(),ARRAY['system_administrator'],'identity','identity.admin.read','succeeded','admin_account',NULL,'identity-read','agent','{}',now())`); err != nil {
		t.Fatalf("identity read audit insert: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO platform.audit_log (id,module,action,result,failure_code,object_kind,request_id,occurred_at) VALUES (gen_random_uuid(),'identity','identity.admin.read','failed',NULL,'admin_account','bad-failure',now())`); err == nil {
		t.Fatal("failed audit without failure_code succeeded")
	}
}

func assertIdentityMigrationDown(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()
	var identityExists bool
	if err := db.QueryRowContext(ctx, `SELECT to_regnamespace('identity') IS NOT NULL`).Scan(&identityExists); err != nil || identityExists {
		t.Fatalf("identity schema after migration down exists = %v, err = %v", identityExists, err)
	}
	rows, err := db.QueryContext(ctx, `SELECT column_name FROM information_schema.columns WHERE table_schema='platform' AND table_name='audit_log' ORDER BY ordinal_position`)
	if err != nil {
		t.Fatalf("list restored audit columns: %v", err)
	}
	var columns []string
	for rows.Next() {
		var column string
		if err := rows.Scan(&column); err != nil {
			t.Fatalf("scan restored audit column: %v", err)
		}
		columns = append(columns, column)
	}
	_ = rows.Close()
	want := []string{"id", "actor_id", "actor_name", "action", "object_kind", "object_id", "before_state", "after_state", "request_id", "client_ip", "occurred_at"}
	if strings.Join(columns, ",") != strings.Join(want, ",") {
		t.Fatalf("restored audit columns = %v, want %v", columns, want)
	}
	var objectNullable string
	if err := db.QueryRowContext(ctx, `SELECT is_nullable FROM information_schema.columns WHERE table_schema='platform' AND table_name='audit_log' AND column_name='object_id'`).Scan(&objectNullable); err != nil || objectNullable != "NO" {
		t.Fatalf("restored object_id nullable = %q, err = %v", objectNullable, err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO platform.audit_log (id,action,object_kind,object_id,request_id,occurred_at) VALUES (gen_random_uuid(),'invalid','poi',gen_random_uuid(),'restored-check',now())`); err == nil {
		t.Fatal("restored audit snapshot check accepted empty before/after")
	}
}

func assertDatabaseArchitecture(t testing.TB, ctx context.Context, db *sql.DB) {
	t.Helper()
	for _, extension := range []string{"postgis", "pg_trgm"} {
		var exists bool
		if err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = $1)`, extension).Scan(&exists); err != nil {
			t.Fatalf("inspect extension %s: %v", extension, err)
		}
		if !exists {
			t.Errorf("extension %s does not exist", extension)
		}
	}

	expectedTables := map[string][]string{
		"content": {
			"cities", "city_translations", "dictionary_translations", "poi_cuisines", "poi_embassies",
			"poi_experience_categories", "poi_facilities", "poi_facility_links",
			"poi_import_batches", "poi_import_field_changes", "poi_import_matches",
			"poi_import_records", "poi_media", "poi_media_translations",
			"poi_opening_periods", "poi_publication_versions", "poi_shopping_types",
			"poi_status_log", "poi_translations", "poi_types", "pois",
		},
		"platform": {"audit_log", "jobs", "media_assets", "outbox_events"},
		"identity": {
			"admin_accounts", "admin_one_time_tokens", "admin_password_credentials",
			"admin_role_assignments", "admin_sessions", "management_idempotency", "permissions", "role_permissions",
			"roles", "security_events",
		},
	}
	for schema, want := range expectedTables {
		rows, err := db.QueryContext(ctx, `
			SELECT tablename
			FROM pg_tables
			WHERE schemaname = $1
			ORDER BY tablename`, schema)
		if err != nil {
			t.Fatalf("list %s tables: %v", schema, err)
		}
		var got []string
		for rows.Next() {
			var table string
			if err := rows.Scan(&table); err != nil {
				rows.Close()
				t.Fatalf("scan %s table: %v", schema, err)
			}
			got = append(got, table)
		}
		if err := rows.Close(); err != nil {
			t.Fatalf("close %s table rows: %v", schema, err)
		}
		sort.Strings(want)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s tables = %v, want %v", schema, got, want)
		}
	}

	var importTableCount int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*)
		FROM pg_tables
		WHERE schemaname = 'content' AND tablename LIKE 'poi_import_%'`).Scan(&importTableCount); err != nil {
		t.Fatalf("count import tables: %v", err)
	}
	if importTableCount != 4 {
		t.Errorf("import table count = %d, want exactly 4", importTableCount)
	}

	var foreignKeyCount int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*)
		FROM pg_constraint c
		JOIN pg_namespace n ON n.oid = c.connamespace
		WHERE n.nspname IN ('content', 'identity', 'platform') AND c.contype = 'f'`).Scan(&foreignKeyCount); err != nil {
		t.Fatalf("count foreign keys: %v", err)
	}
	if foreignKeyCount != 0 {
		t.Errorf("foreign key count = %d, want 0", foreignKeyCount)
	}

	rows, err := db.QueryContext(ctx, `
		SELECT n.nspname || '.' || c.relname || '.' || a.attname
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname IN ('content', 'identity', 'platform')
		  AND c.relkind = 'r'
		  AND a.attnum > 0
		  AND NOT a.attisdropped
		  AND a.atttypid = 'uuid'::regtype
		  AND a.attname LIKE '%\_id' ESCAPE '\'
		  AND NOT (c.relname = 'city_translations' AND a.attname IN ('created_by_id', 'updated_by_id'))
		  AND NOT EXISTS (
			SELECT 1
			FROM pg_index i
			WHERE i.indrelid = c.oid AND a.attnum = ANY(i.indkey)
		  )
		ORDER BY 1`)
	if err != nil {
		t.Fatalf("find unindexed relationship IDs: %v", err)
	}
	var unindexed []string
	for rows.Next() {
		var column string
		if err := rows.Scan(&column); err != nil {
			rows.Close()
			t.Fatalf("scan unindexed relationship ID: %v", err)
		}
		unindexed = append(unindexed, column)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close unindexed relationship rows: %v", err)
	}
	if len(unindexed) != 0 {
		t.Errorf("relationship ID columns missing explicit indexes: %v", unindexed)
	}

	for _, index := range []string{
		"content.pois_location_gist_idx",
		"content.poi_publication_versions_location_gist_idx",
		"content.poi_media_one_cover_idx",
		"content.poi_import_matches_one_accepted_idx",
		"content.poi_import_field_changes_one_pending_idx",
	} {
		var exists bool
		if err := db.QueryRowContext(ctx, `SELECT to_regclass($1) IS NOT NULL`, index).Scan(&exists); err != nil {
			t.Fatalf("inspect index %s: %v", index, err)
		}
		if !exists {
			t.Errorf("required index %s does not exist", index)
		}
	}

	var publicationFilterColumns bool
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) = 4
		FROM information_schema.columns
		WHERE table_schema = 'content'
		  AND table_name = 'poi_publication_versions'
		  AND column_name IN ('city_id', 'poi_category', 'location', 'sort_order')`).Scan(&publicationFilterColumns); err != nil {
		t.Fatalf("inspect publication filter columns: %v", err)
	}
	if !publicationFilterColumns {
		t.Error("publication rows do not copy all immutable public filter columns")
	}
}

func assertRowLocalPOIConstraints(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	const cityID = "90000000-0000-4000-8000-000000000001"
	if _, err := db.ExecContext(ctx, `
		INSERT INTO content.cities (id, code, country_code, timezone, status, version, sort_order)
		VALUES ($1, 'constraint-city', 'CN', 'Asia/Shanghai', 'draft', 1, 0)`, cityID); err != nil {
		t.Fatalf("insert constraint-test city: %v", err)
	}

	tests := []struct {
		name  string
		query string
	}{
		{"reject unknown POI category", `INSERT INTO content.pois (id, city_id, poi_category, status, version) VALUES ('91000000-0000-4000-8000-000000000001', '` + cityID + `', 'hotel', 'draft', 1)`},
		{"reject online POI without current publication", `INSERT INTO content.pois (id, city_id, poi_category, status, version) VALUES ('91000000-0000-4000-8000-000000000002', '` + cityID + `', 'attraction', 'online', 1)`},
		{"reject negative reference price", `INSERT INTO content.pois (id, city_id, poi_category, status, version, price_cny) VALUES ('91000000-0000-4000-8000-000000000003', '` + cityID + `', 'attraction', 'draft', 1, -0.01)`},
		{"reject restaurant price range outside one through five", `INSERT INTO content.pois (id, city_id, poi_category, status, version, price_range) VALUES ('91000000-0000-4000-8000-000000000004', '` + cityID + `', 'restaurant', 'draft', 1, 6)`},
		{"reject restaurant dictionary on museum", `INSERT INTO content.pois (id, city_id, poi_category, status, version, cuisine_id) VALUES ('91000000-0000-4000-8000-000000000005', '` + cityID + `', 'museum', 'draft', 1, '92000000-0000-4000-8000-000000000001')`},
		{"reject restaurant scalar on attraction", `INSERT INTO content.pois (id, city_id, poi_category, status, version, is_halal) VALUES ('91000000-0000-4000-8000-000000000006', '` + cityID + `', 'attraction', 'draft', 1, true)`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := db.ExecContext(ctx, test.query); err == nil {
				t.Fatal("insert succeeded, want row-local constraint failure")
			}
		})
	}
}

func assertReviewSchemaRegressions(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()

	t.Run("category-specific fields round trip for applicable POI types", func(t *testing.T) {
		if _, err := db.ExecContext(ctx, `
			INSERT INTO content.pois (
				id, city_id, poi_category, status, version, recommended_duration_minutes
			) VALUES (
				'93000000-0000-4000-8000-000000000001',
				'90000000-0000-4000-8000-000000000001',
				'attraction', 'draft', 1, 90
			)`); err != nil {
			t.Fatalf("insert attraction with recommended duration: %v", err)
		}
		if _, err := db.ExecContext(ctx, `
			INSERT INTO content.pois (
				id, city_id, poi_category, status, version,
				representative_brands, has_dining_area, has_parking
			) VALUES (
				'93000000-0000-4000-8000-000000000002',
				'90000000-0000-4000-8000-000000000001',
				'shopping', 'draft', 1, ARRAY['Brand A', 'Brand B'], true, false
			)`); err != nil {
			t.Fatalf("insert shopping POI with shopping fields: %v", err)
		}
		if _, err := db.ExecContext(ctx, `
			INSERT INTO content.pois (
				id, city_id, poi_category, status, version, duration_minutes
			) VALUES (
				'93000000-0000-4000-8000-000000000003',
				'90000000-0000-4000-8000-000000000001',
				'experience', 'draft', 1, 120
			)`); err != nil {
			t.Fatalf("insert experience with duration: %v", err)
		}

		var recommendedDuration, experienceDuration int
		var brands string
		var hasDiningArea, hasParking bool
		if err := db.QueryRowContext(ctx, `
			SELECT
				(SELECT recommended_duration_minutes FROM content.pois WHERE id = '93000000-0000-4000-8000-000000000001'),
				(SELECT array_to_string(representative_brands, ',') FROM content.pois WHERE id = '93000000-0000-4000-8000-000000000002'),
				(SELECT has_dining_area FROM content.pois WHERE id = '93000000-0000-4000-8000-000000000002'),
				(SELECT has_parking FROM content.pois WHERE id = '93000000-0000-4000-8000-000000000002'),
				(SELECT duration_minutes FROM content.pois WHERE id = '93000000-0000-4000-8000-000000000003')
		`).Scan(&recommendedDuration, &brands, &hasDiningArea, &hasParking, &experienceDuration); err != nil {
			t.Fatalf("round trip category-specific fields: %v", err)
		}
		if recommendedDuration != 90 || brands != "Brand A,Brand B" || !hasDiningArea || hasParking || experienceDuration != 120 {
			t.Fatalf("category-specific round trip = duration %d, brands %q, dining %t, parking %t, experience duration %d",
				recommendedDuration, brands, hasDiningArea, hasParking, experienceDuration)
		}
	})

	t.Run("category-specific fields reject non-applicable types and non-positive durations", func(t *testing.T) {
		tests := []struct {
			name  string
			query string
		}{
			{"recommended duration on museum", `INSERT INTO content.pois (id, city_id, poi_category, status, version, recommended_duration_minutes) VALUES ('93100000-0000-4000-8000-000000000001', '90000000-0000-4000-8000-000000000001', 'museum', 'draft', 1, 30)`},
			{"zero attraction duration", `INSERT INTO content.pois (id, city_id, poi_category, status, version, recommended_duration_minutes) VALUES ('93100000-0000-4000-8000-000000000002', '90000000-0000-4000-8000-000000000001', 'attraction', 'draft', 1, 0)`},
			{"brands on restaurant", `INSERT INTO content.pois (id, city_id, poi_category, status, version, representative_brands) VALUES ('93100000-0000-4000-8000-000000000003', '90000000-0000-4000-8000-000000000001', 'restaurant', 'draft', 1, ARRAY['Wrong'])`},
			{"shopping brands contain NULL", `INSERT INTO content.pois (id, city_id, poi_category, status, version, representative_brands) VALUES ('93100000-0000-4000-8000-000000000008', '90000000-0000-4000-8000-000000000001', 'shopping', 'draft', 1, ARRAY[NULL::text])`},
			{"shopping brands contain empty string", `INSERT INTO content.pois (id, city_id, poi_category, status, version, representative_brands) VALUES ('93100000-0000-4000-8000-000000000009', '90000000-0000-4000-8000-000000000001', 'shopping', 'draft', 1, ARRAY[''])`},
			{"dining area on attraction", `INSERT INTO content.pois (id, city_id, poi_category, status, version, has_dining_area) VALUES ('93100000-0000-4000-8000-000000000004', '90000000-0000-4000-8000-000000000001', 'attraction', 'draft', 1, true)`},
			{"parking on museum", `INSERT INTO content.pois (id, city_id, poi_category, status, version, has_parking) VALUES ('93100000-0000-4000-8000-000000000005', '90000000-0000-4000-8000-000000000001', 'museum', 'draft', 1, true)`},
			{"experience duration on shopping", `INSERT INTO content.pois (id, city_id, poi_category, status, version, duration_minutes) VALUES ('93100000-0000-4000-8000-000000000006', '90000000-0000-4000-8000-000000000001', 'shopping', 'draft', 1, 60)`},
			{"zero experience duration", `INSERT INTO content.pois (id, city_id, poi_category, status, version, duration_minutes) VALUES ('93100000-0000-4000-8000-000000000007', '90000000-0000-4000-8000-000000000001', 'experience', 'draft', 1, 0)`},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				if _, err := db.ExecContext(ctx, test.query); err == nil {
					t.Fatal("insert succeeded, want category-specific CHECK failure")
				}
			})
		}
	})

	t.Run("opening period NULL valid_from participates in uniqueness", func(t *testing.T) {
		const insert = `
			INSERT INTO content.poi_opening_periods (
				id, poi_id, weekday, period_order, opens_at, closes_at, crosses_midnight
			) VALUES ($1, '93200000-0000-4000-8000-000000000001', 1, 0, '09:00', '17:00', false)`
		if _, err := db.ExecContext(ctx, insert, "93200000-0000-4000-8000-000000000002"); err != nil {
			t.Fatalf("insert first undated opening period: %v", err)
		}
		if _, err := db.ExecContext(ctx, insert, "93200000-0000-4000-8000-000000000003"); err == nil {
			t.Fatal("second undated opening period succeeded, want NULL-aware unique violation")
		}
	})

	t.Run("publication versions reject update and delete", func(t *testing.T) {
		const publicationID = "93300000-0000-4000-8000-000000000001"
		if _, err := db.ExecContext(ctx, `
			INSERT INTO content.poi_publication_versions (
				id, poi_id, publication_number, source_poi_version, schema_version,
				publication_status, city_id, poi_category, sort_order, snapshot, request_id
			) VALUES (
				$1, '93300000-0000-4000-8000-000000000002', 1, 1, 1,
				'online', '90000000-0000-4000-8000-000000000001', 'attraction', 1, '{}', 'review-append-only'
			)`, publicationID); err != nil {
			t.Fatalf("insert publication version: %v", err)
		}
		if _, err := db.ExecContext(ctx, `UPDATE content.poi_publication_versions SET sort_order = 2 WHERE id = $1`, publicationID); err == nil {
			t.Error("publication version update succeeded, want append-only rejection")
		}
		if _, err := db.ExecContext(ctx, `DELETE FROM content.poi_publication_versions WHERE id = $1`, publicationID); err == nil {
			t.Error("publication version delete succeeded, want append-only rejection")
		}
	})
}

func assertDictionaryBaseline(t testing.TB, ctx context.Context, db *pgxpool.Pool) {
	t.Helper()
	// This helper intentionally accepts only QueryRow behavior so the assertions exercise
	// the real migrated database without coupling to a generated query layer.
	wants := []struct {
		table string
		code  string
		id    string
	}{
		{"poi_types", "historical", "10000000-0000-5000-8000-000000000001"},
		{"poi_cuisines", "sichuan", "20000000-0000-5000-8000-000000000001"},
		{"poi_shopping_types", "street", "30000000-0000-5000-8000-000000000001"},
		{"poi_experience_categories", "cultural", "40000000-0000-5000-8000-000000000001"},
		{"poi_facilities", "wifi", "50000000-0000-5000-8000-000000000001"},
	}
	for _, want := range wants {
		var id string
		query := fmt.Sprintf(`SELECT id::text FROM content.%s WHERE code = $1`, want.table)
		if err := db.QueryRow(ctx, query, want.code).Scan(&id); err != nil {
			t.Fatalf("read baseline %s code %s: %v", want.table, want.code, err)
		}
		if id != want.id {
			t.Errorf("baseline %s code %s id = %s, want %s", want.table, want.code, id, want.id)
		}
	}

	expectedCodes := map[string][]string{
		"poi_types": {
			"attraction:garden", "attraction:historical", "attraction:landmark", "attraction:natural", "attraction:park", "attraction:temple",
			"embassy:consulate", "embassy:consulate_general", "embassy:embassy",
			"experience:adventure", "experience:cultural", "experience:food", "experience:nature", "experience:sightseeing", "experience:workshop",
			"museum:art", "museum:history", "museum:science", "museum:specialty",
			"restaurant:casual", "restaurant:fine_dining", "restaurant:street_food",
			"shopping:duty_free", "shopping:mall", "shopping:market", "shopping:outlet", "shopping:street",
		},
		"poi_cuisines":              {"cantonese", "french", "halal", "italian", "japanese", "korean", "other", "sichuan", "southeast_asian", "vegetarian"},
		"poi_shopping_types":        {"duty_free", "mall", "market", "outlet", "street"},
		"poi_experience_categories": {"adventure", "cultural", "food", "nature", "sightseeing", "workshop"},
		"poi_facilities":            {"audioguide", "cafe", "elevator", "guide", "parking", "restaurant", "restroom", "shop", "wheelchair", "wifi"},
	}
	for table, want := range expectedCodes {
		column := "code"
		if table == "poi_types" {
			column = "poi_category || ':' || code"
		}
		rows, err := db.Query(ctx, fmt.Sprintf(`SELECT %s FROM content.%s ORDER BY 1`, column, table))
		if err != nil {
			t.Fatalf("read baseline codes from %s: %v", table, err)
		}
		var got []string
		for rows.Next() {
			var code string
			if err := rows.Scan(&code); err != nil {
				rows.Close()
				t.Fatalf("scan baseline code from %s: %v", table, err)
			}
			got = append(got, code)
		}
		rows.Close()
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("baseline codes in %s = %v, want exact PRD section 29 set %v", table, got, want)
		}
	}

	var baselineCount, inactiveCount int
	if err := db.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE status = 'inactive')
		FROM (
			SELECT status FROM content.poi_types
			UNION ALL SELECT status FROM content.poi_cuisines
			UNION ALL SELECT status FROM content.poi_shopping_types
			UNION ALL SELECT status FROM content.poi_experience_categories
			UNION ALL SELECT status FROM content.poi_facilities
		) baseline`).Scan(&baselineCount, &inactiveCount); err != nil {
		t.Fatalf("inspect production baseline status: %v", err)
	}
	if baselineCount != 58 || inactiveCount != 58 {
		t.Errorf("production baseline total/inactive = %d/%d, want 58/58", baselineCount, inactiveCount)
	}

	var translations int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM content.dictionary_translations`).Scan(&translations); err != nil {
		t.Fatalf("count production dictionary translations: %v", err)
	}
	if translations != 0 {
		t.Errorf("production baseline translation count = %d, want 0 curated translations", translations)
	}
}

func assertDevelopmentSeed(t testing.TB, ctx context.Context, db *pgxpool.Pool) {
	t.Helper()
	seedPath := filepath.Join(filepath.Dir(migrationDir(t)), "seeds", "dev", "00001_shenzhen_and_media.sql")
	seed, err := os.ReadFile(seedPath)
	if err != nil {
		t.Fatalf("read development seed: %v", err)
	}
	for attempt := 1; attempt <= 2; attempt++ {
		if _, err := db.Exec(ctx, string(seed)); err != nil {
			t.Fatalf("execute development seed attempt %d: %v", attempt, err)
		}
	}

	var cityCount int
	if err := db.QueryRow(ctx, `
		SELECT count(*) FROM content.cities
		WHERE id = '60000000-0000-5000-8000-000000000001'
		  AND code = 'shenzhen'
		  AND country_code = 'CN'
		  AND timezone = 'Asia/Shanghai'`).Scan(&cityCount); err != nil {
		t.Fatalf("inspect Shenzhen fixture: %v", err)
	}
	if cityCount != 1 {
		t.Errorf("Shenzhen fixture count = %d, want 1 after two seed runs", cityCount)
	}

	var mediaCount int
	if err := db.QueryRow(ctx, `
		SELECT count(*) FROM platform.media_assets
		WHERE id = '70000000-0000-5000-8000-000000000001'
		  AND rights_status = 'cleared'
		  AND publication_status = 'public'
		  AND processing_status = 'ready'`).Scan(&mediaCount); err != nil {
		t.Fatalf("inspect synthetic media fixture: %v", err)
	}
	if mediaCount != 1 {
		t.Errorf("rights-cleared synthetic media fixture count = %d, want 1", mediaCount)
	}

	fixtures := []struct {
		kind  string
		table string
		id    string
	}{
		{"type", "poi_types", "1f000000-0000-5000-8000-000000000001"},
		{"cuisine", "poi_cuisines", "2f000000-0000-5000-8000-000000000001"},
		{"shopping_type", "poi_shopping_types", "3f000000-0000-5000-8000-000000000001"},
		{"experience_category", "poi_experience_categories", "4f000000-0000-5000-8000-000000000001"},
		{"facility", "poi_facilities", "5f000000-0000-5000-8000-000000000001"},
	}
	for _, fixture := range fixtures {
		var active bool
		if err := db.QueryRow(ctx, fmt.Sprintf(`SELECT status = 'active' FROM content.%s WHERE id = $1`, fixture.table), fixture.id).Scan(&active); err != nil {
			t.Fatalf("inspect %s fixture status: %v", fixture.kind, err)
		}
		if !active {
			t.Errorf("%s fixture is not active", fixture.kind)
		}
		var translations int
		if err := db.QueryRow(ctx, `
			SELECT count(*)
			FROM content.dictionary_translations
			WHERE dictionary_kind = $1 AND dictionary_item_id = $2`, fixture.kind, fixture.id).Scan(&translations); err != nil {
			t.Fatalf("count %s fixture translations: %v", fixture.kind, err)
		}
		if translations != 13 {
			t.Errorf("%s fixture translation count = %d, want 13", fixture.kind, translations)
		}
	}
}
