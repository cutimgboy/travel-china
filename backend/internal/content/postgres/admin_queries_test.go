package postgres

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

// This catches loss of a page boundary, a filter being ignored, or a cursor
// that repeats a prior item.
func TestAdminPOIQueriesFilterAndAdvancePages(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata { return poi.RequestMetadata{RequestID: "admin-query"} })
	actor := poi.Actor{ID: uuid.New(), Name: "admin"}
	city := insertCity(t, ctx, pool, "admin-query-city")
	cuisine := insertCuisine(t, ctx, pool, "admin_cuisine")
	matching := make([]poi.POI, 0, 3)
	for index, name := range []string{"one", "two", "three"} {
		value, err := service.CreateDraft(ctx, actor, poi.CreateDraft{CityID: city, Category: poi.CategoryRestaurant, CuisineID: &cuisine, SortOrder: []int32{2, 1, 1}[index], Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: name}}})
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		matching = append(matching, value)
	}
	otherCity := insertCity(t, ctx, pool, "admin-query-other-city")
	if _, err := service.CreateDraft(ctx, actor, poi.CreateDraft{CityID: otherCity, Category: poi.CategoryRestaurant, CuisineID: &cuisine, SortOrder: 0, Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: "wrong city"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateDraft(ctx, actor, poi.CreateDraft{CityID: city, Category: poi.CategoryAttraction, SortOrder: 0, Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: "wrong category"}}}); err != nil {
		t.Fatal(err)
	}
	wrongStatus, err := service.CreateDraft(ctx, actor, poi.CreateDraft{CityID: city, Category: poi.CategoryRestaurant, CuisineID: &cuisine, SortOrder: 0, Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: "wrong status"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE content.pois SET status = 'offline' WHERE id = $1`, wrongStatus.ID); err != nil {
		t.Fatal(err)
	}
	category := poi.CategoryRestaurant
	status := poi.StatusDraft
	page, err := service.ListDrafts(ctx, actor, poi.AdminListFilter{CityID: &city, Category: &category, Status: &status, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.Next == nil {
		t.Fatalf("first page = %#v", page)
	}
	next, err := service.ListDrafts(ctx, actor, poi.AdminListFilter{CityID: &city, Category: &category, Status: &status, Limit: 2, After: page.Next})
	if err != nil {
		t.Fatal(err)
	}
	got := append(append([]poi.POI(nil), page.Items...), next.Items...)
	sort.Slice(matching, func(i, j int) bool {
		if matching[i].SortOrder != matching[j].SortOrder {
			return matching[i].SortOrder < matching[j].SortOrder
		}
		return matching[i].ID.String() < matching[j].ID.String()
	})
	if len(got) != len(matching) {
		t.Fatalf("cross-page items = %d, want %d: %#v", len(got), len(matching), got)
	}
	for index := range matching {
		if got[index].ID != matching[index].ID || got[index].SortOrder != matching[index].SortOrder {
			t.Fatalf("cross-page key %d = (%d,%s), want (%d,%s)", index, got[index].SortOrder, got[index].ID, matching[index].SortOrder, matching[index].ID)
		}
	}
}

func TestAdminPOIManagementFiltersOverviewAndUpdatedAtCursor(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	fixtureNow := time.Date(2026, time.August, 11, 8, 0, 0, 0, time.UTC)
	service := NewPOIService(pool, uuid.New, func() time.Time { return fixtureNow }, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "admin-management-query"}
	})
	actor := poi.Actor{ID: uuid.New(), Name: "admin"}
	city := insertCity(t, ctx, pool, "admin-management-city")
	cuisine := insertCuisine(t, ctx, pool, "admin_management_cuisine")
	facility := insertFacility(t, ctx, pool, "admin_management")

	completeTranslations := make([]poi.TranslationInput, 0, len(poi.RequiredLocales)*5)
	for _, locale := range poi.RequiredLocales {
		for _, field := range []string{"name", "description", "address", "seo_title", "seo_description"} {
			content := string(locale) + " " + field
			if locale == "en" && field == "name" {
				content = "Forbidden City Complete"
			}
			completeTranslations = append(completeTranslations, poi.TranslationInput{Locale: string(locale), FieldCode: field, Content: content})
		}
	}
	complete, err := service.CreateDraft(ctx, actor, poi.CreateDraft{CityID: city, Category: poi.CategoryRestaurant, CuisineID: &cuisine, FacilityIDs: []uuid.UUID{facility}, SortOrder: 20, Translations: completeTranslations})
	if err != nil {
		t.Fatal(err)
	}
	missing, err := service.CreateDraft(ctx, actor, poi.CreateDraft{CityID: city, Category: poi.CategoryRestaurant, CuisineID: &cuisine, FacilityIDs: []uuid.UUID{facility}, SortOrder: 10, Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: "forbidden city incomplete"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE content.pois SET status='offline', updated_at=$2 WHERE id=$1`, missing.ID, fixtureNow.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE content.pois SET updated_at=$2 WHERE id=$1`, complete.ID, fixtureNow.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	status := poi.StatusDraft
	page, err := service.ListDrafts(ctx, actor, poi.AdminListFilter{Keyword: "  FoRbIdDeN  ", DictionaryID: &cuisine, FacilityID: &facility, Status: &status, Sort: poi.AdminSortUpdatedAt, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != complete.ID {
		t.Fatalf("status-filtered page = %#v", page)
	}
	if page.Overview.All != 2 || page.Overview.Draft != 1 || page.Overview.Online != 0 || page.Overview.Offline != 1 || page.Overview.TranslationMissing != 1 {
		t.Fatalf("overview = %#v", page.Overview)
	}

	first, err := service.ListDrafts(ctx, actor, poi.AdminListFilter{Keyword: "forbidden", DictionaryID: &cuisine, FacilityID: &facility, Sort: poi.AdminSortUpdatedAt, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 1 || first.Items[0].ID != missing.ID || first.Next == nil || first.Next.Sort != poi.AdminSortUpdatedAt {
		t.Fatalf("updatedAt first page = %#v", first)
	}
	second, err := service.ListDrafts(ctx, actor, poi.AdminListFilter{Keyword: "forbidden", DictionaryID: &cuisine, FacilityID: &facility, Sort: poi.AdminSortUpdatedAt, Limit: 1, After: first.Next})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].ID != complete.ID || second.Next != nil {
		t.Fatalf("updatedAt second page = %#v", second)
	}

	byID, err := service.ListDrafts(ctx, actor, poi.AdminListFilter{Keyword: complete.ID.String()[0:12], Limit: 10})
	if err != nil || len(byID.Items) != 1 || byID.Items[0].ID != complete.ID {
		t.Fatalf("ID keyword page/error = %#v/%v", byID, err)
	}
}

func TestAdminDictionaryAndStatusLogQueriesPage(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata { return poi.RequestMetadata{RequestID: "status-query"} })
	actor := poi.Actor{ID: uuid.New(), Name: "admin"}
	sharedID := uuid.MustParse("6f000000-0000-5000-8000-000000000099")
	statements := []string{
		`INSERT INTO content.poi_types (id, poi_category, code, status, sort_order) VALUES ($1, 'attraction', 'shared_type', 'active', 0)`,
		`INSERT INTO content.poi_cuisines (id, code, status, sort_order) VALUES ($1, 'shared_cuisine', 'active', 0)`,
		`INSERT INTO content.poi_shopping_types (id, code, status, sort_order) VALUES ($1, 'shared_shopping', 'active', 0)`,
		`INSERT INTO content.poi_experience_categories (id, code, status, sort_order) VALUES ($1, 'shared_experience', 'active', 0)`,
		`INSERT INTO content.poi_facilities (id, code, icon, status, sort_order) VALUES ($1, 'shared_facility', 'shared', 'active', 0)`,
	}
	for _, statement := range statements {
		if _, err := pool.Exec(ctx, statement, sharedID); err != nil {
			t.Fatal(err)
		}
	}
	page, err := service.ListDictionaries(ctx, actor, "en", 7, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 7 || page.Next == nil {
		t.Fatalf("dictionary first page=%#v", page)
	}
	all := append([]poi.DictionaryEntry(nil), page.Items...)
	for after := page.Next; after != nil; {
		next, err := service.ListDictionaries(ctx, actor, "en", 7, after)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, next.Items...)
		after = next.Next
	}
	sharedKinds := map[poi.DictionaryKind]bool{}
	seenKeys := map[string]bool{}
	for _, value := range all {
		key := string(value.Kind) + "/" + value.ID.String()
		if seenKeys[key] {
			t.Fatalf("dictionary cursor repeated key %s", key)
		}
		seenKeys[key] = true
		if value.ID == sharedID {
			sharedKinds[value.Kind] = true
		}
	}
	if len(sharedKinds) != 5 {
		t.Fatalf("shared dictionary UUID appeared in %d kinds, want 5: %v", len(sharedKinds), sharedKinds)
	}
	created, err := service.CreateDraft(ctx, actor, poi.CreateDraft{CityID: testShenzhenID, Category: poi.CategoryAttraction, Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: "status page"}}})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := service.UpdateDraft(ctx, actor, created.ID, created.Version, poi.UpdateDraft{CityID: testShenzhenID, Category: poi.CategoryAttraction, Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: "status page two"}}})
	if err != nil {
		t.Fatal(err)
	}
	_ = updated
	logs, err := service.ListStatusLog(ctx, actor, created.ID, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs.Items) != 1 || logs.Items[0].Action != poi.StatusActionUpdated || logs.Next == nil {
		t.Fatalf("logs=%#v", logs)
	}
	older, err := service.ListStatusLog(ctx, actor, created.ID, 1, logs.Next)
	if err != nil {
		t.Fatal(err)
	}
	if len(older.Items) != 1 || older.Items[0].Action != poi.StatusActionCreated || older.Items[0].RequestID != "status-query" {
		t.Fatalf("older=%#v", older)
	}
}

func TestAdminEditorReferencesEligibilityFallbackAndPagination(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "editor-references"}
	})
	actor := poi.Actor{ID: uuid.New(), Name: "admin"}

	publishedCity := insertCity(t, ctx, pool, "editor_ref_published")
	draftNameCity := insertCity(t, ctx, pool, "editor_ref_fallback")
	offlineCity := insertCity(t, ctx, pool, "editor_ref_offline")
	deletedCity := insertCity(t, ctx, pool, "editor_ref_deleted")
	if _, err := pool.Exec(ctx, `UPDATE content.cities SET status='online' WHERE id=ANY($1)`, []uuid.UUID{publishedCity, draftNameCity}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE content.cities SET status='offline', deleted_at=now(), deleted_by_id=$2 WHERE id=$1`, deletedCity, actor.ID); err != nil {
		t.Fatal(err)
	}
	for _, translation := range []struct {
		cityID uuid.UUID
		name   string
		status string
	}{
		{cityID: publishedCity, name: "Published editor city", status: "published"},
		{cityID: draftNameCity, name: "Draft name must not leak", status: "draft"},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO content.city_translations (id,city_id,locale,name,publication_status) VALUES ($1,$2,'en',$3,$4)`, uuid.New(), translation.cityID, translation.name, translation.status); err != nil {
			t.Fatal(err)
		}
	}

	eligibleMedia := insertMedia(t, ctx, pool, "editor-reference-eligible")
	rightsPendingMedia := insertMedia(t, ctx, pool, "editor-reference-rights-pending")
	privateMedia := insertMedia(t, ctx, pool, "editor-reference-private")
	processingMedia := insertMedia(t, ctx, pool, "editor-reference-processing")
	deletedMedia := insertMedia(t, ctx, pool, "editor-reference-deleted")
	if _, err := pool.Exec(ctx, `UPDATE platform.media_assets SET rights_status='cleared', rights_source='test', rights_confirmed_at=now(), publication_status='public', processing_status='ready' WHERE id=$1`, eligibleMedia); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE platform.media_assets SET rights_status='cleared', rights_source='test', rights_confirmed_at=now() WHERE id=ANY($1)`, []uuid.UUID{privateMedia, processingMedia, deletedMedia}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE platform.media_assets SET processing_status='pending' WHERE id=$1`, processingMedia); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE platform.media_assets SET deleted_at=now(), deleted_by_id=$2 WHERE id=$1`, deletedMedia, actor.ID); err != nil {
		t.Fatal(err)
	}

	all := make([]poi.EditorReference, 0)
	seen := map[string]bool{}
	var after *poi.EditorReferenceCursor
	for {
		page, err := service.ListEditorReferences(ctx, actor, "en", 2, after)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range page.Items {
			key := string(item.Kind) + "/" + item.ID.String()
			if seen[key] {
				t.Fatalf("editor-reference cursor repeated %s", key)
			}
			seen[key] = true
			all = append(all, item)
		}
		if page.Next == nil {
			break
		}
		after = page.Next
	}

	byID := make(map[uuid.UUID]poi.EditorReference, len(all))
	for _, item := range all {
		byID[item.ID] = item
	}
	if byID[publishedCity].Name != "Published editor city" {
		t.Fatalf("published locale name = %q", byID[publishedCity].Name)
	}
	if byID[draftNameCity].Name != "editor_ref_fallback" {
		t.Fatalf("draft locale fallback = %q, want city code", byID[draftNameCity].Name)
	}
	if _, ok := byID[eligibleMedia]; !ok {
		t.Fatal("eligible media missing from editor references")
	}
	for name, id := range map[string]uuid.UUID{
		"offline city": offlineCity, "deleted city": deletedCity,
		"rights-pending media": rightsPendingMedia, "private media": privateMedia,
		"processing media": processingMedia, "deleted media": deletedMedia,
	} {
		if _, ok := byID[id]; ok {
			t.Fatalf("ineligible %s appeared in editor references", name)
		}
	}

	lastCity := -1
	for index, item := range all {
		if item.Kind == poi.EditorReferenceCity {
			lastCity = index
		}
	}
	if lastCity < 0 || lastCity+1 >= len(all) || all[lastCity+1].Kind != poi.EditorReferenceMediaAsset {
		t.Fatalf("editor references do not cross city to media boundary: %#v", all)
	}
	boundary, err := service.ListEditorReferences(ctx, actor, "en", 1, &poi.EditorReferenceCursor{Kind: all[lastCity].Kind, ID: all[lastCity].ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(boundary.Items) != 1 || boundary.Items[0] != all[lastCity+1] {
		t.Fatalf("city-to-media cursor page = %#v, want %#v", boundary.Items, all[lastCity+1])
	}
}
