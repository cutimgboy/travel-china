package bootstrap

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
)

func TestWorkerInternalRouterExposesHealthReadinessAndBoundedMetrics(t *testing.T) {
	readyErr := error(nil)
	metrics := newWorkerMetrics(func(context.Context) error { return readyErr })
	router := newWorkerInternalRouter(func(context.Context) error { return readyErr }, metrics.registry)
	jobID := uuid.New()
	metrics.ObserveJobOutcome(context.Background(), jobs.Observation{
		JobID: jobID, Kind: "poi_import.process", Attempt: 2,
		Outcome: jobs.OutcomeRetry, Code: jobs.CodeHandlerFailed, Duration: 1250 * time.Millisecond,
	})
	metrics.ObserveJobOutcome(context.Background(), jobs.Observation{
		JobID: uuid.New(), Kind: "unregistered-" + jobID.String(), Attempt: 1,
		Outcome: jobs.OutcomeDead, Code: jobs.CodeUnknownHandler, Duration: time.Millisecond,
	})
	metrics.SetOutboxBacklog(map[string]int64{"content.poi.published": 4, jobs.DeadEventKind: 3, "future." + jobID.String(): 2})

	for _, path := range []string{"/healthz", "/readyz"} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusNoContent {
			t.Fatalf("GET %s status = %d, want 204", path, response.Code)
		}
	}

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("GET /metrics status = %d, want 200", response.Code)
	}
	body := response.Body.String()
	for _, want := range []string{
		`travel_china_worker_up 1`,
		`travel_china_worker_ready 1`,
		`travel_china_worker_job_outcomes_total{code="HANDLER_FAILED",job_kind="poi_import.process",outcome="retry"} 1`,
		`travel_china_worker_job_outcomes_total{code="UNKNOWN_HANDLER",job_kind="unknown",outcome="dead"} 1`,
		`travel_china_worker_outbox_undispatched{event_kind="content.poi.published"} 4`,
		`travel_china_worker_outbox_undispatched{event_kind="platform.job.dead"} 3`,
		`travel_china_worker_outbox_undispatched{event_kind="unknown"} 2`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("metrics missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, jobID.String()) || strings.Contains(body, "attempt=") {
		t.Fatalf("metrics contain unbounded job identity: %s", body)
	}

	readyErr = errors.New("database unavailable")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("unready status = %d, want 503", response.Code)
	}
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(response.Body.String(), `travel_china_worker_ready 0`) {
		t.Fatalf("unready metric missing: %s", response.Body.String())
	}
}

func TestWorkerMetricsExposeBoundedDurableImportSnapshot(t *testing.T) {
	metrics := newWorkerMetrics(func(context.Context) error { return nil })
	metrics.SetImportSnapshot(importing.OperationalSnapshot{
		BatchStatuses:    map[string]int64{"uploaded": 2, "future-status": 9},
		RecordStatuses:   map[string]int64{"suggested_match": 3, "future-status": 8},
		QualityIssues:    map[string]int64{"missing_coordinates": 4, "future-" + uuid.NewString(): 7},
		FlowCounts:       map[string]int64{"candidates": 5, "accepted": 1, "future-flow": 6},
		FailureStages:    map[string]int64{"object_open": 2, "future-stage": 10},
		OldestPendingAge: 90 * time.Second,
	})
	router := newWorkerInternalRouter(func(context.Context) error { return nil }, metrics.registry)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := response.Body.String()
	for _, want := range []string{
		`travel_china_worker_import_batches{status="uploaded"} 2`,
		`travel_china_worker_import_batches{status="unknown"} 9`,
		`travel_china_worker_import_records{status="suggested_match"} 3`,
		`travel_china_worker_import_records{status="unknown"} 8`,
		`travel_china_worker_import_quality_issues{code="missing_coordinates"} 4`,
		`travel_china_worker_import_quality_issues{code="unknown"} 7`,
		`travel_china_worker_import_flow{outcome="candidates"} 5`,
		`travel_china_worker_import_flow{outcome="unknown"} 6`,
		`travel_china_worker_import_failures{stage="object_open"} 2`,
		`travel_china_worker_import_failures{stage="unknown"} 10`,
		`travel_china_worker_import_oldest_pending_seconds 90`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("import metrics missing %q:\n%s", want, body)
		}
	}
}

func TestSlogJobObserverEmitsStableFailureFieldsWithoutPrivateErrors(t *testing.T) {
	var output bytes.Buffer
	observer := newSlogJobObserver(slog.New(slog.NewJSONHandler(&output, nil)))
	jobID := uuid.New()
	observer.ObserveJobFailure(context.Background(), jobs.Observation{
		JobID: jobID, Kind: "poi_import.process", Attempt: 3, Outcome: jobs.OutcomeDead,
		Code: jobs.CodePermanentFailure, Dead: true, Duration: 1500 * time.Millisecond,
	})

	logged := output.String()
	for _, want := range []string{
		`"job_id":"` + jobID.String() + `"`,
		`"job_kind":"poi_import.process"`,
		`"attempt":3`,
		`"error_code":"PERMANENT_FAILURE"`,
		`"dead":true`,
		`"duration_ms":1500`,
	} {
		if !strings.Contains(logged, want) {
			t.Fatalf("job failure log missing %q: %s", want, logged)
		}
	}
	if strings.Contains(logged, "raw-secret-handler-error") {
		t.Fatalf("job failure log leaked raw error: %s", logged)
	}
}

func TestSlogJobObserverIncludesDurableDeadOccurrenceIdentity(t *testing.T) {
	var output bytes.Buffer
	observer := newSlogJobObserver(slog.New(slog.NewJSONHandler(&output, nil)))
	eventID := uuid.New()
	occurredAt := time.Date(2026, 8, 11, 17, 0, 0, 123000, time.UTC)
	observer.ObserveJobFailure(context.Background(), jobs.Observation{
		JobID: uuid.New(), EventID: eventID, OccurredAt: occurredAt, Kind: "poi_import.process", Attempt: 5,
		Outcome: jobs.OutcomeDead, Code: jobs.CodeLeaseExpiredMaxAttempts, Dead: true,
	})
	logged := output.String()
	for _, want := range []string{`"dead_event_id":"` + eventID.String() + `"`, `"dead_occurred_at":"2026-08-11T17:00:00.000123Z"`} {
		if !strings.Contains(logged, want) {
			t.Fatalf("durable dead occurrence log missing %q: %s", want, logged)
		}
	}
}

func TestWorkerReadinessMetricBoundsBlockingDatabaseProbe(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	metrics := newWorkerMetrics(func(ctx context.Context) error {
		once.Do(func() { close(started) })
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-release:
			return errors.New("released test probe")
		}
	})
	router := newWorkerInternalRouter(func(context.Context) error { return nil }, metrics.registry)
	done := make(chan *httptest.ResponseRecorder, 1)
	startedAt := time.Now()
	go func() {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		done <- response
	}()
	<-started
	select {
	case response := <-done:
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `travel_china_worker_ready 0`) {
			t.Fatalf("bounded readiness scrape = %d %s", response.Code, response.Body.String())
		}
		if elapsed := time.Since(startedAt); elapsed > 200*time.Millisecond {
			t.Fatalf("readiness scrape exceeded bound: %s", elapsed)
		}
	case <-time.After(200 * time.Millisecond):
		close(release)
		<-done
		t.Fatal("metrics scrape was held by an unbounded readiness probe")
	}
}
