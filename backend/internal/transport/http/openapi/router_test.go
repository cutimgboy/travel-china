package openapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	adminapi "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	publicapi "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/httpsecurity"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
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

	assertProblem(t, recorder, http.StatusUnauthorized, "UNAUTHORIZED", "errors.unauthorized")
}

// This catches a nil security fallback that treats all routes as protected or
// lets a forged header turn a protected route into an anonymous one.
func TestAdminRouterUsesOperationSecurityForNilDefault(t *testing.T) {
	t.Parallel()

	strict := &recordingAdminStrictHandler{}
	handler := mustAdminRouterWithStrict(t, strict, nil)
	login := httptest.NewRequest(http.MethodPost, "/api/admin/v1/auth/login", strings.NewReader(`{"email":"admin@example.test","password":"a-password-that-is-long-enough"}`))
	login.Header.Set("Content-Type", "application/json")
	loginRecorder := httptest.NewRecorder()
	handler.ServeHTTP(loginRecorder, login)
	if loginRecorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("anonymous login status = %d, want strict handler response", loginRecorder.Code)
	}

	protected := httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil)
	protected.Header.Set("X-Admin-User", "forged")
	protectedRecorder := httptest.NewRecorder()
	handler.ServeHTTP(protectedRecorder, protected)
	assertProblem(t, protectedRecorder, http.StatusUnauthorized, "UNAUTHORIZED", "errors.unauthorized")
}

func TestAdminRouterPassesOpenAPIOperationToSecurity(t *testing.T) {
	t.Parallel()

	var got transportopenapi.AdminOperation
	handler := mustAdminRouterWithStrict(t, &recordingAdminStrictHandler{}, transportopenapi.AdminSecurityFunc(func(_ context.Context, _ *http.Request, operation transportopenapi.AdminOperation) error {
		got = operation
		return transportopenapi.ErrUnauthorized
	}))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/admin/v1/auth/login", strings.NewReader(`{"email":"admin@example.test","password":"a-password-that-is-long-enough"}`)))
	if got.ID != "login" || !got.Anonymous || !got.AuthenticationJSON {
		t.Fatalf("operation = %#v, want login anonymous", got)
	}
}

