-- name: OutboxSchemaProbe :one
SELECT 1::bigint AS schema_version;
