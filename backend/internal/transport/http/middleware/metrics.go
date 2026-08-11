package middleware

import (
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type httpMetrics struct {
	requests metric.Int64Counter
	duration metric.Float64Histogram
}

func newHTTPMetrics(meter metric.Meter) httpMetrics {
	requests, _ := meter.Int64Counter("http.server.requests")
	duration, _ := meter.Float64Histogram("http.server.duration_ms")
	return httpMetrics{requests: requests, duration: duration}
}

func (m httpMetrics) record(request *http.Request, route string, durationMilliseconds float64) {
	attributes := metric.WithAttributes(attribute.String("http.route", route), attribute.String("operation", request.Method+" "+route))
	m.requests.Add(request.Context(), 1, attributes)
	m.duration.Record(request.Context(), durationMilliseconds, attributes)
}