func TestAdminRouterEmbeddedContractPassesLoginMetadataToSecurity(t *testing.T) {
	t.Parallel()

	document, err := adminapi.GetSwagger()
	if err != nil {
		t.Fatalf("GetSwagger: %v", err)
	}
	var got transportopenapi.AdminOperation
	handler, err := transportopenapi.NewAdminRouter(document, &recordingAdminStrictHandler{}, transportopenapi.AdminSecurityFunc(func(_ context.Context, _ *http.Request, operation transportopenapi.AdminOperation) error {
		got = operation
		return transportopenapi.ErrUnauthorized
	}), nil)
	if err != nil {
		t.Fatalf("NewAdminRouter: %v", err)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/admin/v1/auth/login", strings.NewReader(`{"email":"admin@example.test","password":"a-password-that-is-long-enough"}`)))

	if got.ID != "Login" || !got.Anonymous || !got.AuthenticationJSON {
		t.Fatalf("embedded operation = %#v, want generated Login anonymous authentication JSON", got)
	}
}

func TestAdminRouterMapsHTTPBoundaryFailuresWithoutExposingReason(t *testing.T) {
	t.Parallel()
	for name, testCase := range map[string]struct {
		kind       httpsecurity.FailureKind
		wantStatus int
		wantCode   string
		wantCookie bool
	}{
		"session": {httpsecurity.FailureSession, http.StatusUnauthorized, "SESSION_INVALID", true},
		"origin":  {httpsecurity.FailureOrigin, http.StatusForbidden, "REQUEST_ORIGIN_REJECTED", false},
		"request": {httpsecurity.FailureRequest, http.StatusBadRequest, "INVALID_REQUEST", false},
	} {
		t.Run(name, func(t *testing.T) {
			boundary := rejectingHTTPBoundary{kind: testCase.kind, clear: "travel_china_admin_session=; Path=/; Max-Age=0"}
			handler := mustAdminRouterWithStrict(t, &recordingAdminStrictHandler{}, boundary)
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/admin/v1/auth/session", nil))
			assertProblem(t, recorder, testCase.wantStatus, testCase.wantCode, map[httpsecurity.FailureKind]string{httpsecurity.FailureSession: "errors.sessionInvalid", httpsecurity.FailureOrigin: "errors.requestOriginRejected", httpsecurity.FailureRequest: "errors.invalidRequest"}[testCase.kind])
			if got := recorder.Header().Get("Set-Cookie"); (got != "") != testCase.wantCookie {
				t.Fatalf("Set-Cookie = %q, wantCookie=%v", got, testCase.wantCookie)
			}
		})
	}
}

// This catches infrastructure failures from Session resolution being
// misclassified as an invalid bearer, which would clear a still-valid Cookie.
func TestAdminRouterDistinguishesInvalidSessionFromUnexpectedResolveFailure(t *testing.T) {
	t.Parallel()
	storageErr := errors.New("storage unavailable with private marker")
	for name, testCase := range map[string]struct {
		resolveErr   error
		wantStatus   int
		wantCode     string
		wantCookie   bool
		wantReported bool
	}{
		"invalid Session": {resolveErr: &domain.Error{Code: domain.CodeSessionInvalid}, wantStatus: http.StatusUnauthorized, wantCode: string(domain.CodeSessionInvalid), wantCookie: true},
		"storage failure": {resolveErr: storageErr, wantStatus: http.StatusInternalServerError, wantCode: "INTERNAL_ERROR", wantReported: true},
	} {
		t.Run(name, func(t *testing.T) {
			policy, _ := httpsecurity.NewCookiePolicy(httpsecurity.EnvironmentTest, httpsecurity.TransportHTTP)
			csrf, _ := httpsecurity.NewCSRF([]byte(strings.Repeat("c", 32)))
			token, _ := secret.GenerateSessionToken(strings.NewReader(strings.Repeat("s", secret.TokenBytes)))
			boundary, err := httpsecurity.New(httpsecurity.Config{PublicOrigin: "http://admin.test", Cookie: policy, CSRF: csrf, Authorization: failingResolveAuthorization{err: testCase.resolveErr}})
			if err != nil {
				t.Fatal(err)
			}
			reporter := &recordingErrorReporter{}
			handler, err := transportopenapi.NewAdminRouter(loadContract(t, "admin-v1.yaml"), &recordingAdminStrictHandler{}, boundary, reporter)
			if err != nil {
				t.Fatal(err)
			}
			handler = middleware.RequestID(handler)
			request := httptest.NewRequest(http.MethodGet, "/api/admin/v1/auth/session", nil)
			request.Host = "admin.test"
			request.Header.Set("Cookie", policy.Name()+"="+token.Expose())
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, request)

			wantMessage := "errors.internalError"
			if testCase.wantStatus == http.StatusUnauthorized {
				wantMessage = "errors.sessionInvalid"
			}
			assertProblem(t, recorder, testCase.wantStatus, testCase.wantCode, wantMessage)
			if got := recorder.Header().Get("Set-Cookie"); (got != "") != testCase.wantCookie {
				t.Fatalf("Set-Cookie = %q, wantCookie=%v", got, testCase.wantCookie)
			}
			if (reporter.calls != 0) != testCase.wantReported {
				t.Fatalf("reporter calls = %d, wantReported=%v", reporter.calls, testCase.wantReported)
			}
			if testCase.wantReported && !errors.Is(reporter.err, storageErr) {
				t.Fatalf("reported error = %v, want wrapped storage error", reporter.err)
			}
			if strings.Contains(recorder.Body.String(), "private marker") {
				t.Fatalf("response leaked storage error: %s", recorder.Body.String())
			}
		})
	}
}

