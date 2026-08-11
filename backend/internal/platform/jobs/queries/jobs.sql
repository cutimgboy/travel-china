-- name: MarkExpiredMaxAttemptJobsDead :many
WITH dead_jobs AS (
    UPDATE platform.jobs
    SET status = 'dead', lease_owner = NULL, lease_expires_at = NULL,
        last_error_code = 'LEASE_EXPIRED_MAX_ATTEMPTS', completed_at = sqlc.arg(now), updated_at = sqlc.arg(now)
    WHERE status = 'running'
      AND lease_expires_at <= sqlc.arg(now)
      AND attempts >= max_attempts
    RETURNING *
), dead_occurrences AS (
    SELECT dead.*,
        md5(
            'platform.job.dead:' || dead.id::text || ':' ||
            extract(epoch FROM dead.completed_at)::text
        )::uuid AS event_id,
        dead.completed_at AS occurred_at
    FROM dead_jobs AS dead
), observation_events AS (
    INSERT INTO platform.outbox_events (
        id,event_kind,aggregate_kind,aggregate_id,payload,occurred_at,created_at
    )
    SELECT
        dead.event_id,
        'platform.job.dead',
        'job',
        dead.id,
        jsonb_build_object(
            'eventId', dead.event_id,
            'occurredAt', dead.occurred_at,
            'jobId', dead.id,
            'kind', dead.kind,
            'dedupeKey', dead.dedupe_key,
            'attempt', dead.attempts,
            'code', 'LEASE_EXPIRED_MAX_ATTEMPTS'
        ),
        sqlc.arg(now),
        sqlc.arg(now)
    FROM dead_occurrences AS dead
    WHERE dead.kind <> 'platform.job.dead.observe'
    ON CONFLICT (id) DO NOTHING
)
SELECT * FROM dead_jobs;

-- name: ClaimJob :one
WITH candidate AS (
    SELECT id
    FROM platform.jobs
    WHERE attempts < max_attempts
      AND (
        (status IN ('pending', 'failed') AND available_at <= sqlc.arg(now))
        OR (status = 'running' AND lease_expires_at <= sqlc.arg(now))
      )
    ORDER BY available_at, created_at, id
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
UPDATE platform.jobs AS job
SET status = 'running', attempts = job.attempts + 1,
    lease_owner = sqlc.arg(owner), lease_expires_at = sqlc.arg(lease_expires_at),
    updated_at = sqlc.arg(now), completed_at = NULL
FROM candidate
WHERE job.id = candidate.id
RETURNING job.*;

-- name: RenewJobLease :one
UPDATE platform.jobs
SET lease_expires_at=sqlc.arg(lease_expires_at),updated_at=sqlc.arg(now)
WHERE id=sqlc.arg(id)
  AND status='running'
  AND lease_owner=sqlc.arg(owner)
  AND lease_expires_at > sqlc.arg(now)
RETURNING id;

-- name: CompleteJob :one
UPDATE platform.jobs
SET status = 'succeeded', lease_owner = NULL, lease_expires_at = NULL,
    completed_at = sqlc.arg(now), updated_at = sqlc.arg(now), last_error_code = NULL
WHERE id = sqlc.arg(id) AND status = 'running' AND lease_owner = sqlc.arg(owner)
  AND lease_expires_at > sqlc.arg(now)
RETURNING id;

-- name: FailJob :one
UPDATE platform.jobs
SET status = CASE WHEN sqlc.arg(permanent)::boolean OR attempts >= max_attempts THEN 'dead' ELSE 'failed' END,
    lease_owner = NULL, lease_expires_at = NULL,
    available_at = sqlc.arg(available_at), last_error_code = sqlc.arg(error_code),
    completed_at = CASE WHEN sqlc.arg(permanent)::boolean OR attempts >= max_attempts THEN sqlc.arg(now)::timestamptz ELSE NULL::timestamptz END,
    updated_at = sqlc.arg(now)::timestamptz
WHERE id = sqlc.arg(id) AND status = 'running' AND lease_owner = sqlc.arg(owner)
  AND lease_expires_at > sqlc.arg(now)
RETURNING id;

-- name: ReplayDeadJobWithAudit :one
SELECT platform.replay_dead_job(
    sqlc.arg(job_id),sqlc.arg(operator_id),sqlc.arg(operator_name),sqlc.arg(reason)
) AS replayed;

-- name: EnqueueJob :one
INSERT INTO platform.jobs (
    id, kind, dedupe_key, payload, status, max_attempts,
    available_at, created_at, updated_at
) VALUES (
    sqlc.arg(id), sqlc.arg(kind), sqlc.arg(dedupe_key), sqlc.arg(payload), 'pending', sqlc.arg(max_attempts),
    sqlc.arg(now), sqlc.arg(now), sqlc.arg(now)
)
ON CONFLICT (kind, dedupe_key) DO NOTHING
RETURNING id;
