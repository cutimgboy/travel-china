package postgres

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// These tests define the PublicPOIStore seam. Callers learn only Get/List and
// immutable publication records; PostgreSQL visibility, filtering and keyset
// details remain private to the adapter.
func TestPublicPOIStoreKeepsWorkingDataIsolatedAndExcludesEveryNonPublicState(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewPublicPOIStore(pool)
	actor := poi.Actor{ID: uuid.New(), Name: "Public isolation operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-public-isolation"}
	})

	publishedDraft := createCompletePublicationDraft(t, ctx, service, actor, "Published old")
	firstPublication, err := service.Publish(ctx, actor, poi.PublishCommand{
		POIID: publishedDraft.ID, ExpectedVersion: 1, IdempotencyKey: "public-isolation-first",
	})
	if err != nil {
		t.Fatalf("publish first snapshot: %v", err)
	}
	draftOnly := createCompletePublicationDraft(t, ctx, service, actor, "Imported draft must stay private")
	if draftOnly.Status != poi.StatusDraft {
		t.Fatalf("private fixture status = %s", draftOnly.Status)
	}

	first := mustGetPublicPOI(t, ctx, store, publishedDraft.ID)
	assertPublicSnapshot(t, first, firstPublication.ID, "Published old zh name", 114.0579, "Published old zh cover")
	page := mustListPublicPOIs(t, ctx, store, poi.PublicPOIFilter{Limit: 20})
	assertPublicPOIIDs(t, page, publishedDraft.ID)

	// Mutating the online POI working aggregate must not alter the selected
	// immutable publication until a new publish transaction switches the pointer.
	mutation := publishedDraft.MutationDraft()
	mutation.Location = &poi.GeoPoint{Longitude: 113.9001, Latitude: 22.4001}
	for index := range mutation.Translations {
		if mutation.Translations[index].Locale == "zh" && mutation.Translations[index].FieldCode == "name" {
			mutation.Translations[index].Content = "Working copy new zh name"
		}
	}
	for mediaIndex := range mutation.Media {
		for translationIndex := range mutation.Media[mediaIndex].Translations {
			if mutation.Media[mediaIndex].Translations[translationIndex].Locale == "zh" {
				mutation.Media[mediaIndex].Translations[translationIndex].AltText = "Working copy new zh cover"
			}
		}
	}
	updated, err := service.UpdateDraft(ctx, actor, publishedDraft.ID, 2, mutation)
	if err != nil {
		t.Fatalf("mutate published working aggregate: %v", err)
	}
	if updated.Status != poi.StatusOnline || updated.Version != 3 {
		t.Fatalf("working aggregate after mutation = status:%s version:%d", updated.Status, updated.Version)
	}
	stillFirst := mustGetPublicPOI(t, ctx, store, publishedDraft.ID)
	assertPublicSnapshot(t, stillFirst, firstPublication.ID, "Published old zh name", 114.0579, "Published old zh cover")

	secondPublication, err := service.Publish(ctx, actor, poi.PublishCommand{
		POIID: publishedDraft.ID, ExpectedVersion: 3, IdempotencyKey: "public-isolation-second",
	})
	if err != nil {
		t.Fatalf("republish working aggregate: %v", err)
	}
	second := mustGetPublicPOI(t, ctx, store, publishedDraft.ID)
	assertPublicSnapshot(t, second, secondPublication.ID, "Working copy new zh name", 113.9001, "Working copy new zh cover")
	page = mustListPublicPOIs(t, ctx, store, poi.PublicPOIFilter{Limit: 20})
	assertPublicPOIIDs(t, page, publishedDraft.ID)
	if page.Items[0].PublicationID != secondPublication.ID {
		t.Fatalf("list publication = %s, want current %s", page.Items[0].PublicationID, secondPublication.ID)
	}
	assertPublicationHistoryCount(t, ctx, pool, publishedDraft.ID, 2)

	if _, err := service.Offline(ctx, actor, publishedDraft.ID, 4, "public-isolation-offline"); err != nil {
		t.Fatalf("offline published POI: %v", err)
	}
	assertPublicPOINotFound(t, ctx, store, publishedDraft.ID)
	page = mustListPublicPOIs(t, ctx, store, poi.PublicPOIFilter{Limit: 20})
	assertPublicPOIIDs(t, page)
	assertPublicationHistoryCount(t, ctx, pool, publishedDraft.ID, 3)

	// Keep the POI root online while its current pointer targets the new offline
	// version. A query that joins any historical online row instead of exactly
	// current_publication_id would leak the two old versions here.
	if _, err := pool.Exec(ctx, `UPDATE content.pois SET status='online' WHERE id=$1`, publishedDraft.ID); err != nil {
		t.Fatalf("construct corrupt current-offline fixture: %v", err)
	}
	assertPublicPOINotFound(t, ctx, store, publishedDraft.ID)
	page = mustListPublicPOIs(t, ctx, store, poi.PublicPOIFilter{Limit: 20})
	assertPublicPOIIDs(t, page)

	deletedDraft := createCompletePublicationDraft(t, ctx, service, actor, "Deleted online snapshot")
	if _, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: deletedDraft.ID, ExpectedVersion: 1, IdempotencyKey: "public-isolation-deleted"}); err != nil {
		t.Fatalf("publish deleted fixture: %v", err)
	}
	if err := service.SoftDelete(ctx, actor, deletedDraft.ID, 2); err != nil {
		t.Fatalf("soft-delete published fixture: %v", err)
	}
	assertPublicPOINotFound(t, ctx, store, deletedDraft.ID)
	page = mustListPublicPOIs(t, ctx, store, poi.PublicPOIFilter{Limit: 20})
	assertPublicPOIIDs(t, page)
	assertPublicationHistoryCount(t, ctx, pool, deletedDraft.ID, 1)
}

