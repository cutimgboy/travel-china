-- name: LockPOIRootForPublication :one
SELECT id
FROM content.pois
WHERE id = sqlc.arg(id)
FOR UPDATE;

-- name: FindPOIPublicationByID :one
SELECT
    id, poi_id, publication_number, source_poi_version, schema_version,
    publication_status, city_id, poi_category,
    (location IS NOT NULL)::boolean AS has_location,
    COALESCE(ST_X(location::geometry), 0)::double precision AS longitude,
    COALESCE(ST_Y(location::geometry), 0)::double precision AS latitude,
    sort_order, snapshot, published_by_id, request_id,
    COALESCE(idempotency_key, '')::text AS idempotency_key, published_at
FROM content.poi_publication_versions
WHERE id = sqlc.arg(id);

-- name: FindPOIPublicationByIdempotencyKey :one
SELECT
    id, poi_id, publication_number, source_poi_version, schema_version,
    publication_status, city_id, poi_category,
    (location IS NOT NULL)::boolean AS has_location,
    COALESCE(ST_X(location::geometry), 0)::double precision AS longitude,
    COALESCE(ST_Y(location::geometry), 0)::double precision AS latitude,
    sort_order, snapshot, published_by_id, request_id,
    idempotency_key, published_at
FROM content.poi_publication_versions
WHERE idempotency_key = sqlc.arg(idempotency_key);

-- name: NextPOIPublicationNumber :one
SELECT (COALESCE(MAX(publication_number), 0) + 1)::bigint
FROM content.poi_publication_versions
WHERE poi_id = sqlc.arg(poi_id);

-- name: InsertPOIPublication :exec
INSERT INTO content.poi_publication_versions (
    id, poi_id, publication_number, source_poi_version, schema_version,
    publication_status, city_id, poi_category, location, sort_order,
    snapshot, published_by_id, request_id, idempotency_key, published_at
) VALUES (
    sqlc.arg(id), sqlc.arg(poi_id), sqlc.arg(publication_number),
    sqlc.arg(source_poi_version), sqlc.arg(schema_version),
    sqlc.arg(publication_status), sqlc.arg(city_id), sqlc.arg(poi_category),
    CASE
        WHEN sqlc.narg(longitude)::double precision IS NULL OR sqlc.narg(latitude)::double precision IS NULL THEN NULL
        ELSE ST_SetSRID(ST_MakePoint(sqlc.narg(longitude)::double precision, sqlc.narg(latitude)::double precision), 4326)::geography
    END,
    sqlc.arg(sort_order), sqlc.arg(snapshot)::jsonb,
    sqlc.narg(published_by_id)::uuid, sqlc.arg(request_id),
    sqlc.arg(idempotency_key), sqlc.arg(published_at)
);
