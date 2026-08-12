package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestStorePostgresBehavior(t *testing.T) {
	ctx := context.Background()
	pool := jobsTestPool(t, ctx)
	for _, test := range []struct {
		name string
		run  func(*testing.T, context.Context, *pgxpool.Pool)
	}{
		{name: "two workers claim different jobs with skip locked", run: testTwoWorkersClaimDifferentJobsWithSkipLocked},
		{name: "two workers competing for one job produce one lease owner", run: testTwoWorkersCompetingForOneJobProduceOneLeaseOwner},
		{name: "locked first job is skipped without waiting", run: testLockedFirstJobIsSkippedWithoutWaiting},
		{name: "expired lease is reclaimed and old owner cannot complete", run: testExpiredLeaseIsReclaimedAndOldOwnerCannotComplete},
		{name: "runner heartbeat prevents reclaim while long handler is active", run: testRunnerHeartbeatPreventsReclaimWhileHandlerIsActive},
		{name: "expired max-attempt sweep returns the transitioned job once", run: testExpiredMaxAttemptSweepReturnsStableJobOnce},
		{name: "dead job can be manually replayed", run: testDeadJobCanBeManuallyReplayed},
		{name: "audit failure rolls replay back", run: testReplayAuditFailureRollsJobBack},
		{name: "jobctl role executes replay function without table mutation privileges", run: testJobctlLeastPrivilegeReplay},
		{name: "two enqueuers deduplicate the same maintenance window", run: testTwoEnqueuersDeduplicateMaintenanceWindow},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := pool.Exec(ctx, `TRUNCATE platform.jobs, platform.outbox_events`); err != nil {
				t.Fatalf("reset jobs: %v", err)
			}
			test.run(t, ctx, pool)
		})
	}
}

