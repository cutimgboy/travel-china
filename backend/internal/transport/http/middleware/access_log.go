package middleware

import (
	"log/slog"
	"net/http"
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
		route := response.route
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
		next.ServeHTTP(w, r)
		if routeWriter, ok := w.(interface{ SetRoutePattern(string) }); ok {
			routeWriter.SetRoutePattern(chi.RouteContext(r.Context()).RoutePattern())
		}
	})
}

type statusWriter struct {
	http.ResponseWriter
	status  int
	started bool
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
	// Nested routers report from the inside out. Preserve the first non-empty
	// pattern so a coarse outer wildcard cannot overwrite the exact operation.
	if w.route == "" && route != "" {
		w.route = route
	}
}