func TestAdminRouterAppliesAuthenticationStreamCapBeforeGeneratedDecode(t *testing.T) {
	t.Parallel()
	policy, _ := httpsecurity.NewCookiePolicy(httpsecurity.EnvironmentTest, httpsecurity.TransportHTTP)
	csrf, _ := httpsecurity.NewCSRF([]byte(strings.Repeat("c", 32)))
	boundary, err := httpsecurity.New(httpsecurity.Config{PublicOrigin: "http://admin.test", Cookie: policy, CSRF: csrf, Authorization: inertAuthorization{}})
	if err != nil {
		t.Fatal(err)
	}
	handler := mustAdminRouterWithStrict(t, &recordingAdminStrictHandler{}, boundary)
	body := &countingInfiniteReader{maximum: httpsecurity.AuthenticationJSONLimit + 1024}
	request := httptest.NewRequest(http.MethodPost, "/api/admin/v1/auth/login", body)
	request.Host = "admin.test"
	request.ContentLength = -1
	request.TransferEncoding = []string{"chunked"}
	request.Header.Set("Origin", "http://admin.test")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	assertProblem(t, recorder, http.StatusBadRequest, "INVALID_REQUEST", "errors.invalidRequest")
	if body.read > httpsecurity.AuthenticationJSONLimit+1 {
		t.Fatalf("decoder read %d bytes, want at most 16 KiB + 1", body.read)
	}
}

func TestAdminRouterCapsAuthenticationJSONAcrossNetworkBoundary(t *testing.T) {
	t.Parallel()

	policy, _ := httpsecurity.NewCookiePolicy(httpsecurity.EnvironmentTest, httpsecurity.TransportHTTP)
	csrf, _ := httpsecurity.NewCSRF([]byte(strings.Repeat("c", 32)))
	boundary, err := httpsecurity.New(httpsecurity.Config{PublicOrigin: "http://admin.test", Cookie: policy, CSRF: csrf, Authorization: inertAuthorization{}})
	if err != nil {
		t.Fatal(err)
	}
	document, err := adminapi.GetSwagger()
	if err != nil {
		t.Fatalf("GetSwagger: %v", err)
	}
	handler, err := transportopenapi.NewAdminRouter(document, &recordingAdminStrictHandler{}, boundary, nil)
	if err != nil {
		t.Fatalf("NewAdminRouter: %v", err)
	}
	server := httptest.NewServer(middleware.RequestID(handler))
	t.Cleanup(server.Close)

	validLoginWithPadding := `{"email":"admin@example.test","password":"a-password-that-is-long-enough"}` + strings.Repeat(" ", int(httpsecurity.AuthenticationJSONLimit))
	for _, testCase := range []struct {
		name    string
		body    io.Reader
		chunked bool
	}{
		{name: "declared content length", body: strings.NewReader(validLoginWithPadding)},
		{name: "chunked unknown length", body: io.NopCloser(strings.NewReader(validLoginWithPadding)), chunked: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			request, err := http.NewRequest(http.MethodPost, server.URL+"/api/admin/v1/auth/login", testCase.body)
			if err != nil {
				t.Fatal(err)
			}
			request.Host = "admin.test"
			request.Header.Set("Origin", "http://admin.test")
			request.Header.Set("Sec-Fetch-Site", "same-origin")
			request.Header.Set("Content-Type", "application/json")
			if testCase.chunked {
				request.ContentLength = -1
				request.TransferEncoding = []string{"chunked"}
			}
			response, err := server.Client().Do(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			responseBody, _ := io.ReadAll(response.Body)
			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", response.StatusCode, responseBody)
			}
		})
	}
}

