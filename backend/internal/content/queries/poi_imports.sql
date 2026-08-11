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

-- name: GetImportRecordBatchID :one
SELECT batch_id FROM content.poi_import_records WHERE id = $1;

-- name: LockImportBatchForResolution :one
SELECT * FROM content.poi_import_batches WHERE id = $1 FOR UPDATE;

-- name: StartImportBatchApplying :one
UPDATE content.poi_import_batches
SET status='applying',completed_at=NULL,updated_at=sqlc.arg(now),version=version+1
WHERE id=sqlc.arg(id) AND status='ready_for_review'
RETURNING *;

-- name: RefreshImportBatchReviewProgress :one
WITH progress AS (
    SELECT
        count(*) FILTER (WHERE status IN ('unmatched','suggested_match'))::integer AS pending,
        count(*) FILTER (WHERE status='ignored')::integer AS ignored,
        count(*) FILTER (WHERE status='invalid')::integer AS failed
    FROM content.poi_import_records
    WHERE batch_id=sqlc.arg(id)
)
UPDATE content.poi_import_batches AS batch
SET pending_review_records=progress.pending,
    ignored_records=progress.ignored,
    failed_records=progress.failed,
    status=CASE WHEN progress.pending=0 THEN 'completed' ELSE 'applying' END,
    completed_at=CASE WHEN progress.pending=0 THEN sqlc.arg(now)::timestamptz ELSE NULL::timestamptz END,
    updated_at=sqlc.arg(now),version=batch.version+1
FROM progress
WHERE batch.id=sqlc.arg(id) AND batch.status='applying'
RETURNING batch.*;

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

-- name: LockImportProcessAttempt :one
SELECT id,kind,dedupe_key,payload,status,attempts,lease_owner,lease_expires_at
FROM platform.jobs
WHERE id = sqlc.arg(id)
FOR SHARE;

-- name: LockImportBatchForProcessing :one
SELECT * FROM content.poi_import_batches WHERE id = sqlc.arg(id) FOR UPDATE;

-- name: GetImportOperationalSignals :many
WITH signals(signal_group, signal_code, total_count, oldest_at) AS (
    SELECT 'batch_status'::text, status, count(*)::bigint, NULL::timestamptz
    FROM content.poi_import_batches GROUP BY status
    UNION ALL
    SELECT 'record_status', status, count(*)::bigint, NULL::timestamptz
    FROM content.poi_import_records GROUP BY status
    UNION ALL
    SELECT 'quality', CASE quality_code
        WHEN 'missing_coordinates' THEN quality_code
        WHEN 'missing_media' THEN quality_code
        WHEN 'invalid_phone' THEN quality_code
        WHEN 'invalid_price' THEN quality_code
        WHEN 'invalid_collected_at' THEN quality_code
        WHEN 'invalid_opening_hours' THEN quality_code
        WHEN 'building_only_address' THEN quality_code
        ELSE 'unknown' END,
        count(*)::bigint, NULL::timestamptz
    FROM content.poi_import_records record
    CROSS JOIN LATERAL unnest(record.quality_codes) AS quality_code
    GROUP BY 2
    UNION ALL
    SELECT 'flow', 'candidates', count(*)::bigint, NULL::timestamptz FROM content.poi_import_matches
    UNION ALL
    SELECT 'flow', 'accepted', count(*)::bigint, NULL::timestamptz FROM content.poi_import_matches WHERE decision='accepted'
    UNION ALL
    SELECT 'flow', 'created_drafts', count(*)::bigint, NULL::timestamptz FROM content.poi_import_records WHERE status='create_draft' AND final_decision='create_draft' AND linked_poi_id IS NOT NULL
    UNION ALL
    SELECT 'flow', 'ignored', count(*)::bigint, NULL::timestamptz FROM content.poi_import_records WHERE status='ignored' AND final_decision='ignore'
    UNION ALL
    SELECT 'flow', 'field_suggestions', count(*)::bigint, NULL::timestamptz FROM content.poi_import_field_changes
    UNION ALL
    SELECT 'failure_stage', CASE error_code
        WHEN 'IMPORT_CLAIM_FAILED' THEN 'claim'
        WHEN 'OBJECT_OPEN_FAILED' THEN 'object_open'
        WHEN 'OBJECT_READ_FAILED' THEN 'object_read'
        WHEN 'IMPORT_FILE_INVALID' THEN 'file_validation'
        WHEN 'IMPORT_TIMEZONE_INVALID' THEN 'timezone_validation'
        WHEN 'IMPORT_VERSION_MISMATCH' THEN 'version_validation'
        WHEN 'MATCH_TARGET_UNAVAILABLE' THEN 'match_target'
        WHEN 'MATCH_GENERATION_FAILED' THEN 'match_generation'
        WHEN 'IMPORT_COMMIT_FAILED' THEN 'commit'
        ELSE 'unknown' END,
        count(*)::bigint, NULL::timestamptz
    FROM content.poi_import_batches WHERE status='failed' GROUP BY 2
    UNION ALL
    SELECT 'oldest_pending', 'age', count(*)::bigint, min(created_at)
    FROM content.poi_import_batches WHERE status IN ('uploaded','processing','ready_for_review','applying')
)
SELECT signal_group, signal_code, total_count, oldest_at
FROM signals
ORDER BY signal_group, signal_code;

