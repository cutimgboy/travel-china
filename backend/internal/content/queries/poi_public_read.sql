-- name: GetPublicPOI :one
SELECT
    pv.id AS publication_id,
    pv.poi_id,
    pv.publication_number,
    pv.schema_version,
    pv.source_poi_version,
    pv.city_id,
    pv.poi_category,
    (pv.location IS NOT NULL)::boolean AS has_location,
    COALESCE(ST_X(pv.location::geometry), 0)::double precision AS longitude,
    COALESCE(ST_Y(pv.location::geometry), 0)::double precision AS latitude,
    pv.sort_order,
    pv.snapshot
FROM content.pois AS p
JOIN content.poi_publication_versions AS pv
  ON pv.id = p.current_publication_id
 AND pv.poi_id = p.id
WHERE p.id = sqlc.arg(poi_id)::uuid
  AND p.status = 'online'
  AND p.deleted_at IS NULL
  AND pv.publication_status = 'online';

-- name: ListPublicPOIs :many
SELECT
    pv.id AS publication_id,
    pv.poi_id,
    pv.publication_number,
    pv.schema_version,
    pv.source_poi_version,
    pv.city_id,
    pv.poi_category,
    (pv.location IS NOT NULL)::boolean AS has_location,
    COALESCE(ST_X(pv.location::geometry), 0)::double precision AS longitude,
    COALESCE(ST_Y(pv.location::geometry), 0)::double precision AS latitude,
    pv.sort_order,
    pv.snapshot
FROM content.pois AS p
JOIN content.poi_publication_versions AS pv
  ON pv.id = p.current_publication_id
 AND pv.poi_id = p.id
WHERE p.status = 'online'
  AND p.deleted_at IS NULL
  AND pv.publication_status = 'online'
  AND (sqlc.narg(city_id)::uuid IS NULL OR pv.city_id = sqlc.narg(city_id)::uuid)
  AND (sqlc.narg(poi_category)::text IS NULL OR pv.poi_category = sqlc.narg(poi_category)::text)
  AND (
      sqlc.narg(cuisine_id)::uuid IS NULL
      OR pv.snapshot #>> '{restaurant,cuisineId}' = (sqlc.narg(cuisine_id)::uuid)::text
  )
  AND (
      sqlc.narg(facility_id)::uuid IS NULL
      OR EXISTS (
          SELECT 1
          FROM jsonb_array_elements_text(pv.snapshot->'facilityIds') AS facility(value)
          WHERE facility.value = (sqlc.narg(facility_id)::uuid)::text
      )
  )
  AND (
      sqlc.narg(latitude)::double precision IS NULL
      OR ST_DWithin(
          pv.location,
          ST_SetSRID(
              ST_MakePoint(
                  sqlc.narg(longitude)::double precision,
                  sqlc.narg(latitude)::double precision
              ),
              4326
          )::geography,
          sqlc.narg(radius_meters)::double precision
      )
  )
  AND (
      sqlc.narg(after_sort_order)::integer IS NULL
      OR (pv.sort_order, pv.poi_id) > (
          sqlc.narg(after_sort_order)::integer,
          sqlc.narg(after_poi_id)::uuid
      )
  )
ORDER BY pv.sort_order, pv.poi_id
LIMIT sqlc.arg(row_limit)::integer;