func TestPublicPOIStoreReturnsOnlyPublishedReferenceAndDeliverableMediaFacts(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewPublicPOIStore(pool)
	actor := poi.Actor{ID: uuid.New(), Name: "Public facts operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-public-facts"}
	})
	draft := createCompletePublicationDraft(t, ctx, service, actor, "Public facts")
	if _, err := service.Publish(ctx, actor, poi.PublishCommand{
		POIID: draft.ID, ExpectedVersion: draft.Version, IdempotencyKey: "public-facts",
	}); err != nil {
		t.Fatalf("publish complete public fixture: %v", err)
	}

	record := mustGetPublicPOI(t, ctx, store, draft.ID)
	if record.City.ID != testShenzhenID || record.City.Names["zh"] != "深圳" {
		t.Fatalf("public city = %#v, want Shenzhen with zh name", record.City)
	}
	if record.CategoryReference == nil || record.CategoryReference.ID != testCuisineID || record.CategoryReference.Names["zh"] != "合成菜系夹具 [zh]" {
		t.Fatalf("public category reference = %#v, want localized cuisine", record.CategoryReference)
	}
	if len(record.Facilities) != 1 || record.Facilities[0].ID != testFacilityID || record.Facilities[0].Names["zh"] != "合成设施夹具 [zh]" {
		t.Fatalf("public facilities = %#v, want localized fixture", record.Facilities)
	}
	asset, ok := record.MediaAssets[testMediaID]
	if !ok || asset.StorageKey != "dev/synthetic/shenzhen-placeholder.svg" || asset.MIMEType != "image/svg+xml" || asset.Width == nil || *asset.Width != 1200 || asset.Height == nil || *asset.Height != 800 {
		t.Fatalf("public media asset = %#v, want governed source metadata", asset)
	}

	if _, err := pool.Exec(ctx, `UPDATE content.cities SET status='offline' WHERE id=$1`, testShenzhenID); err != nil {
		t.Fatalf("offline fixture city: %v", err)
	}
	assertPublicPOINotFound(t, ctx, store, draft.ID)
	if _, err := pool.Exec(ctx, `UPDATE content.cities SET status='online' WHERE id=$1`, testShenzhenID); err != nil {
		t.Fatalf("restore fixture city: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE content.city_translations SET publication_status='draft' WHERE city_id=$1`, testShenzhenID); err != nil {
		t.Fatalf("hide city names: %v", err)
	}
	assertPublicPOINotFound(t, ctx, store, draft.ID)
	if _, err := pool.Exec(ctx, `UPDATE content.city_translations SET publication_status='published' WHERE city_id=$1`, testShenzhenID); err != nil {
		t.Fatalf("restore city names: %v", err)
	}

	for _, test := range []struct {
		name   string
		mutate string
	}{
		{name: "rights pending", mutate: `UPDATE platform.media_assets SET rights_status='pending', publication_status='private' WHERE id=$1`},
		{name: "rights restricted", mutate: `UPDATE platform.media_assets SET rights_status='restricted', publication_status='private' WHERE id=$1`},
		{name: "private", mutate: `UPDATE platform.media_assets SET publication_status='private' WHERE id=$1`},
		{name: "blocked", mutate: `UPDATE platform.media_assets SET publication_status='blocked' WHERE id=$1`},
		{name: "pending", mutate: `UPDATE platform.media_assets SET publication_status='private', processing_status='pending' WHERE id=$1`},
		{name: "failed", mutate: `UPDATE platform.media_assets SET publication_status='private', processing_status='failed' WHERE id=$1`},
		{name: "deleted", mutate: `UPDATE platform.media_assets SET publication_status='private', deleted_at=now(), deleted_by_id=$2 WHERE id=$1`},
	} {
		t.Run(test.name, func(t *testing.T) {
			args := []any{testMediaID}
			if test.name == "deleted" {
				args = append(args, actor.ID)
			}
			if _, err := pool.Exec(ctx, test.mutate, args...); err != nil {
				t.Fatalf("make media %s: %v", test.name, err)
			}
			value := mustGetPublicPOI(t, ctx, store, draft.ID)
			if _, ok := value.MediaAssets[testMediaID]; ok {
				t.Fatalf("%s media remained in public facts: %#v", test.name, value.MediaAssets[testMediaID])
			}
			if _, err := pool.Exec(ctx, `UPDATE platform.media_assets SET rights_status='cleared', publication_status='public', processing_status='ready', deleted_at=NULL, deleted_by_id=NULL WHERE id=$1`, testMediaID); err != nil {
				t.Fatalf("restore governed media: %v", err)
			}
		})
	}
}

