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
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/pois?locale=en", nil))

	assertProblem(t, recorder, http.StatusMethodNotAllowed, "method_not_allowed", "errors.methodNotAllowed")
}

func mustAdminRouter(t *testing.T, authorizer transportopenapi.AdminAuthorizer) http.Handler {
	t.Helper()
	handler, err := transportopenapi.NewAdminRouter(loadContract(t, "admin-v1.yaml"), nil, authorizer)
	if err != nil {
		t.Fatalf("NewAdminRouter: %v", err)
	}
	return handler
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
