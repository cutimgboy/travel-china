package middleware

import (
	"log/slog"
	"net/http"
	"net/netip"
	"time"

	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

func Chain(logger *slog.Logger, tracerProvider trace.TracerProvider, meter metric.Meter, trustedProxies []netip.Prefix, requestTimeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return RequestID(TrustedClientIP(trustedProxies, Trace(tracerProvider, AccessLogAndMetrics(logger, meter, Recoverer(logger, Timeout(requestTimeout, next))))))
	}
}