func TestPublicPOIStoreAppliesEveryDeclaredDatabaseFilter(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewPublicPOIStore(pool)
	actor := poi.Actor{ID: uuid.New(), Name: "Public filter operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-public-filters"}
	})
	publishedDraft := createCompletePublicationDraft(t, ctx, service, actor, "Filter target")
	if _, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: publishedDraft.ID, ExpectedVersion: 1, IdempotencyKey: "public-filter-target"}); err != nil {
		t.Fatalf("publish filter target: %v", err)
	}
	_ = createCompletePublicationDraft(t, ctx, service, actor, "Private imported draft")

	restaurant := poi.CategoryRestaurant
	attraction := poi.CategoryAttraction
	wrongID := uuid.New()
	tests := []struct {
		name   string
		filter poi.PublicPOIFilter
		want   []uuid.UUID
	}{
		{name: "city matches", filter: poi.PublicPOIFilter{CityID: idPointer(testShenzhenID)}, want: []uuid.UUID{publishedDraft.ID}},
		{name: "city excludes", filter: poi.PublicPOIFilter{CityID: &wrongID}},
		{name: "category matches", filter: poi.PublicPOIFilter{Category: &restaurant}, want: []uuid.UUID{publishedDraft.ID}},
		{name: "category excludes", filter: poi.PublicPOIFilter{Category: &attraction}},
		{name: "cuisine matches", filter: poi.PublicPOIFilter{CuisineID: idPointer(testCuisineID)}, want: []uuid.UUID{publishedDraft.ID}},
		{name: "cuisine excludes", filter: poi.PublicPOIFilter{CuisineID: &wrongID}},
		{name: "facility matches", filter: poi.PublicPOIFilter{FacilityID: idPointer(testFacilityID)}, want: []uuid.UUID{publishedDraft.ID}},
		{name: "facility excludes", filter: poi.PublicPOIFilter{FacilityID: &wrongID}},
		{
			name: "radius matches",
			filter: poi.PublicPOIFilter{GeoRadius: &poi.PublicGeoRadius{
				Latitude: 22.5431, Longitude: 114.0579, RadiusMeters: 100,
			}},
			want: []uuid.UUID{publishedDraft.ID},
		},
		{
			name: "radius excludes",
			filter: poi.PublicPOIFilter{GeoRadius: &poi.PublicGeoRadius{
				Latitude: 22.3000, Longitude: 113.8000, RadiusMeters: 100,
			}},
		},
		{
			name: "all filters compose",
			filter: poi.PublicPOIFilter{
				CityID: idPointer(testShenzhenID), Category: &restaurant,
				CuisineID: idPointer(testCuisineID), FacilityID: idPointer(testFacilityID),
				GeoRadius: &poi.PublicGeoRadius{Latitude: 22.5431, Longitude: 114.0579, RadiusMeters: 100},
			},
			want: []uuid.UUID{publishedDraft.ID},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			test.filter.Limit = 20
			page := mustListPublicPOIs(t, ctx, store, test.filter)
			assertPublicPOIIDs(t, page, test.want...)
		})
	}
}

