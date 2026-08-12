package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	generatedadmin "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/adapters/objectstore"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	transportopenapi "github.com/cutimgboy/travel-china/backend/internal/transport/http/openapi"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/trace"
)

func TestBuildImportApplicationUsesInjectedS3FactoryWithoutNetwork(t *testing.T) {
	cfg := completeConfig()
	called := false
	application, err := buildImportApplication(context.Background(), nil, cfg, func(_ context.Context, endpoint, region string) (objectstore.S3Client, error) {
		called = true
		if endpoint != cfg.S3Endpoint || region != cfg.S3Region {
			t.Fatalf("factory endpoint/region = %q/%q", endpoint, region)
		}
		return &bootstrapS3Client{}, nil
	})
	if err != nil || application == nil || !called {
		t.Fatalf("buildImportApplication = %#v/%v called=%v", application, err, called)
	}
}

func TestRequestMetadataReadsRequestIDAndClientIPFromHTTPContext(t *testing.T) {
	var got poi.RequestMetadata
	handler := middleware.RequestID(middleware.TrustedClientIP(nil, http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		got = requestMetadata(request.Context())
	})))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "203.0.113.51:4321"
	request.Header.Set("X-Request-ID", "request-import-bootstrap")
	handler.ServeHTTP(httptest.NewRecorder(), request)

	if got.RequestID != "request-import-bootstrap" || got.ClientIP != netip.MustParseAddr("203.0.113.51") {
		t.Fatalf("request metadata = %#v", got)
	}
}

type bootstrapS3Client struct{}

func (*bootstrapS3Client) PutObject(context.Context, string, string, string, io.Reader, int64) error {
	return nil
}

func (*bootstrapS3Client) GetObject(context.Context, string, string) (io.ReadCloser, int64, string, error) {
	return io.NopCloser(strings.NewReader("")), 0, "", nil
}

func TestRunHTTPServersStopsPeerAndClosesPoolOnListenerFailure(t *testing.T) {
	t.Parallel()

	business := newBlockingServer()
	internal := &fakeHTTPServer{listenErr: errors.New("internal listener unavailable")}
	poolClosed := make(chan struct{})
	err := runHTTPServers(context.Background(), time.Second, business, internal, func() { close(poolClosed) })
	if err == nil || err.Error() != "internal listener unavailable" {
		t.Fatalf("runHTTPServers() error = %v, want listener failure", err)
	}
	select {
	case <-business.shutdown:
	case <-time.After(time.Second):
		t.Fatal("business server was not shut down")
	}
	select {
	case <-poolClosed:
	case <-time.After(time.Second):
		t.Fatal("pool was not closed")
	}
}

func TestShutdownHTTPServersUsesConfiguredTimeout(t *testing.T) {
	t.Parallel()

	business := &fakeHTTPServer{}
	internal := &fakeHTTPServer{}
	if err := shutdownHTTPServers(25*time.Millisecond, business, internal, func() {}); err != nil {
		t.Fatalf("shutdownHTTPServers() error = %v", err)
	}
	for _, server := range []*fakeHTTPServer{business, internal} {
		if !server.shutdownHasDeadline(25 * time.Millisecond) {
			t.Fatal("shutdown context did not use configured timeout")
		}
	}
}

func TestInternalRouterWritesProblemJSONForNotFoundAndMethodNotAllowed(t *testing.T) {
	t.Parallel()

	router := newInternalRouter(func(context.Context) error { return nil })
	for _, request := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/missing", nil),
		httptest.NewRequest(http.MethodPost, "/healthz", nil),
	} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Header().Get("Content-Type") != "application/problem+json" {
			t.Fatalf("Content-Type = %q, want problem JSON", recorder.Header().Get("Content-Type"))
		}
	}
}

func TestProductionAdminRouterDeniesHeadersAndMalformedBodyBeforeDatabaseUse(t *testing.T) {
	t.Chdir(t.TempDir())
	router, err := buildAdminRouter(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("buildAdminRouter: %v", err)
	}
	server := middleware.RequestID(newBusinessRouter(router, http.NotFoundHandler()))
	request := httptest.NewRequest(http.MethodPost, "/api/admin/v1/pois", strings.NewReader("{"))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Admin-ID", "header-must-not-authorize")
	request.Header.Set("X-Request-ID", "req-production-deny")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var problem middleware.ErrorResponse
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatal(err)
	}
	if response.Header().Get("X-Request-ID") != "req-production-deny" || problem.RequestID != "req-production-deny" || problem.Code != "UNAUTHORIZED" {
		t.Fatalf("header=%q problem=%#v", response.Header().Get("X-Request-ID"), problem)
	}
}

