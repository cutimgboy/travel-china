package openapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	adminapi "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	publicapi "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	transportopenapi "github.com/cutimgboy/travel-china/backend/internal/transport/http/openapi"
	"github.com/getkin/kin-openapi/openapi3"
)

func TestAdminRouterDefaultsToDenyWithoutHeaderBypass(t *testing.T) {
	t.Parallel()

	handler := mustAdminRouter(t, nil)
	request := httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil)
	request.Header.Set("X-Admin-User", "header-must-not-authorize")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assertProblem(t, recorder, http.StatusUnauthorized, "unauthorized", "errors.unauthorized")
}

func TestAdminRouterDeniesMalformedRequestBeforeValidation(t *testing.T) {
	t.Parallel()
	handler := mustAdminRouter(t, nil)
	request := httptest.NewRequest(http.MethodPost, "/api/admin/v1/pois", strings.NewReader("{"))
	request.Header.Set("X-Admin-ID", "header-must-not-authorize")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	assertProblem(t, recorder, http.StatusUnauthorized, "unauthorized", "errors.unauthorized")
}

func TestAdminRouterAllowsDeclaredRequestBodyToReachStrictHandler(t *testing.T) {
	t.Parallel()

	strict := &recordingAdminStrictHandler{}
	handler := mustAdminRouterWithStrict(t, strict, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }))
	request := httptest.NewRequest(http.MethodPost, "/api/admin/v1/pois", strings.NewReader(`{"cityId":"90000000-0000-4000-8000-000000000001","category":"attraction","categoryDetails":{"category":"attraction"},"translations":[{"locale":"en","name":"test"}]}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "key")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if !strict.createCalled {
		t.Fatalf("declared create body never reached generated strict handler: status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestAdminRouterRejectsBodyForOperationWithoutRequestBody(t *testing.T) {
	t.Parallel()

	strict := &recordingAdminStrictHandler{}
	handler := mustAdminRouterWithStrict(t, strict, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }))
	request := httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", strings.NewReader(`{}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assertProblem(t, recorder, http.StatusBadRequest, "invalid_request", "errors.invalidRequest")
	if strict.listCalled {
		t.Fatal("bodyless list operation reached strict handler with an unexpected request body")
	}
}

func TestAdminRouterValidatesRequestsBeforeGeneratedHandler(t *testing.T) {
	t.Parallel()

	called := false
	handler := mustAdminRouter(t, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error {
		called = true
		return nil
	}))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois?limit=0", nil))

	if !called {
		t.Fatal("injected AdminAuthorizer was not called")
	}
	assertProblem(t, recorder, http.StatusBadRequest, "invalid_request", "errors.invalidRequest")
}

func TestPublicStrictHandlerErrorsUseSharedErrorWriter(t *testing.T) {
	t.Parallel()

	handler, err := transportopenapi.NewPublicRouter(loadContract(t, "public-v1.yaml"), failingPublicHandler{})
	if err != nil {
		t.Fatalf("NewPublicRouter: %v", err)
	}
	handler = middleware.RequestID(handler)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/pois?locale=en", nil))

	assertProblem(t, recorder, http.StatusInternalServerError, "internal_error", "errors.internalError")
}

func TestPublicRouterPreservesMethodNotAllowedFromValidator(t *testing.T) {
	t.Parallel()

	handler, err := transportopenapi.NewPublicRouter(loadContract(t, "public-v1.yaml"), failingPublicHandler{})
	if err != nil {
		t.Fatalf("NewPublicRouter: %v", err)
	}
	handler = middleware.RequestID(handler)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/pois?locale=en", nil))

	assertProblem(t, recorder, http.StatusMethodNotAllowed, "method_not_allowed", "errors.methodNotAllowed")
}

func mustAdminRouter(t *testing.T, authorizer transportopenapi.AdminAuthorizer) http.Handler {
	t.Helper()
	return mustAdminRouterWithStrict(t, nil, authorizer)
}

func mustAdminRouterWithStrict(t *testing.T, strict adminapi.StrictServerInterface, authorizer transportopenapi.AdminAuthorizer) http.Handler {
	t.Helper()
	handler, err := transportopenapi.NewAdminRouter(loadContract(t, "admin-v1.yaml"), strict, authorizer)
	if err != nil {
		t.Fatalf("NewAdminRouter: %v", err)
	}
	return middleware.RequestID(handler)
}

type recordingAdminStrictHandler struct {
	adminapi.StrictServerInterface
	createCalled bool
	listCalled   bool
}

func (h *recordingAdminStrictHandler) CreatePoi(context.Context, adminapi.CreatePoiRequestObject) (adminapi.CreatePoiResponseObject, error) {
	h.createCalled = true
	return adminapi.CreatePoi422ApplicationProblemPlusJSONResponse{
		Code:        "field_invalid",
		FieldErrors: []adminapi.FieldError{},
		MessageKey:  "errors.fieldInvalid",
		Retryable:   false,
	}, nil
}

func (h *recordingAdminStrictHandler) ListAdminPois(context.Context, adminapi.ListAdminPoisRequestObject) (adminapi.ListAdminPoisResponseObject, error) {
	h.listCalled = true
	return adminapi.ListAdminPois200JSONResponse{}, nil
}

func loadContract(t *testing.T, filename string) *openapi3.T {
	t.Helper()
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true
	contract, err := loader.LoadFromFile(filepath.Join("..", "..", "..", "..", "..", "contracts", "openapi", filename))
	if err != nil {
		t.Fatalf("load %s: %v", filename, err)
	}
	return contract
}

func assertProblem(t *testing.T, recorder *httptest.ResponseRecorder, wantStatus int, wantCode, wantMessageKey string) {
	t.Helper()
	if recorder.Code != wantStatus {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, wantStatus, recorder.Body.String())
	}
	if recorder.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("content type = %q, want application/problem+json", recorder.Header().Get("Content-Type"))
	}
	var body middleware.ErrorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode problem response: %v", err)
	}
	if body.Code != wantCode || body.MessageKey != wantMessageKey {
		t.Fatalf("problem = %#v, want %s/%s", body, wantCode, wantMessageKey)
	}
	requestID := recorder.Header().Get("X-Request-ID")
	if requestID == "" || body.RequestID != requestID {
		t.Fatalf("request IDs header=%q body=%q", requestID, body.RequestID)
	}
	if body.FieldErrors == nil {
		t.Fatal("problem fieldErrors must be a non-null array")
	}
}

type failingPublicHandler struct{}

func (failingPublicHandler) ListPois(context.Context, publicapi.ListPoisRequestObject) (publicapi.ListPoisResponseObject, error) {
	return nil, errors.New("storage unavailable")
}

func (failingPublicHandler) GetPoi(context.Context, publicapi.GetPoiRequestObject) (publicapi.GetPoiResponseObject, error) {
	return nil, errors.New("storage unavailable")
}

var _ publicapi.StrictServerInterface = failingPublicHandler{}
