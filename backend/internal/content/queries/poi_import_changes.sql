-- name: InsertImportFieldChange :exec
INSERT INTO content.poi_import_field_changes (id,record_id,poi_id,field_code,current_value,suggested_value,suggestion_version,source_poi_version) VALUES ($1,$2,$3,$4,$5,$6,$7,$8);

-- name: ResolveImportRecordCAS :one
UPDATE content.poi_import_records SET status=$2,final_decision=$3,linked_poi_id=$4,decided_by_id=$5,decided_at=$6,version=version+1,updated_at=$6 WHERE id=$1 AND version=$7 AND final_decision IS NULL RETURNING *;
