-- name: InsertImportFieldChange :exec
INSERT INTO content.poi_import_field_changes (id,record_id,poi_id,field_code,current_value,suggested_value,suggestion_version,source_poi_version) VALUES ($1,$2,$3,$4,$5,$6,$7,$8);

-- name: ClaimImportRecordCAS :one
UPDATE content.poi_import_records
SET final_decision=$2,linked_poi_id=$3,decided_by_id=$4,decided_at=$5,version=version+1,updated_at=$5
WHERE id=$1 AND version=$6 AND final_decision IS NULL
RETURNING *;

-- name: FinalizeImportRecordClaim :one
UPDATE content.poi_import_records
SET status=$2,linked_poi_id=$3,updated_at=$4
WHERE id=$1 AND version=$5 AND final_decision=$6 AND decided_by_id=$7 AND decided_at=$8
RETURNING *;
