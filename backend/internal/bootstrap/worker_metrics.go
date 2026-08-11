package bootstrap

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type workerMetrics struct {
	registry      *prometheus.Registry
	jobOutcomes   *prometheus.CounterVec
	jobDuration   *prometheus.HistogramVec
	outboxBacklog *prometheus.GaugeVec
}

func newWorkerMetrics(ready func(context.Context) error) *workerMetrics {
	registry := prometheus.NewRegistry()
	metrics := &workerMetrics{
		registry: registry,
		jobOutcomes: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "travel_china", Subsystem: "worker", Name: "job_outcomes_total",
			Help: "Completed Worker job attempts by bounded outcome and stable error code.",
		}, []string{"job_kind", "outcome", "code"}),
		jobDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "travel_china", Subsystem: "worker", Name: "job_duration_seconds",
			Help: "Duration of completed Worker job attempts.",
		}, []string{"job_kind", "outcome"}),
		outboxBacklog: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "travel_china", Subsystem: "worker", Name: "outbox_undispatched",
			Help: "Undispatched Outbox events by bounded event kind.",
		}, []string{"event_kind"}),
	}
	registry.MustRegister(
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Namespace: "travel_china", Subsystem: "worker", Name: "up",
			Help: "Whether the Worker process is running.",
		}, func() float64 { return 1 }),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Namespace: "travel_china", Subsystem: "worker", Name: "ready",
			Help: "Whether the Worker database dependency is ready.",
		}, func() float64 {
			if ready == nil || ready(context.Background()) != nil {
				return 0
			}
			return 1
		}),
		metrics.jobOutcomes,
		metrics.jobDuration,
		metrics.outboxBacklog,
	)
	return metrics
}

func (m *workerMetrics) ObserveJobOutcome(_ context.Context, observation jobs.Observation) {
	if m == nil {
		return
	}
	kind := boundedJobMetricKind(observation.Kind)
	m.jobOutcomes.WithLabelValues(kind, string(observation.Outcome), observation.Code).Inc()
	m.jobDuration.WithLabelValues(kind, string(observation.Outcome)).Observe(observation.Duration.Seconds())
}

func (m *workerMetrics) SetOutboxBacklog(counts map[string]int64) {
	if m == nil {
		return
	}
	m.outboxBacklog.Reset()
	bounded := make(map[string]int64, 4)
	for kind, count := range counts {
		bounded[boundedOutboxMetricKind(kind)] += count
	}
	for kind, count := range bounded {
		m.outboxBacklog.WithLabelValues(kind).Set(float64(count))
	}
}

func boundedJobMetricKind(kind string) string {
	switch kind {
	case "poi_import.process", "reference.reconcile":
		return kind
	default:
		return "unknown"
	}
}

func boundedOutboxMetricKind(kind string) string {
	switch kind {
	case "poi_import.process.requested", "content.poi.published", "content.poi.offlined":
		return kind
	default:
		return "unknown"
	}
}

func newWorkerInternalRouter(ready func(context.Context) error, gatherer prometheus.Gatherer) http.Handler {
	router := newInternalRouter(ready)
	router.Handle("/metrics", promhttp.HandlerFor(gatherer, promhttp.HandlerOpts{}))
	return router
}

type slogJobObserver struct{ logger *slog.Logger }

func newSlogJobObserver(logger *slog.Logger) slogJobObserver {
	if logger == nil {
		logger = slog.Default()
	}
	return slogJobObserver{logger: logger}
}

func (o slogJobObserver) ObserveJobFailure(ctx context.Context, observation jobs.Observation) {
	o.logger.WarnContext(ctx, "job attempt failed",
		"job_id", observation.JobID,
		"job_kind", observation.Kind,
		"attempt", observation.Attempt,
		"error_code", observation.Code,
		"dead", observation.Dead,
		"duration_ms", observation.Duration.Milliseconds(),
	)
}

func (o slogJobObserver) ObserveJobOutcome(ctx context.Context, observation jobs.Observation) {
	if observation.Outcome != jobs.OutcomeSucceeded {
		return
	}
	o.logger.InfoContext(ctx, "job attempt succeeded",
		"job_id", observation.JobID,
		"job_kind", observation.Kind,
		"attempt", observation.Attempt,
		"duration_ms", observation.Duration.Milliseconds(),
	)
}

type jobOutcomeObservers []jobs.OutcomeObserver

func (observers jobOutcomeObservers) ObserveJobOutcome(ctx context.Context, observation jobs.Observation) {
	for _, observer := range observers {
		if observer != nil {
			observer.ObserveJobOutcome(ctx, observation)
		}
	}
}

var (
	_ jobs.OutcomeObserver = (*workerMetrics)(nil)
	_ jobs.FailureObserver = slogJobObserver{}
	_ jobs.OutcomeObserver = slogJobObserver{}
)
