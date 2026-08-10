package middleware_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/trace"
)

func TestChainCreatesAndReturnsRequestID(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/places", nil)
	chain()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := middleware.RequestIDFromContext(r.Context())
		if !ok || id == "" {
			t.Fatal("request ID missing from context")
		}
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(recorder, request)

	if requestID := recorder.Header().Get("X-Request-ID"); requestID == "" {
		t.Fatal("response did not include X-Request-ID")
	}
}

func TestChainPreservesOnlyValidBoundedRequestID(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		incoming string
		valid    bool
	}{
		"valid":    {incoming: "req_0123456789abcdef", valid: true},
		"too long": {incoming: strings.Repeat("x", 129)},
		"invalid":  {incoming: "request id with spaces"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.Header.Set("X-Request-ID", testCase.incoming)
			chain()(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(recorder, request)
			actual := recorder.Header().Get("X-Request-ID")
			if testCase.valid && actual != testCase.incoming {
				t.Fatalf("X-Request-ID = %q, want %q", actual, testCase.incoming)
			}
			if !testCase.valid && actual == testCase.incoming {
				t.Fatalf("X-Request-ID = %q, should replace invalid incoming value", actual)
			}
		})
	}
}

func TestChainRejectsSpoofedForwardingHeaderFromUntrustedPeer(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "192.0.2.8:4000"
	request.Header.Set("X-Forwarded-For", "203.0.113.99")
	chain()(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		clientIP, ok := middleware.ClientIPFromContext(r.Context())
		if !ok {
			t.Fatal("client IP missing from context")
		}
		if clientIP.String() != "192.0.2.8" {
			t.Fatalf("client IP = %s, want remote peer", clientIP)
		}
	})).ServeHTTP(recorder, request)
}

func TestChainUsesForwardedClientIPFromTrustedPeer(t *testing.T) {
	t.Parallel()

	trusted := netip.MustParsePrefix("10.0.0.0/8")
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "10.0.0.5:4000"
	request.Header.Set("X-Forwarded-For", "203.0.113.99, 10.0.0.4")
	chainWithTrusted(trusted)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		clientIP, _ := middleware.ClientIPFromContext(r.Context())
		if clientIP.String() != "203.0.113.99" {
			t.Fatalf("client IP = %s, want forwarded client", clientIP)
		}
	})).ServeHTTP(recorder, request)
}

func TestChainWritesStandardJSONErrorForPanicAndTimeout(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		handler        http.Handler
		wantCode       string
		wantMessageKey string
	}{
		"panic":   {handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }), wantCode: "INTERNAL_ERROR", wantMessageKey: "errors.internalError"},
		"timeout": {handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { time.Sleep(50 * time.Millisecond) }), wantCode: "REQUEST_TIMEOUT", wantMessageKey: "errors.requestTimeout"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			chainWithTimeout(5*time.Millisecond)(testCase.handler).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
			if recorder.Header().Get("Content-Type") != "application/problem+json" {
				t.Fatalf("Content-Type = %q", recorder.Header().Get("Content-Type"))
			}
			var body middleware.ErrorResponse
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode error response: %v", err)
			}
			if body.Code == "" || body.RequestID == "" {
				t.Fatalf("error body = %#v, want code and requestId", body)
			}
			if body.Code != testCase.wantCode {
				t.Fatalf("error code = %q, want %q", body.Code, testCase.wantCode)
			}
			if body.MessageKey != testCase.wantMessageKey {
				t.Fatalf("messageKey = %q, want %q", body.MessageKey, testCase.wantMessageKey)
			}
			if body.FieldErrors == nil || len(body.FieldErrors) != 0 || body.Retryable || body.RetryAfterSeconds != nil {
				t.Fatalf("error metadata = %#v, want empty fields and a non-retryable response", body)
			}
			var raw map[string]json.RawMessage
			if err := json.Unmarshal(recorder.Body.Bytes(), &raw); err != nil {
				t.Fatalf("decode raw error response: %v", err)
			}
			for _, forbidden := range []string{"message", "status"} {
				if _, found := raw[forbidden]; found {
					t.Fatalf("error response must not expose %q: %s", forbidden, recorder.Body.String())
				}
			}
		})
	}
}

func TestChainNeverLogsRequestBody(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	request := httptest.NewRequest(http.MethodPost, "/private", strings.NewReader("secret-request-body"))
	chainWithLogger(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(httptest.NewRecorder(), request)
	if strings.Contains(logs.String(), "secret-request-body") {
		t.Fatalf("access log exposed request body: %s", logs.String())
	}
}

func TestAccessLogUsesChiMatchedRoutePattern(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	router := chi.NewRouter()
	router.Use(middleware.CaptureRoutePattern)
	router.Get("/places/{placeID}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	handler := middleware.AccessLogAndMetrics(logger, noop.NewMeterProvider().Meter("test"), router)
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/places/123", nil))
	if !strings.Contains(logs.String(), `"route":"/places/{placeID}"`) {
		t.Fatalf("access log = %s, want Chi matched route pattern", logs.String())
	}
}

func chain() func(http.Handler) http.Handler {
	return middleware.Chain(slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)), trace.NewNoopTracerProvider(), noop.NewMeterProvider().Meter("test"), nil, time.Second)
}

func chainWithTrusted(prefix netip.Prefix) func(http.Handler) http.Handler {
	return middleware.Chain(slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)), trace.NewNoopTracerProvider(), noop.NewMeterProvider().Meter("test"), []netip.Prefix{prefix}, time.Second)
}

func chainWithTimeout(timeout time.Duration) func(http.Handler) http.Handler {
	return middleware.Chain(slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)), trace.NewNoopTracerProvider(), noop.NewMeterProvider().Meter("test"), nil, timeout)
}

func chainWithLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return middleware.Chain(logger, trace.NewNoopTracerProvider(), noop.NewMeterProvider().Meter("test"), nil, time.Second)
}
