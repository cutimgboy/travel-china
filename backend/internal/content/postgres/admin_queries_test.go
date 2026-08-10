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