func TestPublicPOIStorePagesTiedSortOrdersBySortOrderAndPOIID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewPublicPOIStore(pool)
	actor := poi.Actor{ID: uuid.New(), Name: "Public cursor operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-public-cursor"}
	})

	wantIDs := make([]uuid.UUID, 0, 3)
	for index := 0; index < 3; index++ {
		created := createCompletePublicationDraft(t, ctx, service, actor, "Cursor fixture")
		mutation := created.MutationDraft()
		mutation.SortOrder = 7
		updated, err := service.UpdateDraft(ctx, actor, created.ID, 1, mutation)
		if err != nil {
			t.Fatalf("set tied sort order: %v", err)
		}
		if _, err := service.Publish(ctx, actor, poi.PublishCommand{
			POIID: created.ID, ExpectedVersion: updated.Version, IdempotencyKey: "public-cursor-" + created.ID.String(),
		}); err != nil {
			t.Fatalf("publish cursor fixture: %v", err)
		}
		wantIDs = append(wantIDs, created.ID)
	}
	sort.Slice(wantIDs, func(i, j int) bool { return wantIDs[i].String() < wantIDs[j].String() })

	first := mustListPublicPOIs(t, ctx, store, poi.PublicPOIFilter{Limit: 2})
	assertPublicPOIIDs(t, first, wantIDs[0], wantIDs[1])
	if first.Next == nil || first.Next.SortOrder != 7 || first.Next.POIID != wantIDs[1] {
		t.Fatalf("first next cursor = %#v, want (7,%s)", first.Next, wantIDs[1])
	}
	second := mustListPublicPOIs(t, ctx, store, poi.PublicPOIFilter{Limit: 2, After: first.Next})
	assertPublicPOIIDs(t, second, wantIDs[2])
	if second.Next != nil {
		t.Fatalf("last page next cursor = %#v, want nil", second.Next)
	}
}

