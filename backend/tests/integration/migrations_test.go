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

	applyMigrations(t, ctx, db)
	assertMigrationVersion(t, ctx, db, 5)
	assertDatabaseArchitecture(t, ctx, db)
	assertRowLocalPOIConstraints(t, ctx, db)
	assertDictionaryBaseline(t, ctx, postgres.Pool)
	assertDevelopmentSeed(t, ctx, postgres.Pool)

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

	applyMigrations(t, ctx, db)
	assertMigrationVersion(t, ctx, db, 5)
	assertDatabaseArchitecture(t, ctx, db)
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
			"cities", "dictionary_translations", "poi_cuisines", "poi_embassies",
			"poi_experience_categories", "poi_facilities", "poi_facility_links",
			"poi_import_batches", "poi_import_field_changes", "poi_import_matches",
			"poi_import_records", "poi_media", "poi_media_translations",
			"poi_opening_periods", "poi_publication_versions", "poi_shopping_types",
			"poi_status_log", "poi_translations", "poi_types", "pois",
		},
		"platform": {"audit_log", "jobs", "media_assets", "outbox_events"},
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
		WHERE n.nspname IN ('content', 'platform') AND c.contype = 'f'`).Scan(&foreignKeyCount); err != nil {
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
		WHERE n.nspname IN ('content', 'platform')
		  AND c.relkind = 'r'
		  AND a.attnum > 0
		  AND NOT a.attisdropped
		  AND a.atttypid = 'uuid'::regtype
		  AND a.attname LIKE '%\_id' ESCAPE '\'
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
		kind string
		id   string
	}{
		{"type", "1f000000-0000-5000-8000-000000000001"},
		{"cuisine", "2f000000-0000-5000-8000-000000000001"},
		{"shopping_type", "3f000000-0000-5000-8000-000000000001"},
		{"experience_category", "4f000000-0000-5000-8000-000000000001"},
		{"facility", "5f000000-0000-5000-8000-000000000001"},
	}
	for _, fixture := range fixtures {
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
