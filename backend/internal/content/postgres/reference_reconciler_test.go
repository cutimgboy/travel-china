package postgres

import (
	"context"
	"strings"
	"testing"
	"time"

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
	reconciler := poi.NewReferenceReconciler(store, 3)

	normal, err := reconciler.Reconcile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if normal.Total != 0 {
		t.Fatalf("normal fixture orphan report = %#v", normal)
	}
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
	assertSoftDeletedTargetsAreInvalid(t, ctx, pool, reconciler, validFamilySamples(report))
}

func validFamilySamples(report poi.OrphanReport) map[poi.OrphanFamily]uuid.UUID {
	result := make(map[poi.OrphanFamily]uuid.UUID, len(report.Families))
	for _, finding := range report.Families {
		if len(finding.SampleIDs) != 0 {
			result[finding.Family] = finding.SampleIDs[0]
		}
	}
	return result
}

func assertSoftDeletedTargetsAreInvalid(t testing.TB, ctx context.Context, pool *pgxpool.Pool, reconciler *poi.ReferenceReconciler, existing map[poi.OrphanFamily]uuid.UUID) {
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
	report, err := reconciler.Reconcile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, finding := range report.Families {
		switch finding.Family {
		case poi.FamilyCity:
			if finding.Count != 2 || !containsUUID(finding.SampleIDs, citySource) || !containsUUID(finding.SampleIDs, existing[poi.FamilyCity]) {
				t.Fatalf("soft-deleted city finding = %#v", finding)
			}
		case poi.FamilyMedia:
			if finding.Count != 2 || !containsUUID(finding.SampleIDs, mediaSource) || !containsUUID(finding.SampleIDs, existing[poi.FamilyMedia]) {
				t.Fatalf("soft-deleted media finding = %#v", finding)
			}
		}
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