func testExpiredMaxAttemptSweepReturnsStableJobOnce(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	jobID := uuid.New()
	insertJob(t, ctx, pool, jobID, "poi_import.process", "stable-dedupe", now.Add(-time.Hour), 1)
	if _, err := pool.Exec(ctx, `UPDATE platform.jobs SET status='running',attempts=1,lease_owner='lost-worker',lease_expires_at=$2,updated_at=$2 WHERE id=$1`, jobID, now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	store := NewStore(pool)
	dead, err := store.SweepExpired(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(dead) != 1 || dead[0].ID != jobID || dead[0].Kind != "poi_import.process" || dead[0].DedupeKey != "stable-dedupe" || dead[0].Attempts != 1 || dead[0].Status != jobs.StatusDead || dead[0].LastErrorCode != jobs.CodeLeaseExpiredMaxAttempts || dead[0].CompletedAt == nil {
		t.Fatalf("swept dead job = %#v", dead)
	}
	var eventID uuid.UUID
	var eventPayload []byte
	if err := pool.QueryRow(ctx, `SELECT id,payload FROM platform.outbox_events WHERE event_kind='platform.job.dead' AND aggregate_id=$1`, jobID).Scan(&eventID, &eventPayload); err != nil {
		t.Fatalf("durable dead-job observation event: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(eventPayload, &payload); err != nil {
		t.Fatal(err)
	}
	decoded, err := jobs.DecodeDeadObservationPayload(eventPayload)
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) != 7 || decoded.EventID != eventID || !decoded.OccurredAt.Equal(now) || payload["jobId"] != jobID.String() || payload["kind"] != "poi_import.process" || payload["dedupeKey"] != "stable-dedupe" || payload["attempt"] != float64(1) || payload["code"] != jobs.CodeLeaseExpiredMaxAttempts {
		t.Fatalf("dead-job event payload = %#v", payload)
	}
	if repeated, err := store.SweepExpired(ctx, now.Add(time.Second)); err != nil || len(repeated) != 0 {
		t.Fatalf("repeated sweep = %#v, %v", repeated, err)
	}
	var repeatedEventID uuid.UUID
	var eventCount int
	if err := pool.QueryRow(ctx, `SELECT id,(SELECT count(*) FROM platform.outbox_events WHERE event_kind='platform.job.dead' AND aggregate_id=$1) FROM platform.outbox_events WHERE event_kind='platform.job.dead' AND aggregate_id=$1 LIMIT 1`, jobID).Scan(&repeatedEventID, &eventCount); err != nil {
		t.Fatal(err)
	}
	if eventCount != 1 || repeatedEventID != eventID {
		t.Fatalf("repeated sweep events = %d/%s, want one stable %s", eventCount, repeatedEventID, eventID)
	}
}

func testRunnerHeartbeatPreventsReclaimWhileHandlerIsActive(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	id := uuid.New()
	insertJob(t, ctx, pool, id, "slow", id.String(), now, 3)
	store := NewStore(pool)
	started := make(chan struct{})
	release := make(chan struct{})
	runner := jobs.NewRunner(store, map[string]jobs.Handler{"slow": blockingStoreHandler{started: started, release: release}}, "worker-a", 300*time.Millisecond, time.Millisecond)
	done := make(chan error, 1)
	go func() {
		_, err := runner.RunOnce(ctx)
		done <- err
	}()
	<-started
	time.Sleep(450 * time.Millisecond)
	if reclaimed, ok, err := store.Claim(ctx, "worker-b", time.Now().UTC(), 300*time.Millisecond); err != nil || ok {
		close(release)
		<-done
		t.Fatalf("claim after original lease = %#v, %v, %v; heartbeat should retain owner", reclaimed, ok, err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	var status, owner string
	var attempts int
	if err := pool.QueryRow(ctx, `SELECT status,coalesce(lease_owner,''),attempts FROM platform.jobs WHERE id=$1`, id).Scan(&status, &owner, &attempts); err != nil {
		t.Fatal(err)
	}
	if status != "succeeded" || owner != "" || attempts != 1 {
		t.Fatalf("heartbeating job = status:%s owner:%s attempts:%d", status, owner, attempts)
	}
}

type blockingStoreHandler struct {
	started chan<- struct{}
	release <-chan struct{}
}

func (blockingStoreHandler) Kind() string { return "slow" }

func (h blockingStoreHandler) Handle(context.Context, jobs.Job) error {
	close(h.started)
	<-h.release
	return nil
}

func testTwoEnqueuersDeduplicateMaintenanceWindow(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	now := time.Date(2026, 8, 11, 14, 0, 0, 0, time.UTC)
	spec := jobs.Spec{Kind: "reference.reconcile", DedupeKey: "reference.reconcile:2026-08-11T14:00:00Z", Payload: []byte(`{}`), MaxAttempts: 3}
	start := make(chan struct{})
	results := make(chan bool, 2)
	errs := make(chan error, 2)
	var wait sync.WaitGroup
	for range 2 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			scheduled, err := NewStore(pool).Enqueue(ctx, spec, now)
			if err != nil {
				errs <- err
				return
			}
			results <- scheduled
		}()
	}
	close(start)
	wait.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("schedule maintenance: %v", err)
	}
	close(results)
	winners := 0
	for scheduled := range results {
		if scheduled {
			winners++
		}
	}
	var count int
	var status string
	if err := pool.QueryRow(ctx, `SELECT count(*),min(status) FROM platform.jobs WHERE kind=$1 AND dedupe_key=$2`, spec.Kind, spec.DedupeKey).Scan(&count, &status); err != nil {
		t.Fatal(err)
	}
	if winners != 1 || count != 1 || status != string(jobs.StatusPending) {
		t.Fatalf("deduplicated scheduling = winners:%d count:%d status:%s", winners, count, status)
	}
}

func testTwoWorkersCompetingForOneJobProduceOneLeaseOwner(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	id := uuid.New()
	insertJob(t, ctx, pool, id, "work", id.String(), now, 3)
	store := NewStore(pool)
	start := make(chan struct{})
	results := make(chan jobs.Job, 2)
	errs := make(chan error, 2)
	var wait sync.WaitGroup
	for _, owner := range []string{"worker-a", "worker-b"} {
		wait.Add(1)
		go func(owner string) {
			defer wait.Done()
			<-start
			job, ok, err := store.Claim(ctx, owner, now, time.Minute)
			if err != nil {
				errs <- err
				return
			}
			if ok {
				results <- job
			}
		}(owner)
	}
	close(start)
	wait.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("competing claim: %v", err)
	}
	close(results)
	claimed := make([]jobs.Job, 0, 1)
	for job := range results {
		claimed = append(claimed, job)
	}
	if len(claimed) != 1 || claimed[0].ID != id || (claimed[0].LeaseOwner != "worker-a" && claimed[0].LeaseOwner != "worker-b") {
		t.Fatalf("competing claims = %#v, want exactly one owner", claimed)
	}
}

