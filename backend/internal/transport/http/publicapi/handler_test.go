package publicapi

import (
	"context"
	"net/http/httptest"
	"testing"

	generated "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

var _ generated.StrictServerInterface = (*Handler)(nil)

func TestPublicHandlerMapsLocalizedDeliveryDTOs(t *testing.T) {
	record := publicTransportRecord()
	next := &poi.PublicPOICursor{SortOrder: record.Snapshot.SortOrder, POIID: record.POIID}
	store := &fakePublicPOIStore{record: record, page: poi.PublicPOIPage{Items: []poi.PublicPOI{record}, Next: next}}
	handler := NewHandler(store, fakePublicMediaURLResolver{}, &recordingLocaleFallbackObserver{})
	listResponse, err := handler.ListPois(context.Background(), generated.ListPoisRequestObject{Params: generated.ListPoisParams{Locale: generated.Zh}})
	if err != nil {
		t.Fatal(err)
	}
	list, ok := listResponse.(generated.ListPois200JSONResponse)
	if !ok || len(list.Body.Items) != 1 || list.Body.Items[0].Locale != generated.Zh || list.Body.Items[0].City.Name != "深圳" {
		t.Fatalf("list = %T %#v", listResponse, listResponse)
	}
	getResponse, err := handler.GetPoi(context.Background(), generated.GetPoiRequestObject{PoiId: openapi_types.UUID(record.POIID), Params: generated.GetPoiParams{Locale: generated.Zh}})
	if err != nil {
		t.Fatal(err)
	}
	detail, ok := getResponse.(generated.GetPoi200JSONResponse)
	if !ok || detail.Body.Locale != generated.Zh || detail.Body.Name != "中文名称" || detail.Body.Cover == nil {
		t.Fatalf("detail = %T %#v", getResponse, getResponse)
	}
}

func TestPublicHandlerRecordsEnglishFallbackActualLocale(t *testing.T) {
	record := publicTransportRecord()
	for _, field := range []string{"name", "description", "address", "seo_title", "seo_description"} {
		setLocalizedBundleField(t, &record, "zh", field, " ")
	}
	observer := &recordingLocaleFallbackObserver{}
	response, err := NewHandler(&fakePublicPOIStore{record: record}, fakePublicMediaURLResolver{}, observer).GetPoi(context.Background(), generated.GetPoiRequestObject{PoiId: openapi_types.UUID(record.POIID), Params: generated.GetPoiParams{Locale: generated.Zh}})
	if err != nil {
		t.Fatal(err)
	}
	detail, ok := response.(generated.GetPoi200JSONResponse)
	if !ok || detail.Body.Locale != generated.En || len(observer.events) != 1 || observer.events[0].Actual != "en" {
		t.Fatalf("response=%T %#v events=%#v", response, response, observer.events)
	}
}

func TestPublicHandlerWritesActualContentLanguageForDetail(t *testing.T) {
	record := publicTransportRecord()
	removePublicLocaleBundle(t, &record, "zh")
	response, err := NewHandler(&fakePublicPOIStore{record: record}, fakePublicMediaURLResolver{}, nil).GetPoi(context.Background(), generated.GetPoiRequestObject{PoiId: openapi_types.UUID(record.POIID), Params: generated.GetPoiParams{Locale: generated.Zh}})
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	if err := response.VisitGetPoiResponse(recorder); err != nil {
		t.Fatal(err)
	}
	if got := recorder.Header().Get("Content-Language"); got != "en" {
		t.Fatalf("Content-Language = %q, want en", got)
	}
}

func TestPublicHandlerWritesOrderedDistinctActualContentLanguagesForList(t *testing.T) {
	english := publicTransportRecord()
	removePublicLocaleBundle(t, &english, "zh")
	chinese := publicTransportRecord()
	page := poi.PublicPOIPage{Items: []poi.PublicPOI{english, chinese, english}}
	response, err := NewHandler(&fakePublicPOIStore{page: page}, fakePublicMediaURLResolver{}, nil).ListPois(context.Background(), generated.ListPoisRequestObject{Params: generated.ListPoisParams{Locale: generated.Zh}})
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	if err := response.VisitListPoisResponse(recorder); err != nil {
		t.Fatal(err)
	}
	if got := recorder.Header().Get("Content-Language"); got != "en, zh" {
		t.Fatalf("Content-Language = %q, want %q", got, "en, zh")
	}
}

func TestPublicHandlerWritesOneActualContentLanguageWhenListLocalesMatch(t *testing.T) {
	record := publicTransportRecord()
	page := poi.PublicPOIPage{Items: []poi.PublicPOI{record, record}}
	response, err := NewHandler(&fakePublicPOIStore{page: page}, fakePublicMediaURLResolver{}, nil).ListPois(context.Background(), generated.ListPoisRequestObject{Params: generated.ListPoisParams{Locale: generated.Zh}})
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	if err := response.VisitListPoisResponse(recorder); err != nil {
		t.Fatal(err)
	}
	if got := recorder.Header().Get("Content-Language"); got != "zh" {
		t.Fatalf("Content-Language = %q, want zh", got)
	}
}

func TestPublicHandlerWritesRequestedContentLanguageForEmptyList(t *testing.T) {
	response, err := NewHandler(&fakePublicPOIStore{}, fakePublicMediaURLResolver{}, nil).ListPois(context.Background(), generated.ListPoisRequestObject{Params: generated.ListPoisParams{Locale: generated.Zh}})
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	if err := response.VisitListPoisResponse(recorder); err != nil {
		t.Fatal(err)
	}
	if got := recorder.Header().Get("Content-Language"); got != "zh" {
		t.Fatalf("Content-Language = %q, want zh", got)
	}
}

func TestPublicHandlerRequiresLatitudeLongitudeAndRadiusTogether(t *testing.T) {
	latitude := 22.5431
	response, err := NewHandler(&fakePublicPOIStore{}, fakePublicMediaURLResolver{}, nil).ListPois(context.Background(), generated.ListPoisRequestObject{Params: generated.ListPoisParams{Locale: generated.En, Latitude: &latitude}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := response.(generated.ListPois400ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("response = %T", response)
	}
}
