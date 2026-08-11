-- name: LockImportRecordForMatchReplacement :one
SELECT id FROM content.poi_import_records WHERE id = $1 FOR UPDATE;

-- name: FindAcceptedImportMatchForVersion :one
SELECT id
FROM content.poi_import_matches
WHERE record_id = $1 AND matcher_version = $2 AND decision = 'accepted'
LIMIT 1;

-- name: DeleteImportMatchesForVersion :exec
DELETE FROM content.poi_import_matches WHERE record_id = $1 AND matcher_version = $2;

-- name: InsertImportMatch :exec
INSERT INTO content.poi_import_matches (id,record_id,poi_id,matcher_version,score,reason_codes,candidate_rank) VALUES ($1,$2,$3,$4,$5,$6,$7);

-- name: ListImportMatchesByRecord :many
SELECT poi_id, matcher_version, score, reason_codes, candidate_rank
FROM content.poi_import_matches
WHERE record_id = $1
ORDER BY candidate_rank, id;
