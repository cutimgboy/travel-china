package publicapi

import (
	"context"
	"testing"

	generated "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

var _ generated.StrictServerInterface = (*Handler)(nil)

func TestPublicHandlerImplementsGeneratedListAndGetWithActualLocale(t *testing.T) {
	record := publicTransportRecord()
	next := &poi.PublicPOICursor{SortOrder: record.Snapshot.SortOrder, POIID: record.POIID}
	store := &fakePublicPOIStore{record: record, page: poi.PublicPOIPage{Items: []poi.PublicPOI{record}, Next: next}}
	observer := &recordingLocaleFallbackObserver{}
	handler := NewHandler(store, observer)

	limit := generated.Limit(10)
	cursor := generated.Cursor(encodePublicPOICursor(next))
	cityID := openapi_types.UUID(record.Snapshot.CityID)
	category := generated.PoiCategoryRestaurant
	cuisineID := openapi_types.UUID(record.Snapshot.Restaurant.CuisineID)
	facilityID := openapi_types.UUID(record.Snapshot.FacilityIDs[0])
	latitude, longitude, radius := 22.5431, 114.0579, 500
	listResponse, err := handler.ListPois(context.Background(), generated.ListPoisRequestObject{Params: generated.ListPoisParams{
		Limit: &limit, Cursor: &cursor, Locale: generated.Zh, CityId: &cityID,
		Category: &category, CuisineId: &cuisineID, FacilityId: &facilityID,
		Latitude: &latitude, Longitude: &longitude, RadiusMeters: &radius,
	}})
	if err != nil {
		t.Fatalf("ListPois: %v", err)
	}
	list, ok := listResponse.(generated.ListPois200JSONResponse)
	if !ok {
		t.Fatalf("ListPois response = %T, want generated 200", listResponse)
	}
	if len(list.Items) != 1 || list.Items[0].Translation.Locale != generated.Zh || list.Items[0].Translation.Name != "中文名称" {
		t.Fatalf("localized list = %#v", list)
	}
	if list.NextCursor == nil || *list.NextCursor != string(cursor) || list.Limit != 10 {
		t.Fatalf("list pagination = limit:%d next:%v", list.Limit, list.NextCursor)
	}
	filter := store.lastFilter
	if store.listCalls != 1 || filter.Limit != 10 || filter.CityID == nil || *filter.CityID != record.Snapshot.CityID || filter.Category == nil || *filter.Category != poi.CategoryRestaurant || filter.CuisineID == nil || *filter.CuisineID != record.Snapshot.Restaurant.CuisineID || filter.FacilityID == nil || *filter.FacilityID != record.Snapshot.FacilityIDs[0] {
		t.Fatalf("propagated Public filter = %#v", filter)
	}
	if filter.GeoRadius == nil || filter.GeoRadius.Latitude != latitude || filter.GeoRadius.Longitude != longitude || filter.GeoRadius.RadiusMeters != radius || filter.After == nil || *filter.After != *next {
		t.Fatalf("propagated geo/cursor filter = %#v", filter)
	}

	getResponse, err := handler.GetPoi(context.Background(), generated.GetPoiRequestObject{
		PoiId: openapi_types.UUID(record.POIID), Params: generated.GetPoiParams{Locale: generated.Zh},
	})
	if err != nil {
		t.Fatalf("GetPoi: %v", err)
	}
	detail, ok := getResponse.(generated.GetPoi200JSONResponse)
	if !ok {
		t.Fatalf("GetPoi response = %T, want generated 200", getResponse)
	}
	if detail.Id != record.POIID || detail.Translation.Locale != generated.Zh || detail.Translation.Name != "中文名称" {
		t.Fatalf("localized detail = %#v", detail)
	}
	if store.getCalls != 1 || store.lastGetID != record.POIID {
		t.Fatalf("Get store calls/id = %d/%s", store.getCalls, store.lastGetID)
	}
	if len(observer.events) != 0 {
		t.Fatalf("normal locale hit emitted fallbacks: %#v", observer.events)
	}
}

func TestPublicHandlerRecordsObservableEnglishFallbackAndReturnsActualLocale(t *testing.T) {
	translations := append(publicLocaleBundle("en", "Fallback English"), poi.SnapshotTranslation{Locale: "zh", FieldCode: "name", Content: "Incomplete Chinese"})
	record := publicTransportRecord(translations...)
	store := &fakePublicPOIStore{record: record, page: poi.PublicPOIPage{Items: []poi.PublicPOI{record}}}
	observer := &recordingLocaleFallbackObserver{}
	handler := NewHandler(store, observer)

	getResponse, err := handler.GetPoi(context.Background(), generated.GetPoiRequestObject{PoiId: openapi_types.UUID(record.POIID), Params: generated.GetPoiParams{Locale: generated.Zh}})
	if err != nil {
		t.Fatalf("GetPoi fallback: %v", err)
	}
	detail, ok := getResponse.(generated.GetPoi200JSONResponse)
	if !ok || detail.Translation.Locale != generated.En || detail.Translation.Name != "Fallback English" {
		t.Fatalf("GetPoi fallback response = %T %#v", getResponse, getResponse)
	}
	if len(detail.Translations) != 1 || detail.Translations[0].Locale != generated.En || len(detail.Media) != 1 || len(detail.Media[0].Translations) != 1 || detail.Media[0].Translations[0].Locale != generated.En {
		t.Fatalf("fallback response mixed locales: translations=%#v media=%#v", detail.Translations, detail.Media)
	}
	listResponse, err := handler.ListPois(context.Background(), generated.ListPoisRequestObject{Params: generated.ListPoisParams{Locale: generated.Zh}})
	if err != nil {
		t.Fatalf("ListPois fallback: %v", err)
	}
	list, ok := listResponse.(generated.ListPois200JSONResponse)
	if !ok || len(list.Items) != 1 || list.Items[0].Translation.Locale != generated.En {
		t.Fatalf("ListPois fallback response = %T %#v", listResponse, listResponse)
	}
	if len(observer.events) != 2 {
		t.Fatalf("fallback events = %#v, want one observation per returned POI from Get and List", observer.events)
	}
	for _, event := range observer.events {
		if event.POIID != record.POIID || event.Requested != poi.Locale("zh") || event.Actual != poi.Locale("en") {
			t.Fatalf("fallback event = %#v", event)
		}
	}
}

func TestPublicHandlerObservesFallbackWhenRequestedBundleContainsWhitespace(t *testing.T) {
	record := publicTransportRecord()
	setLocalizedBundleField(t, &record, "zh", "description", " \t\n ")
	store := &fakePublicPOIStore{record: record}
	observer := &recordingLocaleFallbackObserver{}
	response, err := NewHandler(store, observer).GetPoi(
		context.Background(),
		generated.GetPoiRequestObject{PoiId: openapi_types.UUID(record.POIID), Params: generated.GetPoiParams{Locale: generated.Zh}},
	)
	if err != nil {
		t.Fatalf("GetPoi whitespace fallback: %v", err)
	}
	detail, ok := response.(generated.GetPoi200JSONResponse)
	if !ok || detail.Translation.Locale != generated.En {
		t.Fatalf("whitespace fallback response = %T %#v, want English 200", response, response)
	}
	if len(observer.events) != 1 || observer.events[0].POIID != record.POIID || observer.events[0].Requested != "zh" || observer.events[0].Actual != "en" {
		t.Fatalf("whitespace fallback events = %#v", observer.events)
	}
}

func TestPublicHandlerRequiresLatitudeLongitudeAndRadiusTogether(t *testing.T) {
	latitude, longitude, radius := 22.5431, 114.0579, 500
	tests := []struct {
		name                string
		latitude, longitude *float64
		radius              *int
	}{
		{name: "latitude only", latitude: &latitude},
		{name: "longitude only", longitude: &longitude},
		{name: "radius only", radius: &radius},
		{name: "latitude longitude", latitude: &latitude, longitude: &longitude},
		{name: "latitude radius", latitude: &latitude, radius: &radius},
		{name: "longitude radius", longitude: &longitude, radius: &radius},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &fakePublicPOIStore{}
			handler := NewHandler(store, &recordingLocaleFallbackObserver{})
			response, err := handler.ListPois(context.Background(), generated.ListPoisRequestObject{Params: generated.ListPoisParams{
				Locale: generated.En, Latitude: test.latitude, Longitude: test.longitude, RadiusMeters: test.radius,
			}})
			if err != nil {
				t.Fatalf("ListPois partial geo returned transport error: %v", err)
			}
			if _, ok := response.(generated.ListPois400ApplicationProblemPlusJSONResponse); !ok {
				t.Fatalf("partial geo response = %T, want generated 400", response)
			}
			if store.listCalls != 0 {
				t.Fatalf("partial geo reached store %d times", store.listCalls)
			}
		})
	}
}
