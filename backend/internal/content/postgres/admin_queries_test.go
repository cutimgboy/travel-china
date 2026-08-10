package postgres

import (
	"context"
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
	for _, name := range []string{"one", "two", "three"} {
		if _, err := service.CreateDraft(ctx, actor, poi.CreateDraft{CityID: city, Category: poi.CategoryRestaurant, CuisineID: &cuisine, Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: name}}}); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
	}
	category := poi.CategoryRestaurant
	page, err := service.ListDrafts(ctx, poi.AdminListFilter{CityID: &city, Category: &category, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.NextCursor == "" {
		t.Fatalf("first page = %#v", page)
	}
	next, err := service.ListDrafts(ctx, poi.AdminListFilter{CityID: &city, Category: &category, Limit: 2, Cursor: page.NextCursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(next.Items) != 1 || next.Items[0].ID == page.Items[0].ID || next.Items[0].ID == page.Items[1].ID {
		t.Fatalf("second page repeats: %#v", next)
	}
}

func TestAdminDictionaryAndStatusLogQueriesPage(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata { return poi.RequestMetadata{RequestID: "status-query"} })
	actor := poi.Actor{ID: uuid.New(), Name: "admin"}
	page, err := service.ListDictionaries(ctx, "en", 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.NextCursor == "" {
		t.Fatalf("dictionary first page=%#v", page)
	}
	seen := map[poi.DictionaryKind]bool{}
	for _, v := range page.Items {
		seen[v.Kind] = true
	}
	next, err := service.ListDictionaries(ctx, "en", 100, page.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range next.Items {
		if seen[v.Kind] && v.ID == page.Items[0].ID {
			t.Fatal("dictionary cursor repeated item")
		}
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
	logs, err := service.ListStatusLog(ctx, created.ID, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(logs.Items) != 1 || logs.Items[0].Action != poi.StatusActionUpdated || logs.NextCursor == "" {
		t.Fatalf("logs=%#v", logs)
	}
	older, err := service.ListStatusLog(ctx, created.ID, 1, logs.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	if len(older.Items) != 1 || older.Items[0].Action != poi.StatusActionCreated || older.Items[0].RequestID != "status-query" {
		t.Fatalf("older=%#v", older)
	}
}