func testLockedFirstJobIsSkippedWithoutWaiting(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	firstID := uuid.MustParse("10000000-0000-4000-8000-000000000001")
	secondID := uuid.MustParse("10000000-0000-4000-8000-000000000002")
	insertJob(t, ctx, pool, firstID, "work", firstID.String(), now, 3)
	insertJob(t, ctx, pool, secondID, "work", secondID.String(), now.Add(time.Second), 3)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, `SELECT id FROM platform.jobs WHERE id=$1 FOR UPDATE`, firstID); err != nil {
		t.Fatalf("lock first job: %v", err)
	}
	claimCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	claimed, ok, err := NewStore(pool).Claim(claimCtx, "worker-b", now.Add(time.Second), time.Minute)
	if err != nil || !ok || claimed.ID != secondID {
		t.Fatalf("claim while first locked = %#v, %v, %v; want second job", claimed, ok, err)
	}
}

func testTwoWorkersClaimDifferentJobsWithSkipLocked(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	ids := []uuid.UUID{uuid.New(), uuid.New()}
	for _, id := range ids {
		insertJob(t, ctx, pool, id, "work", id.String(), now, 3)
	}

	store := NewStore(pool)
	claimed := make(chan jobs.Job, 2)
	errs := make(chan error, 2)
	var wait sync.WaitGroup
	for _, owner := range []string{"worker-a", "worker-b"} {
		wait.Add(1)
		go func(owner string) {
			defer wait.Done()
			job, ok, err := store.Claim(ctx, owner, now, time.Minute)
			if err != nil {
				errs <- err
				return
			}
			if !ok {
				errs <- sql.ErrNoRows
				return
			}
			claimed <- job
		}(owner)
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent claim: %v", err)
	}
	close(claimed)
	seen := make(map[uuid.UUID]string)
	for job := range claimed {
		seen[job.ID] = job.LeaseOwner
	}
	if len(seen) != 2 || seen[ids[0]] == seen[ids[1]] {
		t.Fatalf("concurrent claims = %#v", seen)
	}
}

func testExpiredLeaseIsReclaimedAndOldOwnerCannotComplete(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	id := uuid.New()
	insertJob(t, ctx, pool, id, "work", id.String(), now, 3)
	store := NewStore(pool)

	first, ok, err := store.Claim(ctx, "worker-a", now, time.Minute)
	if err != nil || !ok {
		t.Fatalf("first claim = %#v, %v, %v", first, ok, err)
	}
	if _, ok, err := store.Claim(ctx, "worker-b", now.Add(59*time.Second), time.Minute); err != nil || ok {
		t.Fatalf("early reclaim = %v, %v; want false, nil", ok, err)
	}
	if completed, err := store.Complete(ctx, id, "worker-a", now.Add(time.Minute)); err != nil || completed {
		t.Fatalf("expired owner complete before reclaim = %v, %v; want false, nil", completed, err)
	}
	if failed, err := store.Fail(ctx, id, "worker-a", now.Add(time.Minute), now.Add(2*time.Minute), "HANDLER_FAILED", false); err != nil || failed {
		t.Fatalf("expired owner fail before reclaim = %v, %v; want false, nil", failed, err)
	}
	second, ok, err := store.Claim(ctx, "worker-b", now.Add(time.Minute), time.Minute)
	if err != nil || !ok || second.Attempts != 2 || second.LeaseOwner != "worker-b" {
		t.Fatalf("expired reclaim = %#v, %v, %v", second, ok, err)
	}
	if completed, err := store.Complete(ctx, id, "worker-a", now.Add(time.Minute)); err != nil || completed {
		t.Fatalf("old owner complete = %v, %v", completed, err)
	}
	if completed, err := store.Complete(ctx, id, "worker-b", now.Add(time.Minute)); err != nil || !completed {
		t.Fatalf("current owner complete = %v, %v", completed, err)
	}
}

