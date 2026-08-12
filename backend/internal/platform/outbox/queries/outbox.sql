-- name: ClaimOutboxEvent :one
WITH candidate AS (
    SELECT source.id
    FROM platform.outbox_events AS source
    WHERE source.dispatched_at IS NULL
      AND source.event_kind = ANY(sqlc.arg(registered_kinds)::text[])
      AND (source.next_attempt_at IS NULL OR source.next_attempt_at <= sqlc.arg(now))
      AND (source.dispatch_owner IS NULL OR source.dispatch_lease_expires_at <= sqlc.arg(now))
    ORDER BY COALESCE(source.next_attempt_at, source.occurred_at), source.occurred_at, source.id
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
UPDATE platform.outbox_events AS event
SET dispatch_owner = sqlc.arg(owner), dispatch_lease_expires_at = sqlc.arg(lease_expires_at),
    dispatch_attempts = event.dispatch_attempts + 1
FROM candidate
WHERE event.id = candidate.id
RETURNING event.*;

-- name: InsertHandoffJob :exec
INSERT INTO platform.jobs (
    id, kind, dedupe_key, payload, status, max_attempts,
    available_at, created_at, updated_at
) VALUES (
    sqlc.arg(id), sqlc.arg(kind), sqlc.arg(dedupe_key), sqlc.arg(payload), 'pending', sqlc.arg(max_attempts),
    sqlc.arg(now), sqlc.arg(now), sqlc.arg(now)
)
ON CONFLICT (kind, dedupe_key) DO NOTHING;

-- name: MarkOutboxDispatched :one
UPDATE platform.outbox_events
SET dispatched_at = sqlc.arg(now), dispatch_owner = NULL, dispatch_lease_expires_at = NULL,
    next_attempt_at = NULL, last_error_code = NULL
WHERE id = sqlc.arg(id) AND dispatched_at IS NULL AND dispatch_owner = sqlc.arg(owner)
RETURNING id;

-- name: RecordOutboxDispatchFailure :one
UPDATE platform.outbox_events
SET next_attempt_at = sqlc.arg(next_attempt_at), last_error_code = sqlc.arg(error_code),
    dispatch_owner = NULL, dispatch_lease_expires_at = NULL
WHERE id = sqlc.arg(id) AND dispatched_at IS NULL AND dispatch_owner = sqlc.arg(owner)
RETURNING id;

-- name: CountUndispatchedByKind :many
SELECT event_kind, count(*)::bigint AS event_count
FROM platform.outbox_events
WHERE dispatched_at IS NULL
GROUP BY event_kind
ORDER BY event_kind;
