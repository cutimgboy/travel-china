package publicapi

import (
	"context"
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
	if !ok || len(list.Items) != 1 || list.Items[0].Locale != generated.Zh || list.Items[0].City.Name != "深圳" {
		t.Fatalf("list = %T %#v", listResponse, listResponse)
	}
	getResponse, err := handler.GetPoi(context.Background(), generated.GetPoiRequestObject{PoiId: openapi_types.UUID(record.POIID), Params: generated.GetPoiParams{Locale: generated.Zh}})
	if err != nil {
		t.Fatal(err)
	}
	detail, ok := getResponse.(generated.GetPoi200JSONResponse)
	if !ok || detail.Locale != generated.Zh || detail.Name != "中文名称" || detail.Cover == nil {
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
	if !ok || detail.Locale != generated.En || len(observer.events) != 1 || observer.events[0].Actual != "en" {
		t.Fatalf("response=%T %#v events=%#v", response, response, observer.events)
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
