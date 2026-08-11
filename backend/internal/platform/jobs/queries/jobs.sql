-- name: MarkExpiredMaxAttemptJobsDead :many
UPDATE platform.jobs
SET status = 'dead', lease_owner = NULL, lease_expires_at = NULL,
    last_error_code = 'LEASE_EXPIRED_MAX_ATTEMPTS', completed_at = sqlc.arg(now), updated_at = sqlc.arg(now)
WHERE status = 'running'
  AND lease_expires_at <= sqlc.arg(now)
  AND attempts >= max_attempts
RETURNING *;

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

-- name: ReplayDeadJob :one
UPDATE platform.jobs
SET status = 'pending', attempts = 0, available_at = sqlc.arg(now),
    lease_owner = NULL, lease_expires_at = NULL, last_error_code = NULL,
    completed_at = NULL, updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND status = 'dead'
RETURNING *;

-- name: LockJobForReplay :one
SELECT * FROM platform.jobs WHERE id=sqlc.arg(id) FOR UPDATE;

-- name: InsertJobReplayAudit :exec
INSERT INTO platform.audit_log (
    id,actor_id,actor_name,action,object_kind,object_id,
    before_state,after_state,request_id,occurred_at
) VALUES (
    sqlc.arg(id),sqlc.arg(actor_id),sqlc.arg(actor_name),'platform.job.replayed','job',sqlc.arg(job_id),
    sqlc.arg(before_state),sqlc.arg(after_state),sqlc.arg(request_id),sqlc.arg(occurred_at)
);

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