func TestBusinessRouterScopesAdminWithoutStrippingContractPath(t *testing.T) {
	t.Parallel()

	var gotPath string
	admin := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		gotPath = request.URL.Path
		writer.WriteHeader(http.StatusNoContent)
	})
	var gotPublicPath string
	public := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		gotPublicPath = request.URL.Path
		writer.WriteHeader(http.StatusAccepted)
	})
	router := newBusinessRouter(admin, public)

	adminResponse := httptest.NewRecorder()
	router.ServeHTTP(adminResponse, httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil))
	if adminResponse.Code != http.StatusNoContent || gotPath != "/api/admin/v1/pois" {
		t.Fatalf("admin route status/path = %d/%q", adminResponse.Code, gotPath)
	}
	publicResponse := httptest.NewRecorder()
	router.ServeHTTP(publicResponse, httptest.NewRequest(http.MethodGet, "/api/v1/pois", nil))
	if publicResponse.Code != http.StatusAccepted || gotPublicPath != "/api/v1/pois" {
		t.Fatalf("public route status/path = %d/%q", publicResponse.Code, gotPublicPath)
	}
	unknownResponse := httptest.NewRecorder()
	router.ServeHTTP(unknownResponse, httptest.NewRequest(http.MethodGet, "/unknown", nil))
	if unknownResponse.Code != http.StatusNotFound {
		t.Fatalf("out-of-scope path status = %d, want 404", unknownResponse.Code)
	}
}

func TestProductionBusinessRouterKeepsAdminDenyAllAndPublicUnauthenticatedValidation(t *testing.T) {
	t.Chdir(t.TempDir())
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	admin, err := buildAdminRouter(nil, logger)
	if err != nil {
		t.Fatal(err)
	}
	public, err := buildPublicRouter(nil, logger, completeConfig().PublicMediaBaseURL)
	if err != nil {
		t.Fatal(err)
	}
	server := middleware.RequestID(newBusinessRouter(admin, public))

	adminResponse := httptest.NewRecorder()
	adminRequest := httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil)
	adminRequest.Header.Set("X-Admin-ID", uuid.NewString())
	server.ServeHTTP(adminResponse, adminRequest)
	if adminResponse.Code != http.StatusUnauthorized {
		t.Fatalf("Admin status = %d, want 401", adminResponse.Code)
	}

	publicResponse := httptest.NewRecorder()
	server.ServeHTTP(publicResponse, httptest.NewRequest(http.MethodGet, "/api/v1/pois?locale=invalid", nil))
	if publicResponse.Code != http.StatusBadRequest {
		t.Fatalf("Public validation status = %d, want unauthenticated 400: %s", publicResponse.Code, publicResponse.Body.String())
	}
}

// This catches production wiring that wraps declared anonymous IAM operations
// in an unconditional legacy authorizer before they can reach their 503
// unavailable strict fallback.
func TestProductionAdminRouterAllowsAnonymousIdentityFallbackAndDeniesProtectedOperations(t *testing.T) {
	t.Chdir(t.TempDir())
	admin, err := buildAdminRouter(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("buildAdminRouter: %v", err)
	}

	login := httptest.NewRecorder()
	loginRequest := httptest.NewRequest(http.MethodPost, "/api/admin/v1/auth/login", strings.NewReader(`{"email":"admin@example.test","password":"a-password-that-is-long-enough"}`))
	loginRequest.Header.Set("Content-Type", "application/json")
	admin.ServeHTTP(login, loginRequest)
	if login.Code != http.StatusServiceUnavailable {
		t.Fatalf("anonymous login status = %d, want 503: %s", login.Code, login.Body.String())
	}

	protected := httptest.NewRecorder()
	protectedRequest := httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil)
	protectedRequest.Header.Set("X-Admin-ID", uuid.NewString())
	admin.ServeHTTP(protected, protectedRequest)
	if protected.Code != http.StatusUnauthorized {
		t.Fatalf("protected POI status = %d, want 401: %s", protected.Code, protected.Body.String())
	}
}

func TestBusinessRouterPreservesGeneratedAdminOperationForErrorsLogsAndMetrics(t *testing.T) {
	document, err := generatedadmin.GetSwagger()
	if err != nil {
		t.Fatalf("GetSwagger: %v", err)
	}
	reporter := &recordingErrorReporter{}
	admin, err := transportopenapi.NewAdminRouter(
		document,
		failingListAdminPOIHandler{},
		transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }),
		reporter,
	)
	if err != nil {
		t.Fatalf("NewAdminRouter: %v", err)
	}

	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	server := middleware.RequestID(middleware.AccessLogAndMetrics(
		logger,
		provider.Meter("test"),
		newBusinessRouter(admin, http.NotFoundHandler()),
	))
	response := httptest.NewRecorder()
	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil))

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", response.Code, response.Body.String())
	}
	const wantRoute = "/api/admin/v1/pois"
	if reporter.operation != "GET "+wantRoute {
		t.Fatalf("reported operation = %q, want %q", reporter.operation, "GET "+wantRoute)
	}
	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &entry); err != nil {
		t.Fatalf("decode access log %q: %v", logs.String(), err)
	}
	if entry["route"] != wantRoute {
		t.Fatalf("access log route = %q, want %q; log=%s", entry["route"], wantRoute, logs.String())
	}

	var metrics metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &metrics); err != nil {
		t.Fatalf("collect metrics: %v", err)
	}
	if got := metricRoute(t, metrics, "http.server.requests"); got != wantRoute {
		t.Fatalf("metric route = %q, want %q", got, wantRoute)
	}
}

