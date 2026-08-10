-- name: InsertPOIStatusLog :exec
INSERT INTO content.poi_status_log (
    id, poi_id, actor_id, actor_name, action, before_version,
    after_version, note, before_state, after_state, request_id, client_ip, occurred_at
) VALUES (
    sqlc.arg(id), sqlc.arg(poi_id), sqlc.narg(actor_id)::uuid,
    sqlc.narg(actor_name)::text, sqlc.arg(action),
    sqlc.narg(before_version)::bigint, sqlc.narg(after_version)::bigint,
    sqlc.narg(note)::text, sqlc.narg(before_state)::jsonb, sqlc.narg(after_state)::jsonb,
    sqlc.arg(request_id), sqlc.narg(client_ip)::text::inet, sqlc.arg(occurred_at)
);

-- name: InsertAuditLog :exec
INSERT INTO platform.audit_log (
    id, actor_id, actor_name, action, object_kind, object_id,
    before_state, after_state, request_id, client_ip, occurred_at
) VALUES (
    sqlc.arg(id), sqlc.narg(actor_id)::uuid, sqlc.narg(actor_name)::text,
    sqlc.arg(action), sqlc.arg(object_kind), sqlc.arg(object_id),
    sqlc.narg(before_state)::jsonb, sqlc.narg(after_state)::jsonb,
    sqlc.arg(request_id), sqlc.narg(client_ip)::text::inet, sqlc.arg(occurred_at)
);

-- name: InsertOutboxEvent :exec
INSERT INTO platform.outbox_events (
    id, event_kind, aggregate_kind, aggregate_id, payload, occurred_at
) VALUES (
    sqlc.arg(id), sqlc.arg(event_kind), sqlc.arg(aggregate_kind),
    sqlc.arg(aggregate_id), sqlc.arg(payload)::jsonb, sqlc.arg(occurred_at)
);