func TestPublicPOIStoreRejectsUnsupportedSnapshotSchema(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewPublicPOIStore(pool)
	poiID := uuid.New()
	publicationID := uuid.New()
	if _, err := pool.Exec(ctx, `
		INSERT INTO content.pois (
			id,city_id,poi_category,status,version,current_publication_id
		) VALUES ($1,$2,'restaurant','online',1,$3)`, poiID, testShenzhenID, publicationID); err != nil {
		t.Fatalf("insert unsupported snapshot POI root: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO content.poi_publication_versions (
			id,poi_id,publication_number,source_poi_version,schema_version,
			publication_status,city_id,poi_category,sort_order,snapshot,request_id
		) VALUES (
			$3,$1,1,1,2,'online',$2,'restaurant',0,
			jsonb_build_object('schemaVersion',2,'poiId',$1::uuid::text),
			'unsupported-public-schema'
		)`, poiID, testShenzhenID, publicationID); err != nil {
		t.Fatalf("insert unsupported snapshot fixture: %v", err)
	}

	if _, err := store.Get(ctx, poiID); err == nil {
		t.Fatal("unsupported public snapshot schema decoded successfully")
	}
	if _, err := store.List(ctx, poi.PublicPOIFilter{Limit: 20}); err == nil {
		t.Fatal("list decoded unsupported public snapshot schema successfully")
	}
}

func TestPublicPOIStoreRejectsNilPublicationID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	allowPublicationSnapshotCorruption(t, ctx, pool)
	store := NewPublicPOIStore(pool)
	actor := poi.Actor{ID: uuid.New(), Name: "Nil publication operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-nil-publication"}
	})
	draft := createCompletePublicationDraft(t, ctx, service, actor, "Nil publication")
	publication, err := service.Publish(ctx, actor, poi.PublishCommand{
		POIID: draft.ID, ExpectedVersion: draft.Version, IdempotencyKey: "nil-publication",
	})
	if err != nil {
		t.Fatalf("publish fixture: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE content.poi_publication_versions SET id=$2 WHERE id=$1`, publication.ID, uuid.Nil); err != nil {
		t.Fatalf("corrupt publication identity: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE content.pois SET current_publication_id=$2 WHERE id=$1`, draft.ID, uuid.Nil); err != nil {
		t.Fatalf("point POI at nil publication: %v", err)
	}

	if _, err := store.Get(ctx, draft.ID); err == nil {
		t.Fatal("Get returned a public record with a nil publication ID")
	}
	if _, err := store.List(ctx, poi.PublicPOIFilter{Limit: 20}); err == nil {
		t.Fatal("List returned a public record with a nil publication ID")
	}
}

func TestPublicPOIStoreRejectsCorruptSnapshotAgainstTypedPublicationMetadata(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	allowPublicationSnapshotCorruption(t, ctx, pool)
	store := NewPublicPOIStore(pool)
	actor := poi.Actor{ID: uuid.New(), Name: "Public integrity operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-public-integrity"}
	})
	draft := createCompletePublicationDraft(t, ctx, service, actor, "Integrity fixture")
	publication, err := service.Publish(ctx, actor, poi.PublishCommand{
		POIID: draft.ID, ExpectedVersion: draft.Version, IdempotencyKey: "public-integrity",
	})
	if err != nil {
		t.Fatalf("publish integrity fixture: %v", err)
	}
	var original string
	if err := pool.QueryRow(ctx, `SELECT snapshot::text FROM content.poi_publication_versions WHERE id=$1`, publication.ID).Scan(&original); err != nil {
		t.Fatalf("load original snapshot: %v", err)
	}

	tests := []struct {
		name   string
		mutate string
		args   []any
	}{
		{
			name:   "city identity differs from typed city",
			mutate: `snapshot=jsonb_set(snapshot,'{cityId}',to_jsonb($2::text))`,
			args:   []any{uuid.New().String()},
		},
		{
			name:   "category differs from typed category",
			mutate: `snapshot=jsonb_set(snapshot,'{category}',to_jsonb('attraction'::text))`,
		},
		{
			name:   "coordinates differ from typed PostGIS location",
			mutate: `snapshot=jsonb_set(snapshot,'{location,longitude}',to_jsonb(113.1::double precision))`,
		},
		{
			name:   "sort order differs from typed sort order",
			mutate: `snapshot=jsonb_set(snapshot,'{sortOrder}',to_jsonb(99::integer))`,
		},
		{
			name:   "snapshot version differs from source POI version",
			mutate: `snapshot=jsonb_set(snapshot,'{version}',to_jsonb(99::bigint))`,
		},
		{
			name:   "multiple category projections",
			mutate: `snapshot=snapshot || jsonb_build_object('attraction',jsonb_build_object('typeId',$2::uuid::text))`,
			args:   []any{uuid.New()},
		},
		{
			name:   "missing active category projection",
			mutate: `snapshot=snapshot - 'restaurant'`,
		},
		{
			name:   "active category projection has empty dictionary id",
			mutate: `snapshot=jsonb_set(snapshot,'{restaurant,cuisineId}',to_jsonb('00000000-0000-0000-0000-000000000000'::text))`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := pool.Exec(ctx, `UPDATE content.poi_publication_versions SET snapshot=$2::jsonb WHERE id=$1`, publication.ID, original); err != nil {
				t.Fatalf("restore snapshot: %v", err)
			}
			args := append([]any{publication.ID}, test.args...)
			if _, err := pool.Exec(ctx, `UPDATE content.poi_publication_versions SET `+test.mutate+` WHERE id=$1`, args...); err != nil {
				t.Fatalf("corrupt snapshot: %v", err)
			}
			if _, err := store.Get(ctx, draft.ID); err == nil {
				t.Fatal("Get decoded corrupt public snapshot")
			}
		})
	}
}

