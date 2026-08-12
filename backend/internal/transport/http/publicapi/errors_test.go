package publicapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	generated "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func TestPublicHandlerMapsStoreNotFoundToGenerated404(t *testing.T) {
	record := publicTransportRecord()
	store := &fakePublicPOIStore{getErr: &poi.DomainError{Code: poi.CodeReferenceNotFound, Field: "id"}}
	handler := NewHandler(store, fakePublicMediaURLResolver{}, &recordingLocaleFallbackObserver{})

	response, err := handler.GetPoi(context.Background(), generated.GetPoiRequestObject{
		PoiId: openapi_types.UUID(record.POIID), Params: generated.GetPoiParams{Locale: generated.En},
	})
	if err != nil {
		t.Fatalf("GetPoi not found returned transport error: %v", err)
	}
	if _, ok := response.(generated.GetPoi404ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("not-found response = %T, want generated 404", response)
	}
	problem := visitGetProblem(t, response, http.StatusNotFound)
	if problem.Code != poi.CodeReferenceNotFound {
		t.Fatalf("not-found problem = %#v", problem)
	}
}

func TestPublicHandlerMapsUnexpectedStoreErrorsToSanitizedGenerated500(t *testing.T) {
	rawErr := errors.New("postgres secret internal failure")
	record := publicTransportRecord()

	listStore := &fakePublicPOIStore{listErr: rawErr}
	listResponse, err := NewHandler(listStore, fakePublicMediaURLResolver{}, &recordingLocaleFallbackObserver{}).ListPois(
		context.Background(), generated.ListPoisRequestObject{Params: generated.ListPoisParams{Locale: generated.En}},
	)
	if err != nil {
		t.Fatalf("ListPois unexpected error escaped strict response: %v", err)
	}
	if _, ok := listResponse.(generated.ListPois500ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("unexpected list response = %T, want generated 500", listResponse)
	}
	listProblem := visitListProblem(t, listResponse, http.StatusInternalServerError)
	assertSanitizedInternalProblem(t, listProblem, rawErr.Error())

	getStore := &fakePublicPOIStore{getErr: rawErr}
	getResponse, err := NewHandler(getStore, fakePublicMediaURLResolver{}, &recordingLocaleFallbackObserver{}).GetPoi(
		context.Background(), generated.GetPoiRequestObject{PoiId: openapi_types.UUID(record.POIID), Params: generated.GetPoiParams{Locale: generated.En}},
	)
	if err != nil {
		t.Fatalf("GetPoi unexpected error escaped strict response: %v", err)
	}
	if _, ok := getResponse.(generated.GetPoi500ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("unexpected get response = %T, want generated 500", getResponse)
	}
	getProblem := visitGetProblem(t, getResponse, http.StatusInternalServerError)
	assertSanitizedInternalProblem(t, getProblem, rawErr.Error())
}

func TestPublicHandlerReturnsSanitizedGenerated500WhenHistoricSnapshotHasNoEnglish(t *testing.T) {
	record := publicTransportRecord(
		poi.SnapshotTranslation{Locale: "fr", FieldCode: "name", Content: "Nom sans anglais"},
	)
	store := &fakePublicPOIStore{record: record}
	response, err := NewHandler(store, fakePublicMediaURLResolver{}, &recordingLocaleFallbackObserver{}).GetPoi(
		context.Background(), generated.GetPoiRequestObject{PoiId: openapi_types.UUID(record.POIID), Params: generated.GetPoiParams{Locale: generated.Zh}},
	)
	if err != nil {
		t.Fatalf("corrupt snapshot error escaped strict response: %v", err)
	}
	if _, ok := response.(generated.GetPoi500ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("corrupt snapshot response = %T, want generated 500", response)
	}
	problem := visitGetProblem(t, response, http.StatusInternalServerError)
	assertSanitizedInternalProblem(t, problem, "Nom sans anglais")
}

func TestPublicHandlerOmitsMediaWithoutLocalizedAltText(t *testing.T) {
	record := publicTransportRecord()
	setLocalizedBundleField(t, &record, "zh", "cover_alt", " \t\n ")
	setLocalizedBundleField(t, &record, "en", "cover_alt", " \t\n ")
	observer := &recordingLocaleFallbackObserver{}
	response, err := NewHandler(&fakePublicPOIStore{record: record}, fakePublicMediaURLResolver{}, observer).GetPoi(
		context.Background(),
		generated.GetPoiRequestObject{PoiId: openapi_types.UUID(record.POIID), Params: generated.GetPoiParams{Locale: generated.Zh}},
	)
	if err != nil {
		t.Fatalf("corrupt whitespace snapshot error escaped strict response: %v", err)
	}
	detail, ok := response.(generated.GetPoi200JSONResponse)
	if !ok || detail.Body.Cover != nil || len(detail.Body.Media) != 1 || detail.Body.Name != "中文名称" {
		t.Fatalf("media omission response = %T %#v", response, response)
	}
	if len(observer.events) != 0 {
		t.Fatalf("failed fallback emitted observation: %#v", observer.events)
	}
}

func visitListProblem(t *testing.T, response generated.ListPoisResponseObject, wantStatus int) generated.ErrorResponse {
	t.Helper()
	recorder := httptest.NewRecorder()
	if err := response.VisitListPoisResponse(recorder); err != nil {
		t.Fatalf("visit ListPois response: %v", err)
	}
	return decodeGeneratedProblem(t, recorder, wantStatus)
}

func visitGetProblem(t *testing.T, response generated.GetPoiResponseObject, wantStatus int) generated.ErrorResponse {
	t.Helper()
	recorder := httptest.NewRecorder()
	if err := response.VisitGetPoiResponse(recorder); err != nil {
		t.Fatalf("visit GetPoi response: %v", err)
	}
	return decodeGeneratedProblem(t, recorder, wantStatus)
}

func decodeGeneratedProblem(t *testing.T, recorder *httptest.ResponseRecorder, wantStatus int) generated.ErrorResponse {
	t.Helper()
	if recorder.Code != wantStatus || recorder.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("problem HTTP response = status:%d content-type:%q body:%s", recorder.Code, recorder.Header().Get("Content-Type"), recorder.Body.String())
	}
	var problem generated.ErrorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil {
		t.Fatalf("decode generated problem: %v", err)
	}
	return problem
}

func assertSanitizedInternalProblem(t *testing.T, problem generated.ErrorResponse, forbidden string) {
	t.Helper()
	raw, _ := json.Marshal(problem)
	if problem.Code != "INTERNAL_ERROR" || problem.MessageKey != "errors.internalError" || problem.Retryable || len(problem.FieldErrors) != 0 || strings.Contains(string(raw), forbidden) {
		t.Fatalf("unsanitized internal problem = %s", raw)
	}
}
