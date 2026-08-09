package bootstrap

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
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