func TestPublicPOIStoreDoesNotReturnSnapshotThatDisagreesWithTypedFilters(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	allowPublicationSnapshotCorruption(t, ctx, pool)
	store := NewPublicPOIStore(pool)
	actor := poi.Actor{ID: uuid.New(), Name: "Public filter integrity operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-public-filter-integrity"}
	})
	draft := createCompletePublicationDraft(t, ctx, service, actor, "Filter integrity fixture")
	publication, err := service.Publish(ctx, actor, poi.PublishCommand{
		POIID: draft.ID, ExpectedVersion: draft.Version, IdempotencyKey: "public-filter-integrity",
	})
	if err != nil {
		t.Fatalf("publish filter integrity fixture: %v", err)
	}
	var original string
	if err := pool.QueryRow(ctx, `SELECT snapshot::text FROM content.poi_publication_versions WHERE id=$1`, publication.ID).Scan(&original); err != nil {
		t.Fatalf("load original snapshot: %v", err)
	}
	restaurant := poi.CategoryRestaurant
	tests := []struct {
		name   string
		mutate string
		filter poi.PublicPOIFilter
	}{
		{
			name: "city", mutate: `snapshot=jsonb_set(snapshot,'{cityId}',to_jsonb($2::text))`,
			filter: poi.PublicPOIFilter{CityID: idPointer(testShenzhenID), Limit: 20},
		},
		{
			name: "category", mutate: `snapshot=jsonb_set(snapshot,'{category}',to_jsonb('attraction'::text))`,
			filter: poi.PublicPOIFilter{Category: &restaurant, Limit: 20},
		},
		{
			name: "coordinates", mutate: `snapshot=jsonb_set(snapshot,'{location,longitude}',to_jsonb(113.1::double precision))`,
			filter: poi.PublicPOIFilter{GeoRadius: &poi.PublicGeoRadius{Latitude: 22.5431, Longitude: 114.0579, RadiusMeters: 100}, Limit: 20},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := pool.Exec(ctx, `UPDATE content.poi_publication_versions SET snapshot=$2::jsonb WHERE id=$1`, publication.ID, original); err != nil {
				t.Fatalf("restore snapshot: %v", err)
			}
			args := []any{publication.ID}
			if test.name == "city" {
				args = append(args, uuid.New().String())
			}
			if _, err := pool.Exec(ctx, `UPDATE content.poi_publication_versions SET `+test.mutate+` WHERE id=$1`, args...); err != nil {
				t.Fatalf("corrupt snapshot: %v", err)
			}
			if _, err := store.List(ctx, test.filter); err == nil {
				t.Fatal("List returned snapshot inconsistent with its typed filter columns")
			}
		})
	}
}