func TestAdminRouterAllowsAuthenticationJSONUnderLimitAcrossNetworkBoundary(t *testing.T) {
	t.Parallel()

	policy, _ := httpsecurity.NewCookiePolicy(httpsecurity.EnvironmentTest, httpsecurity.TransportHTTP)
	csrf, _ := httpsecurity.NewCSRF([]byte(strings.Repeat("c", 32)))
	boundary, err := httpsecurity.New(httpsecurity.Config{PublicOrigin: "http://admin.test", Cookie: policy, CSRF: csrf, Authorization: inertAuthorization{}})
	if err != nil {
		t.Fatal(err)
	}
	document, err := adminapi.GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	strict := &recordingAdminStrictHandler{}
	handler, err := transportopenapi.NewAdminRouter(document, strict, boundary, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(middleware.RequestID(handler))
	t.Cleanup(server.Close)
	request, err := http.NewRequest(http.MethodPost, server.URL+"/api/admin/v1/auth/login", strings.NewReader(`{"email":"admin@example.test","password":"a-password-that-is-long-enough"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Host = "admin.test"
	request.Header.Set("Origin", "http://admin.test")
	request.Header.Set("Content-Type", "application/json")
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusServiceUnavailable || strict.loginCalls != 1 {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("under-limit status/calls = %d/%d, want 503/1: %s", response.StatusCode, strict.loginCalls, body)
	}
}

func TestAdminRouterDeniesMalformedRequestBeforeValidation(t *testing.T) {
	t.Parallel()
	handler := mustAdminRouter(t, nil)
	request := httptest.NewRequest(http.MethodPost, "/api/admin/v1/pois", strings.NewReader("{"))
	request.Header.Set("X-Admin-ID", "header-must-not-authorize")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	assertProblem(t, recorder, http.StatusUnauthorized, "UNAUTHORIZED", "errors.unauthorized")
}

func TestAdminRouterMapsAuthoritativeForbiddenDecision(t *testing.T) {
	t.Parallel()

	handler := mustAdminRouter(t, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error {
		return transportopenapi.ErrForbidden
	}))
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil))

	assertProblem(t, recorder, http.StatusForbidden, "FORBIDDEN", "errors.forbidden")
}

func TestAdminRouterAllowsDeclaredRequestBodyToReachStrictHandler(t *testing.T) {
	t.Parallel()

	strict := &recordingAdminStrictHandler{}
	handler := mustAdminRouterWithStrict(t, strict, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }))
	request := httptest.NewRequest(http.MethodPost, "/api/admin/v1/pois", strings.NewReader(`{"cityId":"90000000-0000-4000-8000-000000000001","category":"attraction","categoryDetails":{"category":"attraction"},"translations":[{"locale":"en","name":"test"}]}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "key")
	request.Header.Set("X-CSRF-Token", strings.Repeat("c", 32))
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if !strict.createCalled {
		t.Fatalf("declared create body never reached generated strict handler: status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestAdminImportRouterCapsBodyBeforeOpenAPIValidation(t *testing.T) {
	t.Parallel()

	strict := &recordingAdminStrictHandler{}
	handler := mustAdminRouterWithStrict(t, strict, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }))
	body := &countingInfiniteReader{maximum: 34 << 20}
	request := httptest.NewRequest(http.MethodPost, "/api/admin/v1/poi-imports", body)
	request.ContentLength = -1
	request.TransferEncoding = []string{"chunked"}
	request.Header.Set("Content-Type", "multipart/form-data; boundary=never-ending")
	request.Header.Set("Idempotency-Key", "bounded-upload")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assertProblem(t, recorder, http.StatusBadRequest, "INVALID_REQUEST", "errors.invalidRequest")
	if body.read > 33<<20+1 {
		t.Fatalf("validator read %d bytes, want at most request cap + 1", body.read)
	}
	if strict.importCalled {
		t.Fatal("oversized import reached strict handler")
	}
}

func TestAdminImportRouterAllowsNormalMultipartUpload(t *testing.T) {
	t.Parallel()

	strict := &recordingAdminStrictHandler{}
	handler := mustAdminRouterWithStrict(t, strict, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }))
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("file", "sample.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = file.Write([]byte("workbook"))
	_ = writer.WriteField("parserVersion", "v1")
	_ = writer.WriteField("scope", "Shenzhen")
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/admin/v1/poi-imports", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Idempotency-Key", "normal-upload")
	request.Header.Set("X-CSRF-Token", strings.Repeat("c", 32))
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusAccepted || !strict.importCalled {
		t.Fatalf("normal import status/called = %d/%v: %s", recorder.Code, strict.importCalled, recorder.Body.String())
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

	assertProblem(t, recorder, http.StatusBadRequest, "INVALID_REQUEST", "errors.invalidRequest")
	if strict.listCalled {
		t.Fatal("bodyless list operation reached strict handler with an unexpected request body")
	}
}

func TestAdminRouterRejectsChunkedBodyWithUnknownLength(t *testing.T) {
	t.Parallel()

	strict := &recordingAdminStrictHandler{}
	handler := mustAdminRouterWithStrict(t, strict, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }))
	request := httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", strings.NewReader(`{}`))
	request.ContentLength = -1
	request.TransferEncoding = []string{"chunked"}
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assertProblem(t, recorder, http.StatusBadRequest, "INVALID_REQUEST", "errors.invalidRequest")
	if strict.listCalled {
		t.Fatal("chunked body reached a bodyless strict operation")
	}
}

