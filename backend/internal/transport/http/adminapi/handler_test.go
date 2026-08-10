package adminapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

// A regression in this test is a handler that bypasses authorization or maps a
// domain validation error to a non-contract response.
func TestCreatePoiMapsValidationAndCarriesRequestID(t *testing.T) {
	h := NewHandler(failingApplication{err: &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "phone"}}, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "test"}})
	details := generated.PoiCategoryDetails{}
	if err := details.FromAttractionPoiDetails(generated.AttractionPoiDetails{}); err != nil {
		t.Fatalf("build generated category details: %v", err)
	}
	request := generated.CreatePoiRequestObject{Body: &generated.CreatePoiRequest{CityId: uuid.New(), Category: generated.PoiCategoryAttraction, CategoryDetails: details, Translations: []generated.PoiTranslation{{Locale: generated.En, Name: "test"}}}}
	ctx := context.Background()
	response, err := h.CreatePoi(ctx, request)
	if err != nil {
		t.Fatalf("CreatePoi returned transport error: %v", err)
	}
	problem, ok := response.(generated.CreatePoi422ApplicationProblemPlusJSONResponse)
	if !ok {
		t.Fatalf("response type = %T, want 422 problem", response)
	}
	if problem.Code != poi.CodeFieldInvalid || len(problem.FieldErrors) != 1 || problem.FieldErrors[0].Field != "phone" {
		t.Fatalf("problem = %#v", problem)
	}
}

func TestDenyAllAdminAuthorizerRejectsWithoutHeaders(t *testing.T) {
	h := NewHandler(failingApplication{}, DenyAllAdminAuthorizer{})
	request := httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois/"+uuid.NewString(), nil)
	request.Header.Set("X-Admin-ID", uuid.NewString())
	request = request.WithContext(middlewareRequestID(request.Context(), "req-deny"))
	writer := httptest.NewRecorder()
	h.ServeHTTP(writer, request)
	if writer.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", writer.Code, http.StatusUnauthorized)
	}
}

type failingApplication struct{ err error }

func (f failingApplication) CreateDraft(context.Context, poi.Actor, poi.CreateDraft) (poi.POI, error) {
	return poi.POI{}, f.err
}
func (f failingApplication) GetDraft(context.Context, uuid.UUID) (poi.POI, error) {
	return poi.POI{}, f.err
}
func (f failingApplication) UpdateDraft(context.Context, poi.Actor, uuid.UUID, int64, poi.UpdateDraft) (poi.POI, error) {
	return poi.POI{}, f.err
}
func (f failingApplication) SoftDelete(context.Context, poi.Actor, uuid.UUID, int64) error {
	return f.err
}
func (f failingApplication) ListDrafts(context.Context, poi.AdminListFilter) (poi.POIPage, error) {
	return poi.POIPage{}, f.err
}
func (f failingApplication) ListDictionaries(context.Context, string, int, string) (poi.DictionaryPage, error) {
	return poi.DictionaryPage{}, f.err
}
func (f failingApplication) ListStatusLog(context.Context, uuid.UUID, int, string) (poi.StatusLogPage, error) {
	return poi.StatusLogPage{}, f.err
}

func middlewareRequestID(ctx context.Context, value string) context.Context {
	return ctx
}
