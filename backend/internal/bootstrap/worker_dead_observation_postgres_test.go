package bootstrap

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	jobspostgres "github.com/cutimgboy/travel-china/backend/internal/platform/jobs/postgres"
	"github.com/cutimgboy/travel-china/backend/internal/platform/outbox"
	outboxpostgres "github.com/cutimgboy/travel-china/backend/internal/platform/outbox/postgres"
	"github.com/google/uuid"
)

func TestExpiredMaxAttemptObservationSurvivesSweepCrashAndRestartDelivery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	pool := migratedWorkerPool(t, ctx)
	now := time.Now().UTC().Add(-time.Second).Truncate(time.Microsecond)
	originalJobID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO platform.jobs
		(id,kind,dedupe_key,payload,status,attempts,max_attempts,available_at,lease_owner,lease_expires_at,created_at,updated_at)
		VALUES ($1,'poi_import.process','batch:v1','{}','running',5,5,$2,'crashed-worker',$3,$2,$3)`, originalJobID, now.Add(-time.Hour), now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	jobStore := jobspostgres.NewStore(pool)
	dead, err := jobStore.SweepExpired(ctx, now)
	if err != nil || len(dead) != 1 {
		t.Fatalf("sweep = %#v/%v", dead, err)
	}

	var eventID uuid.UUID
	var eventPayload json.RawMessage
	if err := pool.QueryRow(ctx, `SELECT id,payload FROM platform.outbox_events WHERE event_kind=$1 AND aggregate_id=$2 AND dispatched_at IS NULL`, jobs.DeadEventKind, originalJobID).Scan(&eventID, &eventPayload); err != nil {
		t.Fatalf("restart-visible dead event: %v", err)
	}
	registry := outbox.NewRegistry()
	if err := registerWorkerMappers(registry); err != nil {
		t.Fatal(err)
	}
	dispatcher := outbox.NewDispatcher(outboxpostgres.NewStore(pool), registry, "restart-dispatcher-a", time.Minute, time.Millisecond)
	if worked, err := dispatcher.RunOnce(ctx); err != nil || !worked {
		t.Fatalf("restart handoff = %v/%v", worked, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE platform.outbox_events SET dispatched_at=NULL WHERE id=$1`, eventID); err != nil {
		t.Fatal(err)
	}
	dispatcher = outbox.NewDispatcher(outboxpostgres.NewStore(pool), registry, "restart-dispatcher-b", time.Minute, time.Millisecond)
	if worked, err := dispatcher.RunOnce(ctx); err != nil || !worked {
		t.Fatalf("repeated handoff = %v/%v", worked, err)
	}
	var observationJobID uuid.UUID
	var observationDedupe string
	var observationPayload json.RawMessage
	var observationJobs int
	if err := pool.QueryRow(ctx, `SELECT id,dedupe_key,payload,(SELECT count(*) FROM platform.jobs WHERE kind=$1) FROM platform.jobs WHERE kind=$1 LIMIT 1`, jobs.DeadObservationJobKind).Scan(&observationJobID, &observationDedupe, &observationPayload, &observationJobs); err != nil {
		t.Fatal(err)
	}
	if observationJobs != 1 || observationDedupe != eventID.String() || string(observationPayload) != string(eventPayload) {
		t.Fatalf("logical observation jobs = count:%d id:%s dedupe:%q payload:%s event:%s/%s", observationJobs, observationJobID, observationDedupe, observationPayload, eventID, eventPayload)
	}

	observer := &durableJobObservationRecorder{}
	handler := jobs.NewDeadObservationHandler(observer, observer)
	runner := jobs.NewRunner(jobStore, map[string]jobs.Handler{handler.Kind(): handler}, "restart-runner", time.Minute, time.Millisecond)
	if worked, err := runner.RunOnce(ctx); err != nil || !worked {
		t.Fatalf("restart observation run = %v/%v", worked, err)
	}
	if worked, err := runner.RunOnce(ctx); err != nil || worked {
		t.Fatalf("repeated observation run = %v/%v", worked, err)
	}
	failures, outcomes := observer.snapshot()
	firstPayload, err := jobs.DecodeDeadObservationPayload(eventPayload)
	if err != nil {
		t.Fatal(err)
	}
	want := jobs.Observation{
		JobID: originalJobID, EventID: eventID, OccurredAt: firstPayload.OccurredAt,
		Kind: "poi_import.process", Attempt: 5, Outcome: jobs.OutcomeDead, Code: jobs.CodeLeaseExpiredMaxAttempts, Dead: true,
	}
	if len(failures) != 1 || len(outcomes) != 1 || failures[0] != want || outcomes[0] != want {
		t.Fatalf("restart observations = failures:%#v outcomes:%#v", failures, outcomes)
	}

	replayed, err := jobStore.Replay(ctx, jobs.ReplayRequest{
		JobID: originalJobID, OperatorID: uuid.New(), OperatorName: "Li Wei",
		Reason: "verified retry after first dead observation",
	})
	if err != nil || !replayed {
		t.Fatalf("replay observed dead job = %v/%v", replayed, err)
	}
	secondDeathAt := time.Now().UTC().Add(-time.Millisecond).Truncate(time.Microsecond)
	if _, err := pool.Exec(ctx, `UPDATE platform.jobs
		SET status='running',attempts=max_attempts,lease_owner='crashed-worker-2',lease_expires_at=$2,updated_at=$2
		WHERE id=$1`, originalJobID, secondDeathAt.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if swept, err := jobStore.SweepExpired(ctx, secondDeathAt); err != nil || len(swept) != 1 {
		t.Fatalf("second death sweep = %#v/%v", swept, err)
	}
	if repeated, err := jobStore.SweepExpired(ctx, secondDeathAt.Add(time.Microsecond)); err != nil || len(repeated) != 0 {
		t.Fatalf("repeated second transition sweep = %#v/%v", repeated, err)
	}
	var deathEvents, distinctDeathEvents int
	if err := pool.QueryRow(ctx, `SELECT count(*),count(DISTINCT id) FROM platform.outbox_events WHERE event_kind=$1 AND aggregate_id=$2`, jobs.DeadEventKind, originalJobID).Scan(&deathEvents, &distinctDeathEvents); err != nil {
		t.Fatal(err)
	}
	if deathEvents != 2 || distinctDeathEvents != 2 {
		t.Fatalf("death events after replay = %d/%d, want two distinct logical occurrences", deathEvents, distinctDeathEvents)
	}
	if worked, err := dispatcher.RunOnce(ctx); err != nil || !worked {
		t.Fatalf("second death handoff = %v/%v", worked, err)
	}
	if worked, err := runner.RunOnce(ctx); err != nil || !worked {
		t.Fatalf("second death observation = %v/%v", worked, err)
	}
	failures, outcomes = observer.snapshot()
	if len(failures) != 2 || len(outcomes) != 2 {
		t.Fatalf("observations after replayed death = failures:%#v outcomes:%#v", failures, outcomes)
	}
	if failures[1].JobID != originalJobID || failures[1].EventID == uuid.Nil || failures[1].EventID == failures[0].EventID || !failures[1].OccurredAt.Equal(secondDeathAt) || outcomes[1] != failures[1] {
		t.Fatalf("second logical death occurrence = failures:%#v outcomes:%#v", failures, outcomes)
	}

	recursiveID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO platform.jobs
		(id,kind,dedupe_key,payload,status,attempts,max_attempts,available_at,lease_owner,lease_expires_at,created_at,updated_at)
		VALUES ($1,$2,$3,'{}','running',1,1,$4,'crashed-observer',$5,$4,$5)`, recursiveID, jobs.DeadObservationJobKind, uuid.NewString(), now.Add(-time.Hour), now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if swept, err := jobStore.SweepExpired(ctx, now.Add(time.Second)); err != nil || len(swept) != 1 {
		t.Fatalf("observer-job sweep = %#v/%v", swept, err)
	}
	var recursiveEvents int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.outbox_events WHERE event_kind=$1 AND aggregate_id=$2`, jobs.DeadEventKind, recursiveID).Scan(&recursiveEvents); err != nil {
		t.Fatal(err)
	}
	if recursiveEvents != 0 {
		t.Fatalf("observer-job recursive dead events = %d", recursiveEvents)
	}
}

type durableJobObservationRecorder struct {
	mu       sync.Mutex
	failures []jobs.Observation
	outcomes []jobs.Observation
}

func (o *durableJobObservationRecorder) ObserveJobFailure(_ context.Context, observation jobs.Observation) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.failures = append(o.failures, observation)
}

func (o *durableJobObservationRecorder) ObserveJobOutcome(_ context.Context, observation jobs.Observation) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.outcomes = append(o.outcomes, observation)
}

func (o *durableJobObservationRecorder) snapshot() ([]jobs.Observation, []jobs.Observation) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]jobs.Observation(nil), o.failures...), append([]jobs.Observation(nil), o.outcomes...)
}