func TestBusinessRouterRecordsExactGeneratedRouteBeforeTimeout(t *testing.T) {
	document, err := generatedadmin.GetSwagger()
	if err != nil {
		t.Fatalf("GetSwagger: %v", err)
	}
	handler := newBlockingListAdminPOIHandler()
	t.Cleanup(func() {
		handler.releaseHandler()
		select {
		case <-handler.finished:
		case <-time.After(time.Second):
			t.Error("blocking admin handler did not finish")
		}
	})
	admin, err := transportopenapi.NewAdminRouter(
		document,
		handler,
		transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }),
		nil,
	)
	if err != nil {
		t.Fatalf("NewAdminRouter: %v", err)
	}

	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	server := middleware.Chain(
		logger,
		trace.NewNoopTracerProvider(),
		provider.Meter("test"),
		nil,
		20*time.Millisecond,
	)(newBusinessRouter(admin, http.NotFoundHandler()))
	response := httptest.NewRecorder()
	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil))

	if response.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want 504: %s", response.Code, response.Body.String())
	}
	select {
	case <-handler.started:
	default:
		t.Fatal("strict admin handler did not start before timeout")
	}
	const wantRoute = "/api/admin/v1/pois"
	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &entry); err != nil {
		t.Fatalf("decode access log %q: %v", logs.String(), err)
	}
	if entry["route"] != wantRoute {
		t.Fatalf("access log route = %q, want %q; log=%s", entry["route"], wantRoute, logs.String())
	}

	var metrics metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &metrics); err != nil {
		t.Fatalf("collect metrics: %v", err)
	}
	if got := metricRoute(t, metrics, "http.server.requests"); got != wantRoute {
		t.Fatalf("metric route = %q, want %q", got, wantRoute)
	}
}

type recordingErrorReporter struct {
	operation string
}

func (r *recordingErrorReporter) ReportUnexpected(_ context.Context, operation string, _ error) {
	r.operation = operation
}

type failingListAdminPOIHandler struct {
	generatedadmin.StrictServerInterface
}

func (failingListAdminPOIHandler) ListAdminPois(context.Context, generatedadmin.ListAdminPoisRequestObject) (generatedadmin.ListAdminPoisResponseObject, error) {
	return nil, errors.New("database unavailable")
}

type blockingListAdminPOIHandler struct {
	generatedadmin.StrictServerInterface
	started     chan struct{}
	release     chan struct{}
	finished    chan struct{}
	startedOnce sync.Once
	releaseOnce sync.Once
}

func newBlockingListAdminPOIHandler() *blockingListAdminPOIHandler {
	return &blockingListAdminPOIHandler{
		started:  make(chan struct{}),
		release:  make(chan struct{}),
		finished: make(chan struct{}),
	}
}

func (h *blockingListAdminPOIHandler) ListAdminPois(context.Context, generatedadmin.ListAdminPoisRequestObject) (generatedadmin.ListAdminPoisResponseObject, error) {
	h.startedOnce.Do(func() { close(h.started) })
	defer close(h.finished)
	<-h.release
	return generatedadmin.ListAdminPois200JSONResponse{}, nil
}

func (h *blockingListAdminPOIHandler) releaseHandler() {
	h.releaseOnce.Do(func() { close(h.release) })
}

func metricRoute(t *testing.T, metrics metricdata.ResourceMetrics, name string) string {
	t.Helper()
	for _, scope := range metrics.ScopeMetrics {
		for _, value := range scope.Metrics {
			if value.Name != name {
				continue
			}
			sum, ok := value.Data.(metricdata.Sum[int64])
			if !ok || len(sum.DataPoints) != 1 {
				t.Fatalf("metric %q data = %#v, want one int64 sum point", name, value.Data)
			}
			for _, item := range sum.DataPoints[0].Attributes.ToSlice() {
				if item.Key == attribute.Key("http.route") {
					return item.Value.AsString()
				}
			}
			t.Fatalf("metric %q has no http.route attribute", name)
		}
	}
	t.Fatalf("metric %q not found", name)
	return ""
}

type fakeHTTPServer struct {
	listenErr error
	shutdown  chan struct{}
	mu        sync.Mutex
	deadline  time.Time
}

func newBlockingServer() *fakeHTTPServer { return &fakeHTTPServer{shutdown: make(chan struct{})} }

func (s *fakeHTTPServer) ListenAndServe() error {
	if s.listenErr != nil {
		return s.listenErr
	}
	<-s.shutdown
	return http.ErrServerClosed
}

func (s *fakeHTTPServer) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	s.deadline, _ = ctx.Deadline()
	s.mu.Unlock()
	if s.shutdown != nil {
		select {
		case <-s.shutdown:
		default:
			close(s.shutdown)
		}
	}
	return nil
}

func (s *fakeHTTPServer) shutdownHasDeadline(want time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	remaining := time.Until(s.deadline)
	return !s.deadline.IsZero() && remaining > 0 && remaining <= want
}
