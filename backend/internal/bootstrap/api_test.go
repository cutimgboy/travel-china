package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
)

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
	server := middleware.RequestID(newBusinessRouter(router))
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
	router := newBusinessRouter(admin)

	adminResponse := httptest.NewRecorder()
	router.ServeHTTP(adminResponse, httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil))
	if adminResponse.Code != http.StatusNoContent || gotPath != "/api/admin/v1/pois" {
		t.Fatalf("admin route status/path = %d/%q", adminResponse.Code, gotPath)
	}
	publicResponse := httptest.NewRecorder()
	router.ServeHTTP(publicResponse, httptest.NewRequest(http.MethodGet, "/api/v1/pois", nil))
	if publicResponse.Code != http.StatusNotFound {
		t.Fatalf("out-of-scope path status = %d, want 404", publicResponse.Code)
	}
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
