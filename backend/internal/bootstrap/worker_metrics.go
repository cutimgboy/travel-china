package bootstrap

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const workerReadinessProbeTimeout = 100 * time.Millisecond

type workerMetrics struct {
	registry            *prometheus.Registry
	jobOutcomes         *prometheus.CounterVec
	jobDuration         *prometheus.HistogramVec
	outboxBacklog       *prometheus.GaugeVec
	importBatches       *prometheus.GaugeVec
	importRecords       *prometheus.GaugeVec
	importQuality       *prometheus.GaugeVec
	importFlow          *prometheus.GaugeVec
	importFailures      *prometheus.GaugeVec
	importOldestPending prometheus.Gauge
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
		importBatches: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "travel_china", Subsystem: "worker", Name: "import_batches",
			Help: "Durable import batches by bounded status at the last maintenance snapshot.",
		}, []string{"status"}),
		importRecords: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "travel_china", Subsystem: "worker", Name: "import_records",
			Help: "Durable import records by bounded status at the last maintenance snapshot.",
		}, []string{"status"}),
		importQuality: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "travel_china", Subsystem: "worker", Name: "import_quality_issues",
			Help: "Durable import quality findings by bounded code at the last maintenance snapshot.",
		}, []string{"code"}),
		importFlow: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "travel_china", Subsystem: "worker", Name: "import_flow",
			Help: "Durable import candidate, decision, draft, ignore, and field-suggestion counts.",
		}, []string{"outcome"}),
		importFailures: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "travel_china", Subsystem: "worker", Name: "import_failures",
			Help: "Failed import batches by bounded processing stage at the last maintenance snapshot.",
		}, []string{"stage"}),
		importOldestPending: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "travel_china", Subsystem: "worker", Name: "import_oldest_pending_seconds",
			Help: "Age in seconds of the oldest non-terminal import batch at the last maintenance snapshot.",
		}),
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
			if ready == nil {
				return 0
			}
			ctx, cancel := context.WithTimeout(context.Background(), workerReadinessProbeTimeout)
			defer cancel()
			if ready(ctx) != nil {
				return 0
			}
			return 1
		}),
		metrics.jobOutcomes,
		metrics.jobDuration,
		metrics.outboxBacklog,
		metrics.importBatches,
		metrics.importRecords,
		metrics.importQuality,
		metrics.importFlow,
		metrics.importFailures,
		metrics.importOldestPending,
	)
	return metrics
}

func (m *workerMetrics) SetImportSnapshot(snapshot importing.OperationalSnapshot) {
	if m == nil {
		return
	}
	setBoundedGauge(m.importBatches, snapshot.BatchStatuses, boundedImportBatchStatus)
	setBoundedGauge(m.importRecords, snapshot.RecordStatuses, boundedImportRecordStatus)
	setBoundedGauge(m.importQuality, snapshot.QualityIssues, boundedImportQualityCode)
	setBoundedGauge(m.importFlow, snapshot.FlowCounts, boundedImportFlow)
	setBoundedGauge(m.importFailures, snapshot.FailureStages, boundedImportFailureStage)
	m.importOldestPending.Set(snapshot.OldestPendingAge.Seconds())
}

func setBoundedGauge(gauge *prometheus.GaugeVec, values map[string]int64, bound func(string) string) {
	gauge.Reset()
	bounded := make(map[string]int64)
	for key, count := range values {
		bounded[bound(key)] += count
	}
	for key, count := range bounded {
		gauge.WithLabelValues(key).Set(float64(count))
	}
}

func boundedImportBatchStatus(value string) string {
	switch value {
	case "uploaded", "processing", "ready_for_review", "applying", "completed", "failed":
		return value
	default:
		return "unknown"
	}
}

func boundedImportRecordStatus(value string) string {
	switch value {
	case "unmatched", "suggested_match", "create_draft", "link_existing", "ignored", "invalid":
		return value
	default:
		return "unknown"
	}
}

func boundedImportQualityCode(value string) string {
	switch value {
	case "missing_coordinates", "missing_media", "invalid_phone", "invalid_price", "invalid_collected_at", "invalid_opening_hours", "building_only_address":
		return value
	default:
		return "unknown"
	}
}

func boundedImportFlow(value string) string {
	switch value {
	case "candidates", "accepted", "created_drafts", "ignored", "field_suggestions":
		return value
	default:
		return "unknown"
	}
}

func boundedImportFailureStage(value string) string {
	switch value {
	case "claim", "object_open", "object_read", "file_validation", "timezone_validation", "version_validation", "match_target", "match_generation", "commit":
		return value
	default:
		return "unknown"
	}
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
	case "poi_import.process", "reference.reconcile", jobs.DeadObservationJobKind:
		return kind
	default:
		return "unknown"
	}
}

func boundedOutboxMetricKind(kind string) string {
	switch kind {
	case "poi_import.process.requested", "content.poi.published", "content.poi.offlined", jobs.DeadEventKind:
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
	fields := []any{
		"job_id", observation.JobID,
		"job_kind", observation.Kind,
		"attempt", observation.Attempt,
		"error_code", observation.Code,
		"dead", observation.Dead,
		"duration_ms", observation.Duration.Milliseconds(),
	}
	if observation.EventID != uuid.Nil {
		fields = append(fields, "dead_event_id", observation.EventID, "dead_occurred_at", observation.OccurredAt)
	}
	o.logger.WarnContext(ctx, "job attempt failed", fields...)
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