func testDeadJobCanBeManuallyReplayed(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	id := uuid.New()
	insertJob(t, ctx, pool, id, "work", id.String(), now, 1)
	store := NewStore(pool)
	if _, ok, err := store.Claim(ctx, "worker-a", now, time.Minute); err != nil || !ok {
		t.Fatalf("claim = %v, %v", ok, err)
	}
	if failed, err := store.Fail(ctx, id, "worker-a", now, now.Add(time.Second), "HANDLER_FAILED", false); err != nil || !failed {
		t.Fatalf("fail = %v, %v", failed, err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM platform.jobs WHERE id=$1`, id).Scan(&status); err != nil || status != "dead" {
		t.Fatalf("status = %q, %v; want dead", status, err)
	}
	operatorID := uuid.New()
	request := jobs.ReplayRequest{JobID: id, OperatorID: operatorID, OperatorName: "Li Wei", Reason: "confirmed transient outage"}
	if replayed, err := store.Replay(ctx, request); err != nil || !replayed {
		t.Fatalf("replay = %v, %v", replayed, err)
	}
	var auditActor uuid.UUID
	var actorName, action, objectKind, reason, beforeStatus, afterStatus string
	if err := pool.QueryRow(ctx, `SELECT actor_id,actor_name,action,object_kind,after_state->>'reason',before_state->>'status',after_state->>'status' FROM platform.audit_log WHERE object_id=$1`, id).Scan(&auditActor, &actorName, &action, &objectKind, &reason, &beforeStatus, &afterStatus); err != nil {
		t.Fatal(err)
	}
	if auditActor != operatorID || actorName != "Li Wei" || action != "platform.job.replayed" || objectKind != "job" || reason != request.Reason || beforeStatus != "dead" || afterStatus != "pending" {
		t.Fatalf("replay audit = actor:%s/%s action:%s kind:%s reason:%s states:%s/%s", auditActor, actorName, action, objectKind, reason, beforeStatus, afterStatus)
	}
	replayed, ok, err := store.Claim(ctx, "worker-b", now.Add(time.Minute), time.Minute)
	if err != nil || !ok || replayed.Attempts != 1 {
		t.Fatalf("replayed claim = %#v, %v, %v", replayed, ok, err)
	}
}

func testReplayAuditFailureRollsJobBack(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	id := uuid.New()
	insertJob(t, ctx, pool, id, "work", id.String(), now, 1)
	store := NewStore(pool)
	if _, ok, err := store.Claim(ctx, "worker-a", now, time.Minute); err != nil || !ok {
		t.Fatalf("claim = %v, %v", ok, err)
	}
	if failed, err := store.Fail(ctx, id, "worker-a", now, now, "HANDLER_FAILED", false); err != nil || !failed {
		t.Fatalf("fail = %v, %v", failed, err)
	}
	if _, err := pool.Exec(ctx, `CREATE FUNCTION platform.reject_job_replay_audit_test() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'audit unavailable'; END $$; CREATE TRIGGER reject_job_replay_audit_test BEFORE INSERT ON platform.audit_log FOR EACH ROW WHEN (NEW.action='platform.job.replayed') EXECUTE FUNCTION platform.reject_job_replay_audit_test()`); err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS reject_job_replay_audit_test ON platform.audit_log; DROP FUNCTION IF EXISTS platform.reject_job_replay_audit_test()`)
	request := jobs.ReplayRequest{JobID: id, OperatorID: uuid.New(), OperatorName: "Li Wei", Reason: "must be audited"}
	if replayed, err := store.Replay(ctx, request); err == nil || replayed {
		t.Fatalf("replay with rejected audit = %v, %v", replayed, err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM platform.jobs WHERE id=$1`, id).Scan(&status); err != nil || status != "dead" {
		t.Fatalf("job after audit rollback = %q, %v", status, err)
	}
}

func testJobctlLeastPrivilegeReplay(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	const roleName = "travel_jobctl_test"
	const password = "least-privilege-test"
	if _, err := pool.Exec(ctx, `CREATE ROLE travel_jobctl_test LOGIN PASSWORD 'least-privilege-test'`); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(context.Background(), `DROP ROLE IF EXISTS travel_jobctl_test`)
	}()
	for _, grant := range []string{
		`GRANT CONNECT ON DATABASE travel_china TO travel_jobctl_test`,
		`GRANT USAGE ON SCHEMA platform TO travel_jobctl_test`,
		`GRANT EXECUTE ON FUNCTION platform.replay_dead_job(uuid,uuid,text,text) TO travel_jobctl_test`,
	} {
		if _, err := pool.Exec(ctx, grant); err != nil {
			t.Fatalf("least-privilege grant %q: %v", grant, err)
		}
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	jobID, operatorID := uuid.New(), uuid.New()
	insertJob(t, ctx, pool, jobID, "work", uuid.NewString(), now, 1)
	if _, err := pool.Exec(ctx, `UPDATE platform.jobs SET status='dead',attempts=1,last_error_code='HANDLER_FAILED',completed_at=$2,updated_at=$2 WHERE id=$1`, jobID, now); err != nil {
		t.Fatal(err)
	}
	config := pool.Config().Copy()
	config.ConnConfig.User = roleName
	config.ConnConfig.Password = password
	leastPool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer leastPool.Close()
	if err := leastPool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	for _, suppliedTime := range []string{"infinity", time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339Nano)} {
		controlledJobID := uuid.New()
		insertJob(t, ctx, pool, controlledJobID, "work", uuid.NewString(), now, 1)
		if _, err := pool.Exec(ctx, `UPDATE platform.jobs SET status='dead',attempts=1,last_error_code='HANDLER_FAILED',completed_at=$2,updated_at=$2 WHERE id=$1`, controlledJobID, now); err != nil {
			t.Fatal(err)
		}
		var replayed bool
		err := leastPool.QueryRow(ctx, `SELECT platform.replay_dead_job($1,$2,$3,$4,$5::timestamptz)`,
			controlledJobID, uuid.New(), "Li Wei", "caller-controlled chronology", suppliedTime).Scan(&replayed)
		if err == nil {
			t.Errorf("five-argument replay accepted caller-controlled time %q (replayed=%v)", suppliedTime, replayed)
		}
	}
	var databaseBefore time.Time
	if err := pool.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&databaseBefore); err != nil {
		t.Fatal(err)
	}
	request := jobs.ReplayRequest{JobID: jobID, OperatorID: operatorID, OperatorName: "Li Wei", Reason: "verified transient outage"}
	if replayed, err := NewStore(leastPool).Replay(ctx, request); err != nil || !replayed {
		t.Fatalf("least-privilege replay = %v/%v", replayed, err)
	}
	var databaseAfter time.Time
	if err := pool.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&databaseAfter); err != nil {
		t.Fatal(err)
	}
	if _, err := leastPool.Exec(ctx, `UPDATE platform.jobs SET status='dead' WHERE id=$1`, jobID); err == nil {
		t.Fatal("jobctl role directly updated platform.jobs")
	}
	if _, err := leastPool.Exec(ctx, `INSERT INTO platform.audit_log (id,action,object_kind,object_id,before_state,request_id,occurred_at) VALUES ($1,'forged','job',$2,'{}','forged',now())`, uuid.New(), jobID); err == nil {
		t.Fatal("jobctl role directly inserted platform.audit_log")
	}

	var status string
	var auditActor uuid.UUID
	var actorName, reason string
	var availableAt, updatedAt, auditOccurredAt time.Time
	if err := pool.QueryRow(ctx, `SELECT status,available_at,updated_at FROM platform.jobs WHERE id=$1`, jobID).Scan(&status, &availableAt, &updatedAt); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT actor_id,actor_name,after_state->>'reason',occurred_at FROM platform.audit_log WHERE action='platform.job.replayed' AND object_id=$1`, jobID).Scan(&auditActor, &actorName, &reason, &auditOccurredAt); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || auditActor != operatorID || actorName != request.OperatorName || reason != request.Reason || !availableAt.Equal(updatedAt) || !availableAt.Equal(auditOccurredAt) || availableAt.Before(databaseBefore) || availableAt.After(databaseAfter) {
		t.Fatalf("least-privilege replay state/audit = %s %s/%q/%q chronology:%s/%s/%s window:%s..%s", status, auditActor, actorName, reason, availableAt, updatedAt, auditOccurredAt, databaseBefore, databaseAfter)
	}
}

func insertJob(t testing.TB, ctx context.Context, pool *pgxpool.Pool, id uuid.UUID, kind, dedupe string, available time.Time, maxAttempts int) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO platform.jobs (id,kind,dedupe_key,payload,status,max_attempts,available_at,created_at,updated_at) VALUES ($1,$2,$3,'{}','pending',$4,$5,$5,$5)`, id, kind, dedupe, maxAttempts, available); err != nil {
		t.Fatalf("insert job: %v", err)
	}
}

func jobsTestPool(t testing.TB, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	container, err := postgres.Run(ctx, "postgis/postgis:16-3.4", postgres.WithDatabase("travel_china"), postgres.WithUsername("travel"), postgres.WithPassword("travel"), postgres.BasicWaitStrategies())
	if err != nil {
		t.Fatalf("start PostGIS: %v", err)
	}
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("PostGIS DSN: %v", err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../../../../.."))
	if err := goose.UpContext(ctx, db, filepath.Join(root, "db/migrations")); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_ = db.Close()
		_ = container.Terminate(context.Background())
	})
	return pool
}
