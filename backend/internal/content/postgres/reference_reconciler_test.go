package postgres

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/tests/fixtures"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestReferenceStoreFindsEverySupportedFamilyWithoutGuessingUnknownKinds(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewReferenceStore(pool)
	reconciler := poi.NewReferenceReconciler(store, 10)

	normal, err := reconciler.Reconcile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if normal.Total != 0 {
		t.Fatalf("normal fixture orphan report = %#v", normal)
	}
	assertRetainedHistoryIsNotOrphaned(t, ctx, pool, reconciler)
	expected := fixtures.InjectReferenceOrphans(t, ctx, pool, testShenzhenID)
	report, err := reconciler.Reconcile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	expectedTotal := 0
	for _, samples := range expected {
		expectedTotal += len(samples)
	}
	if report.Total != int64(expectedTotal) || len(report.Families) != len(expected) {
		t.Fatalf("orphan totals = total:%d families:%d, want %d/%d; report=%#v", report.Total, len(report.Families), expectedTotal, len(expected), report)
	}
	for _, finding := range report.Families {
		want, ok := expected[finding.Family]
		if !ok {
			t.Fatalf("unexpected family %#v", finding)
		}
		if finding.Count != int64(len(want)) || len(finding.SampleIDs) != len(want) {
			t.Fatalf("family %s = %#v, want samples %v", finding.Family, finding, want)
		}
		for _, id := range want {
			if !containsUUID(finding.SampleIDs, id) {
				t.Fatalf("family %s samples = %v, missing %s", finding.Family, finding.SampleIDs, id)
			}
		}
		delete(expected, finding.Family)
	}
	if len(expected) != 0 {
		t.Fatalf("missing families = %#v", expected)
	}
}

func assertRetainedHistoryIsNotOrphaned(t testing.TB, ctx context.Context, pool *pgxpool.Pool, reconciler *poi.ReferenceReconciler) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Microsecond)
	deletedCity, citySource, actor := uuid.New(), uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.cities (id,code,country_code,timezone,status,version,deleted_by_id,created_at,updated_at,deleted_at) VALUES ($1,$2,'CN','UTC','offline',1,$3,$4,$4,$4)`, deletedCity, "deleted_"+strings.ReplaceAll(deletedCity.String(), "-", ""), actor, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO content.pois (id,city_id,poi_category,status,version,created_at,updated_at) VALUES ($1,$2,'attraction','draft',1,$3,$3)`, citySource, deletedCity, now); err != nil {
		t.Fatal(err)
	}
	deletedMedia, mediaSource := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO platform.media_assets (id,storage_key,mime_type,byte_size,sha256,rights_status,publication_status,processing_status,version,deleted_by_id,created_at,updated_at,deleted_at) VALUES ($1,$2,'image/png',1,$3,'pending','private','ready',1,$4,$5,$5,$5)`, deletedMedia, "deleted/"+deletedMedia.String(), strings.Repeat("a", 64), actor, now); err != nil {
		t.Fatal(err)
	}
	validPOI := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.pois (id,city_id,poi_category,status,version,created_at,updated_at) VALUES ($1,$2,'attraction','draft',1,$3,$3)`, validPOI, testShenzhenID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_media (id,poi_id,media_asset_id,purpose,sort_order,created_at) VALUES ($1,$2,$3,'gallery',0,$4)`, mediaSource, validPOI, deletedMedia, now); err != nil {
		t.Fatal(err)
	}
	legacyBatch, legacyJob := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO platform.jobs (id,kind,dedupe_key,payload,status,max_attempts,available_at,created_at,updated_at) VALUES ($1,'poi_import.process',$2,$3,'succeeded',1,$4,$4,$4)`, legacyJob, legacyBatch.String()+":v1", `{"batchId":"`+legacyBatch.String()+`"}`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches (id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,job_id,status,version,created_at,updated_at) VALUES ($1,'legacy','legacy.xlsx',$2,1,$3,'crawler_spreadsheet','unverified','UTC','v1','v1','v1',$4,'ready_for_review',1,$5,$5)`, legacyBatch, strings.Repeat("98", 32), importing.XLSXContentType, legacyJob, now); err != nil {
		t.Fatal(err)
	}
	report, err := reconciler.Reconcile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.Total != 0 || len(report.Families) != 0 {
		t.Fatalf("retained soft-delete/inactive/legacy history reported as orphan: %#v", report)
	}
}

func containsUUID(values []uuid.UUID, target uuid.UUID) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