func mustGetPublicPOI(t *testing.T, ctx context.Context, store poi.PublicPOIStore, id uuid.UUID) poi.PublicPOI {
	t.Helper()
	value, err := store.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get public POI %s: %v", id, err)
	}
	return value
}

func mustListPublicPOIs(t *testing.T, ctx context.Context, store poi.PublicPOIStore, filter poi.PublicPOIFilter) poi.PublicPOIPage {
	t.Helper()
	page, err := store.List(ctx, filter)
	if err != nil {
		t.Fatalf("List public POIs: %v", err)
	}
	return page
}

func assertPublicPOINotFound(t *testing.T, ctx context.Context, store poi.PublicPOIStore, id uuid.UUID) {
	t.Helper()
	if _, err := store.Get(ctx, id); !hasDomainCode(err, poi.CodeReferenceNotFound) {
		t.Fatalf("Get hidden POI %s error = %v, want %s", id, err, poi.CodeReferenceNotFound)
	}
}

func assertPublicSnapshot(t *testing.T, value poi.PublicPOI, publicationID uuid.UUID, name string, longitude float64, alt string) {
	t.Helper()
	if value.PublicationID != publicationID || value.Snapshot.POIID != value.POIID {
		t.Fatalf("public publication identity = %#v, want publication %s", value, publicationID)
	}
	if got := snapshotTranslation(value.Snapshot, "zh", "name"); got != name {
		t.Fatalf("public zh name = %q, want %q", got, name)
	}
	if value.Snapshot.Location.Longitude != longitude {
		t.Fatalf("public longitude = %f, want %f", value.Snapshot.Location.Longitude, longitude)
	}
	if got := snapshotCoverAlt(value.Snapshot, "zh"); got != alt {
		t.Fatalf("public zh cover alt = %q, want %q", got, alt)
	}
}

func snapshotTranslation(snapshot poi.SnapshotV1, locale, field string) string {
	for _, translation := range snapshot.Translations {
		if string(translation.Locale) == locale && translation.FieldCode == field {
			return translation.Content
		}
	}
	return ""
}

func snapshotCoverAlt(snapshot poi.SnapshotV1, locale string) string {
	for _, media := range snapshot.Media {
		if media.Purpose != "cover" {
			continue
		}
		for _, translation := range media.Translations {
			if string(translation.Locale) == locale {
				return translation.AltText
			}
		}
	}
	return ""
}

func assertPublicPOIIDs(t *testing.T, page poi.PublicPOIPage, want ...uuid.UUID) {
	t.Helper()
	if len(page.Items) != len(want) {
		t.Fatalf("public page IDs = %v, want %v", publicPOIIDs(page.Items), want)
	}
	for index := range want {
		if page.Items[index].POIID != want[index] {
			t.Fatalf("public page IDs = %v, want %v", publicPOIIDs(page.Items), want)
		}
	}
}

func publicPOIIDs(values []poi.PublicPOI) []uuid.UUID {
	result := make([]uuid.UUID, len(values))
	for index := range values {
		result[index] = values[index].POIID
	}
	return result
}

func assertPublicationHistoryCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, poiID uuid.UUID, want int) {
	t.Helper()
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_publication_versions WHERE poi_id=$1`, poiID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != want {
		t.Fatalf("publication history rows = %d, want %d", count, want)
	}
}

func allowPublicationSnapshotCorruption(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	const trigger = "poi_publication_versions_append_only"
	if _, err := pool.Exec(ctx, `ALTER TABLE content.poi_publication_versions DISABLE TRIGGER `+trigger); err != nil {
		t.Fatalf("disable append-only trigger for corruption fixture: %v", err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), `ALTER TABLE content.poi_publication_versions ENABLE TRIGGER `+trigger); err != nil {
			t.Errorf("restore publication append-only trigger: %v", err)
		}
	})
}