-- name: ClaimImportBatchProcessing :one
UPDATE content.poi_import_batches
SET status = 'processing', job_id = sqlc.arg(job_id),
    started_at = COALESCE(started_at, sqlc.arg(now)), completed_at = NULL,
    error_code = NULL, error_summary = NULL, version = version + 1, updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND status IN ('uploaded', 'processing', 'failed')
RETURNING *;

-- name: ResolveImportScopeCity :one
SELECT id
FROM content.cities
WHERE deleted_at IS NULL
  AND (
    lower(code) = lower(split_part(sqlc.arg(scope), '/', 1))
    OR id::text = split_part(sqlc.arg(scope), '/', 1)
  )
ORDER BY id
LIMIT 1;

-- name: LockImportMatchCandidates :many
SELECT id,city_id,(deleted_at IS NOT NULL)::boolean AS deleted
FROM content.pois
WHERE id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY id
FOR SHARE;

-- name: UpsertProcessedImportRecord :exec
INSERT INTO content.poi_import_records (
    id,batch_id,row_number,source_record_id,raw_payload,
    raw_name,normalized_name,normalization_version,raw_address,normalized_address,
    raw_phone,normalized_phone,raw_city,raw_primary_category,raw_secondary_category,
    raw_tags,raw_opening_hours,raw_price,raw_rating,raw_ranking,raw_review_count,raw_summary,collected_at,
    parsed_poi_category,parsed_explore_category,parsed_explore_subcategory,parsed_price_cny,parsed_opening_periods,
    quality_codes,status,version,created_at,updated_at
) VALUES (
    sqlc.arg(id),sqlc.arg(batch_id),sqlc.arg(row_number),sqlc.narg(source_record_id),sqlc.arg(raw_payload),
    sqlc.narg(raw_name),sqlc.narg(normalized_name),sqlc.arg(normalization_version),sqlc.narg(raw_address),sqlc.narg(normalized_address),
    sqlc.narg(raw_phone),sqlc.narg(normalized_phone),sqlc.narg(raw_city),sqlc.narg(raw_primary_category),sqlc.narg(raw_secondary_category),
    sqlc.arg(raw_tags),sqlc.narg(raw_opening_hours),sqlc.narg(raw_price),sqlc.narg(raw_rating),sqlc.narg(raw_ranking),sqlc.narg(raw_review_count),sqlc.narg(raw_summary),sqlc.narg(collected_at),
    sqlc.narg(parsed_poi_category),sqlc.narg(parsed_explore_category),sqlc.narg(parsed_explore_subcategory),sqlc.narg(parsed_price_cny),sqlc.narg(parsed_opening_periods),
    sqlc.arg(quality_codes),sqlc.arg(status),1,sqlc.arg(now),sqlc.arg(now)
)
ON CONFLICT (batch_id,row_number) DO UPDATE SET
    source_record_id=EXCLUDED.source_record_id,raw_payload=EXCLUDED.raw_payload,
    raw_name=EXCLUDED.raw_name,normalized_name=EXCLUDED.normalized_name,normalization_version=EXCLUDED.normalization_version,
    raw_address=EXCLUDED.raw_address,normalized_address=EXCLUDED.normalized_address,
    raw_phone=EXCLUDED.raw_phone,normalized_phone=EXCLUDED.normalized_phone,
    raw_city=EXCLUDED.raw_city,raw_primary_category=EXCLUDED.raw_primary_category,raw_secondary_category=EXCLUDED.raw_secondary_category,
    raw_tags=EXCLUDED.raw_tags,raw_opening_hours=EXCLUDED.raw_opening_hours,raw_price=EXCLUDED.raw_price,
    raw_rating=EXCLUDED.raw_rating,raw_ranking=EXCLUDED.raw_ranking,raw_review_count=EXCLUDED.raw_review_count,raw_summary=EXCLUDED.raw_summary,
    collected_at=EXCLUDED.collected_at,parsed_poi_category=EXCLUDED.parsed_poi_category,
    parsed_explore_category=EXCLUDED.parsed_explore_category,parsed_explore_subcategory=EXCLUDED.parsed_explore_subcategory,
    parsed_price_cny=EXCLUDED.parsed_price_cny,parsed_opening_periods=EXCLUDED.parsed_opening_periods,
    quality_codes=EXCLUDED.quality_codes,status=EXCLUDED.status,version=content.poi_import_records.version+1,updated_at=EXCLUDED.updated_at;

-- name: CompleteImportBatchProcessing :one
UPDATE content.poi_import_batches
SET status='ready_for_review',total_records=sqlc.arg(total_records),valid_records=sqlc.arg(valid_records),
    pending_review_records=sqlc.arg(pending_review_records),failed_records=sqlc.arg(failed_records),
    completed_at=NULL,updated_at=sqlc.arg(now),version=version+1
WHERE id=sqlc.arg(id) AND status='processing' AND job_id=sqlc.arg(job_id)
RETURNING id;

-- name: FailImportBatchProcessing :one
UPDATE content.poi_import_batches
SET status='failed',error_code=sqlc.arg(error_code),error_summary=sqlc.arg(error_code),
    job_id=sqlc.arg(job_id),completed_at=sqlc.arg(now),updated_at=sqlc.arg(now),version=version+1
WHERE id=sqlc.arg(id)
  AND status IN ('uploaded','processing')
  AND (job_id IS NULL OR job_id=sqlc.arg(job_id))
RETURNING id;
