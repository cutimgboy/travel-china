package bootstrap

import (
	"context"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type apiMetrics struct {
	registry                     *prometheus.Registry
	resolutionConflicts          metric.Int64Counter
	prometheusResolutionConflict *prometheus.CounterVec
}

func newAPIMetrics(meter metric.Meter) (*apiMetrics, error) {
	resolutionConflicts, err := meter.Int64Counter(
		"poi.import.resolution.conflicts",
		metric.WithDescription("POI import resolution conflicts by bounded domain code."),
	)
	if err != nil {
		return nil, err
	}
	registry := prometheus.NewRegistry()
	prometheusResolutionConflict := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "travel_china", Subsystem: "api", Name: "poi_import_resolution_conflicts_total",
		Help: "POI import resolution conflicts by bounded domain code.",
	}, []string{"code"})
	registry.MustRegister(prometheusResolutionConflict)
	return &apiMetrics{
		registry: registry, resolutionConflicts: resolutionConflicts,
		prometheusResolutionConflict: prometheusResolutionConflict,
	}, nil
}

func (m *apiMetrics) ObserveResolutionConflict(ctx context.Context, observation importing.ResolutionConflictObservation) {
	if m == nil {
		return
	}
	code := boundedResolutionConflictCode(observation.Code)
	m.resolutionConflicts.Add(ctx, 1, metric.WithAttributes(attribute.String("code", code)))
	m.prometheusResolutionConflict.WithLabelValues(code).Inc()
}

func boundedResolutionConflictCode(code importing.Code) string {
	if code == importing.CodeVersionConflict {
		return string(code)
	}
	return "unknown"
}

var _ importing.ResolutionConflictObserver = (*apiMetrics)(nil)
