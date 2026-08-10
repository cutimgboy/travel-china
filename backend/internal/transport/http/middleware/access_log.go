package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel/metric"
)

func AccessLogAndMetrics(logger *slog.Logger, meter metric.Meter, next http.Handler) http.Handler {
	metrics := newHTTPMetrics(meter)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		response := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(response, r)
		route := response.RoutePattern()
		if route == "" {
			route = "unmatched"
		}
		elapsed := float64(time.Since(started)) / float64(time.Millisecond)
		metrics.record(r, route, elapsed)
		logger.Info("http request complete", "request_id", requestID(r), "method", r.Method, "route", route, "status", response.status, "duration_ms", elapsed)
	})
}

func CaptureRoutePattern(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = withRoutePatternWriter(r, w)
		next.ServeHTTP(w, r)
		setRoutePattern(w, r, chi.RouteContext(r.Context()).RoutePattern())
	})
}

// CaptureRoutePatternBefore is an operation middleware for generated routers.
// Parameter binding has completed and Chi has resolved the exact operation by
// this point, so the route can be captured before a strict handler blocks.
func CaptureRoutePatternBefore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setRoutePattern(w, r, chi.RouteContext(r.Context()).RoutePattern())
		next.ServeHTTP(w, r)
	})
}

type routePatternSetter interface {
	SetRoutePattern(string)
}

type routePatternWriterContextKey struct{}

func withRoutePatternWriter(request *http.Request, writer http.ResponseWriter) *http.Request {
	routeWriter, ok := writer.(routePatternSetter)
	if !ok {
		routeWriter, ok = request.Context().Value(routePatternWriterContextKey{}).(routePatternSetter)
	}
	if !ok {
		return request
	}
	ctx := context.WithValue(request.Context(), routePatternWriterContextKey{}, routeWriter)
	return request.WithContext(ctx)
}

func setRoutePattern(writer http.ResponseWriter, request *http.Request, route string) {
	if routeWriter, ok := writer.(routePatternSetter); ok {
		routeWriter.SetRoutePattern(route)
		return
	}
	if routeWriter, ok := request.Context().Value(routePatternWriterContextKey{}).(routePatternSetter); ok {
		routeWriter.SetRoutePattern(route)
	}
}

type statusWriter struct {
	http.ResponseWriter
	status  int
	started bool
	routeMu sync.RWMutex
	route   string
}

func (w *statusWriter) WriteHeader(status int) {
	if !w.started {
		w.status = status
		w.started = true
	}
	w.ResponseWriter.WriteHeader(status)
}
func (w *statusWriter) Write(body []byte) (int, error) {
	if !w.started {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}
func (w *statusWriter) Started() bool { return w.started }
func (w *statusWriter) SetRoutePattern(route string) {
	w.routeMu.Lock()
	defer w.routeMu.Unlock()
	// Nested routers report from the inside out. Preserve the first non-empty
	// pattern so a coarse outer wildcard cannot overwrite the exact operation.
	if w.route == "" && route != "" {
		w.route = route
	}
}

func (w *statusWriter) RoutePattern() string {
	w.routeMu.RLock()
	defer w.routeMu.RUnlock()
	return w.route
}
