-- name: FindImportBatch :one
SELECT * FROM content.poi_import_batches WHERE file_sha256 = $1 AND parser_version = $2;

-- name: LockImportBatchSHA :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(file_sha256), 0));

-- name: FindEarliestImportBatchBySHA :one
SELECT *
FROM content.poi_import_batches
WHERE file_sha256 = $1
ORDER BY created_at, id
LIMIT 1;

-- name: InsertImportBatch :one
INSERT INTO content.poi_import_batches (
    id, storage_key, original_filename, file_sha256, file_size, mime_type,
    source_kind, trust_level, scope_city, source_timezone, parser_version,
    normalizer_version, matcher_version, uploaded_by_id, source_batch_id,
    status, version, created_at, updated_at
)
VALUES (
    $1, $2, $3, $4, $5, $6,
    'crawler_spreadsheet', 'unverified', $7, $8, $9,
    $10, $11, $12, $13,
    'uploaded', 1, $14, $14
)
ON CONFLICT (file_sha256, parser_version) DO NOTHING
RETURNING *;

-- name: InsertImportOutbox :exec
INSERT INTO platform.outbox_events (id,event_kind,aggregate_kind,aggregate_id,payload,occurred_at) VALUES ($1,'poi_import.process.requested','poi_import_batch',$2,$3,$4);

-- name: GetImportRecord :one
SELECT * FROM content.poi_import_records WHERE id = $1;

-- name: LockImportRecordForResolution :one
SELECT * FROM content.poi_import_records WHERE id = $1 FOR UPDATE;

-- name: FindImportResolutionAudit :one
SELECT id
FROM platform.audit_log
WHERE object_kind = 'poi_import_record'
  AND object_id = $1
  AND action IN ('poi_import.record.resolved', 'poi_import.record.ignored')
LIMIT 1;

-- name: GetImportBatch :one
SELECT * FROM content.poi_import_batches WHERE id = $1;

-- name: ListImportRecords :many
SELECT *
FROM content.poi_import_records
WHERE batch_id = sqlc.arg(batch_id)
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)
  AND (
    sqlc.narg(after_row_number)::integer IS NULL
    OR (row_number, id) > (sqlc.narg(after_row_number)::integer, sqlc.narg(after_id)::uuid)
  )
ORDER BY row_number, id
LIMIT sqlc.arg(row_limit);