func TestAdminRouterReportsUnexpectedErrorsWithRequestAndOperation(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	handler, err := transportopenapi.NewAdminRouter(
		loadContract(t, "admin-v1.yaml"),
		failingAdminStrictHandler{},
		transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }),
		transportopenapi.NewSlogErrorReporter(logger),
	)
	if err != nil {
		t.Fatalf("NewAdminRouter: %v", err)
	}
	handler = middleware.RequestID(handler)
	request := httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil)
	request.Header.Set("X-Request-ID", "req-unexpected")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assertProblem(t, recorder, http.StatusInternalServerError, "INTERNAL_ERROR", "errors.internalError")
	if strings.Contains(recorder.Body.String(), "storage password leaked") {
		t.Fatalf("internal response leaked error: %s", recorder.Body.String())
	}
	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &entry); err != nil {
		t.Fatalf("decode structured error log %q: %v", logs.String(), err)
	}
	if entry["request_id"] != "req-unexpected" || entry["operation"] != "GET /api/admin/v1/pois" || strings.Contains(logs.String(), "storage password leaked") {
		t.Fatalf("structured error log = %#v", entry)
	}
}

func TestAdminRouterReportsIdentityManagementUnavailableExactlyOnceForAllOperations(t *testing.T) {
	document, err := adminapi.GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	id := "10000000-0000-4000-8000-000000000010"
	cases := []struct {
		name, method, path, body string
	}{
		{"list admins", http.MethodGet, "/api/admin/v1/admins", ""},
		{"get admin", http.MethodGet, "/api/admin/v1/admins/" + id, ""},
		{"create admin", http.MethodPost, "/api/admin/v1/admins", `{"email":"new@example.test","displayName":"New","roleIds":[]}`},
		{"update admin", http.MethodPut, "/api/admin/v1/admins/" + id, `{"displayName":"New","locale":"zh-CN","note":"","version":1}`},
		{"replace admin roles", http.MethodPut, "/api/admin/v1/admins/" + id + "/roles", `{"roleIds":[],"version":1}`},
		{"disable admin", http.MethodPost, "/api/admin/v1/admins/" + id + "/disable", `{"version":1}`},
		{"enable admin", http.MethodPost, "/api/admin/v1/admins/" + id + "/enable", `{"version":1}`},
		{"invitation", http.MethodPost, "/api/admin/v1/admins/" + id + "/invitation", `{"version":1}`},
		{"password reset", http.MethodPost, "/api/admin/v1/admins/" + id + "/password-reset", `{"version":1}`},
		{"list permissions", http.MethodGet, "/api/admin/v1/permissions", ""},
		{"list roles", http.MethodGet, "/api/admin/v1/roles", ""},
		{"get role", http.MethodGet, "/api/admin/v1/roles/" + id, ""},
		{"create role", http.MethodPost, "/api/admin/v1/roles", `{"code":"new_role","name":"New","description":"New","permissionCodes":[]}`},
		{"update role", http.MethodPut, "/api/admin/v1/roles/" + id, `{"name":"New","description":"New","version":1}`},
		{"replace role permissions", http.MethodPut, "/api/admin/v1/roles/" + id + "/permissions", `{"permissionCodes":[],"version":1}`},
		{"disable role", http.MethodPost, "/api/admin/v1/roles/" + id + "/disable", `{"version":1}`},
		{"enable role", http.MethodPost, "/api/admin/v1/roles/" + id + "/enable", `{"version":1}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reporter := &recordingErrorReporter{}
			router, err := transportopenapi.NewAdminRouter(document, identityManagementUnavailableHandler{}, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }), reporter)
			if err != nil {
				t.Fatal(err)
			}
			router = middleware.RequestID(router)
			request := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.body != "" {
				request.Header.Set("Content-Type", "application/json")
			}
			if tc.method != http.MethodGet {
				request.Header.Set("Idempotency-Key", "management-unavailable")
				request.Header.Set("X-CSRF-Token", strings.Repeat("c", 32))
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			assertProblem(t, response, http.StatusServiceUnavailable, "IDENTITY_UNAVAILABLE", "errors.identityUnavailable")
			if reporter.calls != 1 || !errors.Is(reporter.err, errManagementUnavailableCause) {
				t.Fatalf("reporter calls=%d err=%v", reporter.calls, reporter.err)
			}
		})
	}
}

func TestAdminRouterDoesNotReportTypedIdentityManagementResponse(t *testing.T) {
	reporter := &recordingErrorReporter{}
	router, err := transportopenapi.NewAdminRouter(loadContract(t, "admin-v1.yaml"), typedIdentityManagementHandler{}, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }), reporter)
	if err != nil {
		t.Fatal(err)
	}
	router = middleware.RequestID(router)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/admin/v1/admins/10000000-0000-4000-8000-000000000010", nil))
	assertProblem(t, response, http.StatusNotFound, "IDENTITY_NOT_FOUND", "errors.IDENTITY_NOT_FOUND")
	if reporter.calls != 0 {
		t.Fatalf("typed response reported as unexpected %d times", reporter.calls)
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
	assertProblem(t, recorder, http.StatusBadRequest, "INVALID_REQUEST", "errors.invalidRequest")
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

	assertProblem(t, recorder, http.StatusInternalServerError, "INTERNAL_ERROR", "errors.internalError")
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

	assertProblem(t, recorder, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "errors.methodNotAllowed")
}

func mustAdminRouter(t *testing.T, authorizer transportopenapi.AdminAuthorizer) http.Handler {
	t.Helper()
	return mustAdminRouterWithStrict(t, nil, authorizer)
}

func mustAdminRouterWithStrict(t *testing.T, strict adminapi.StrictServerInterface, security any) http.Handler {
	t.Helper()
	handler, err := transportopenapi.NewAdminRouter(loadContract(t, "admin-v1.yaml"), strict, security, nil)
	if err != nil {
		t.Fatalf("NewAdminRouter: %v", err)
	}
	return middleware.RequestID(handler)
}

type recordingAdminStrictHandler struct {
	adminapi.StrictServerInterface
	createCalled bool
	listCalled   bool
	importCalled bool
	loginCalls   int
}

func (h *recordingAdminStrictHandler) CreatePoiImport(context.Context, adminapi.CreatePoiImportRequestObject) (adminapi.CreatePoiImportResponseObject, error) {
	h.importCalled = true
	return adminapi.CreatePoiImport202JSONResponse{}, nil
}

func (h *recordingAdminStrictHandler) Login(context.Context, adminapi.LoginRequestObject) (adminapi.LoginResponseObject, error) {
	h.loginCalls++
	return adminapi.Login503ApplicationProblemPlusJSONResponse{Code: "IDENTITY_UNAVAILABLE", FieldErrors: []adminapi.FieldError{}, MessageKey: "errors.identityUnavailable", Retryable: true}, nil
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

type failingAdminStrictHandler struct{ adminapi.StrictServerInterface }

var errManagementUnavailableCause = errors.New("private identity database failure")

type testIdentityUnavailableError struct{}

func (testIdentityUnavailableError) Error() string             { return "identity unavailable" }
func (testIdentityUnavailableError) Unwrap() error             { return errManagementUnavailableCause }
func (testIdentityUnavailableError) IdentityUnavailable() bool { return true }

type identityManagementUnavailableHandler struct{ adminapi.StrictServerInterface }

type typedIdentityManagementHandler struct{ adminapi.StrictServerInterface }

func (typedIdentityManagementHandler) GetAdmin(ctx context.Context, _ adminapi.GetAdminRequestObject) (adminapi.GetAdminResponseObject, error) {
	requestID, _ := middleware.RequestIDFromContext(ctx)
	return adminapi.GetAdmin404ApplicationProblemPlusJSONResponse{RequestId: requestID, Code: "IDENTITY_NOT_FOUND", FieldErrors: []adminapi.FieldError{}, MessageKey: "errors.IDENTITY_NOT_FOUND", Retryable: false}, nil
}

func identityManagementUnavailable() error { return testIdentityUnavailableError{} }

func (identityManagementUnavailableHandler) ListAdmins(context.Context, adminapi.ListAdminsRequestObject) (adminapi.ListAdminsResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) GetAdmin(context.Context, adminapi.GetAdminRequestObject) (adminapi.GetAdminResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) CreateAdmin(context.Context, adminapi.CreateAdminRequestObject) (adminapi.CreateAdminResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) UpdateAdmin(context.Context, adminapi.UpdateAdminRequestObject) (adminapi.UpdateAdminResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) ReplaceAdminRoles(context.Context, adminapi.ReplaceAdminRolesRequestObject) (adminapi.ReplaceAdminRolesResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) DisableAdmin(context.Context, adminapi.DisableAdminRequestObject) (adminapi.DisableAdminResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) EnableAdmin(context.Context, adminapi.EnableAdminRequestObject) (adminapi.EnableAdminResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) CreateAdminInvitation(context.Context, adminapi.CreateAdminInvitationRequestObject) (adminapi.CreateAdminInvitationResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) CreateAdminPasswordReset(context.Context, adminapi.CreateAdminPasswordResetRequestObject) (adminapi.CreateAdminPasswordResetResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) ListPermissions(context.Context, adminapi.ListPermissionsRequestObject) (adminapi.ListPermissionsResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) ListRoles(context.Context, adminapi.ListRolesRequestObject) (adminapi.ListRolesResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) GetRole(context.Context, adminapi.GetRoleRequestObject) (adminapi.GetRoleResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) CreateRole(context.Context, adminapi.CreateRoleRequestObject) (adminapi.CreateRoleResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) UpdateRole(context.Context, adminapi.UpdateRoleRequestObject) (adminapi.UpdateRoleResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) ReplaceRolePermissions(context.Context, adminapi.ReplaceRolePermissionsRequestObject) (adminapi.ReplaceRolePermissionsResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) DisableRole(context.Context, adminapi.DisableRoleRequestObject) (adminapi.DisableRoleResponseObject, error) {
	return nil, identityManagementUnavailable()
}
func (identityManagementUnavailableHandler) EnableRole(context.Context, adminapi.EnableRoleRequestObject) (adminapi.EnableRoleResponseObject, error) {
	return nil, identityManagementUnavailable()
}

func (identityManagementUnavailableHandler) Activate(context.Context, adminapi.ActivateRequestObject) (adminapi.ActivateResponseObject, error) {
	panic("not called")
}
func (identityManagementUnavailableHandler) ChangeAdminPassword(context.Context, adminapi.ChangeAdminPasswordRequestObject) (adminapi.ChangeAdminPasswordResponseObject, error) {
	panic("not called")
}
func (identityManagementUnavailableHandler) Login(context.Context, adminapi.LoginRequestObject) (adminapi.LoginResponseObject, error) {
	panic("not called")
}
func (identityManagementUnavailableHandler) ResetPassword(context.Context, adminapi.ResetPasswordRequestObject) (adminapi.ResetPasswordResponseObject, error) {
	panic("not called")
}
func (identityManagementUnavailableHandler) GetAdminSession(context.Context, adminapi.GetAdminSessionRequestObject) (adminapi.GetAdminSessionResponseObject, error) {
	panic("not called")
}
func (identityManagementUnavailableHandler) RevokeAllAdminSessions(context.Context, adminapi.RevokeAllAdminSessionsRequestObject) (adminapi.RevokeAllAdminSessionsResponseObject, error) {
	panic("not called")
}
func (identityManagementUnavailableHandler) ListAdminSessions(context.Context, adminapi.ListAdminSessionsRequestObject) (adminapi.ListAdminSessionsResponseObject, error) {
	panic("not called")
}
func (identityManagementUnavailableHandler) RevokeAdminSession(context.Context, adminapi.RevokeAdminSessionRequestObject) (adminapi.RevokeAdminSessionResponseObject, error) {
	panic("not called")
}

type rejectingHTTPBoundary struct {
	kind  httpsecurity.FailureKind
	clear string
}

func (b rejectingHTTPBoundary) Secure(*http.Request, httpsecurity.Operation) error {
	return &httpsecurity.Failure{Kind: b.kind}
}
func (b rejectingHTTPBoundary) ClearCookieHeader() string { return b.clear }

type inertAuthorization struct{}

func (inertAuthorization) Resolve(context.Context, secret.SessionToken, identityapp.RequestMetadata) (domain.AdminPrincipal, identityapp.SessionView, error) {
	return domain.AdminPrincipal{}, identityapp.SessionView{}, errors.New("not used for anonymous auth operation")
}
func (inertAuthorization) RecordDenied(context.Context, domain.AdminPrincipal, domain.PermissionCode, identityapp.RequestMetadata) error {
	return nil
}

type failingResolveAuthorization struct{ err error }

func (a failingResolveAuthorization) Resolve(context.Context, secret.SessionToken, identityapp.RequestMetadata) (domain.AdminPrincipal, identityapp.SessionView, error) {
	return domain.AdminPrincipal{}, identityapp.SessionView{}, a.err
}
func (failingResolveAuthorization) RecordDenied(context.Context, domain.AdminPrincipal, domain.PermissionCode, identityapp.RequestMetadata) error {
	return nil
}

type recordingErrorReporter struct {
	calls int
	err   error
}

func (r *recordingErrorReporter) ReportUnexpected(_ context.Context, _ string, err error) {
	r.calls++
	r.err = err
}

type countingInfiniteReader struct {
	read, maximum int64
}

func (reader *countingInfiniteReader) Read(buffer []byte) (int, error) {
	if reader.read >= reader.maximum {
		return 0, errors.New("test reader limit reached")
	}
	if remaining := reader.maximum - reader.read; int64(len(buffer)) > remaining {
		buffer = buffer[:remaining]
	}
	for index := range buffer {
		buffer[index] = 'x'
	}
	reader.read += int64(len(buffer))
	return len(buffer), nil
}

func (*countingInfiniteReader) Close() error { return nil }

var _ io.ReadCloser = (*countingInfiniteReader)(nil)

func (failingAdminStrictHandler) ListAdminPois(context.Context, adminapi.ListAdminPoisRequestObject) (adminapi.ListAdminPoisResponseObject, error) {
	return nil, errors.New("storage password leaked")
}

func (failingPublicHandler) ListPois(context.Context, publicapi.ListPoisRequestObject) (publicapi.ListPoisResponseObject, error) {
	return nil, errors.New("storage unavailable")
}

func (failingPublicHandler) GetPoi(context.Context, publicapi.GetPoiRequestObject) (publicapi.GetPoiResponseObject, error) {
	return nil, errors.New("storage unavailable")
}

var _ publicapi.StrictServerInterface = failingPublicHandler{}
