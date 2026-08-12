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
    pv.snapshot,
    city_names.names AS city_names,
    COALESCE(category_reference.reference, 'null'::jsonb) AS category_reference,
    facilities.references AS facilities,
    media_assets.assets AS media_assets
FROM content.pois AS p
JOIN content.poi_publication_versions AS pv
  ON pv.id = p.current_publication_id
 AND pv.poi_id = p.id
JOIN content.cities AS c
  ON c.id = pv.city_id
 AND c.status = 'online'
 AND c.deleted_at IS NULL
JOIN LATERAL (
    SELECT jsonb_object_agg(ct.locale, ct.name) AS names
    FROM content.city_translations AS ct
    WHERE ct.city_id = c.id
      AND ct.publication_status = 'published'
    HAVING count(*) FILTER (WHERE ct.locale = 'en') > 0
) AS city_names ON true
LEFT JOIN LATERAL (
    SELECT jsonb_build_object('id', reference.id, 'code', reference.code, 'names', reference_names.names) AS reference
    FROM (
        SELECT pt.id, pt.code, 'type'::text AS kind
        FROM content.poi_types AS pt
        WHERE pt.id = CASE
            WHEN pv.poi_category = 'attraction'
                THEN NULLIF(pv.snapshot #>> '{attraction,typeId}', '')::uuid
            WHEN pv.poi_category = 'museum'
                THEN NULLIF(pv.snapshot #>> '{museum,typeId}', '')::uuid
            ELSE NULL
        END
        UNION ALL
        SELECT pc.id, pc.code, 'cuisine'::text AS kind
        FROM content.poi_cuisines AS pc
        WHERE pc.id = CASE
            WHEN pv.poi_category = 'restaurant'
                THEN NULLIF(pv.snapshot #>> '{restaurant,cuisineId}', '')::uuid
            ELSE NULL
        END
        UNION ALL
        SELECT ps.id, ps.code, 'shopping_type'::text AS kind
        FROM content.poi_shopping_types AS ps
        WHERE ps.id = CASE
            WHEN pv.poi_category = 'shopping'
                THEN NULLIF(pv.snapshot #>> '{shopping,shoppingTypeId}', '')::uuid
            ELSE NULL
        END
        UNION ALL
        SELECT pe.id, pe.code, 'experience_category'::text AS kind
        FROM content.poi_experience_categories AS pe
        WHERE pe.id = CASE
            WHEN pv.poi_category = 'experience'
                THEN NULLIF(pv.snapshot #>> '{experience,categoryId}', '')::uuid
            ELSE NULL
        END
    ) AS reference
    CROSS JOIN LATERAL (
        SELECT COALESCE(jsonb_object_agg(dt.locale, dt.name), '{}'::jsonb) AS names
        FROM content.dictionary_translations AS dt
        WHERE dt.dictionary_kind = reference.kind
          AND dt.dictionary_item_id = reference.id
    ) AS reference_names
) AS category_reference ON true
JOIN LATERAL (
    SELECT COALESCE(jsonb_agg(jsonb_build_object('id', f.id, 'code', f.code, 'names', f.names) ORDER BY f.ordinality), '[]'::jsonb) AS references
    FROM (
        SELECT facility.id, facility.code, facility_names.names, ids.ordinality
        FROM jsonb_array_elements_text(
            CASE WHEN jsonb_typeof(pv.snapshot->'facilityIds') = 'array'
                THEN pv.snapshot->'facilityIds'
                ELSE '[]'::jsonb
            END
        ) WITH ORDINALITY AS ids(id, ordinality)
        JOIN content.poi_facilities AS facility ON facility.id = ids.id::uuid
        CROSS JOIN LATERAL (
            SELECT COALESCE(jsonb_object_agg(dt.locale, dt.name), '{}'::jsonb) AS names
            FROM content.dictionary_translations AS dt
            WHERE dt.dictionary_kind = 'facility'
              AND dt.dictionary_item_id = facility.id
        ) AS facility_names
    ) AS f
) AS facilities ON true
JOIN LATERAL (
    SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'id', asset.id,
        'storageKey', asset.storage_key,
        'mimeType', asset.mime_type,
        'width', asset.width,
        'height', asset.height
    )), '[]'::jsonb) AS assets
    FROM jsonb_array_elements(
        CASE WHEN jsonb_typeof(pv.snapshot->'media') = 'array'
            THEN pv.snapshot->'media'
            ELSE '[]'::jsonb
        END
    ) AS snapshot_media(value)
    JOIN platform.media_assets AS asset
      ON asset.id = NULLIF(snapshot_media.value->>'mediaAssetId', '')::uuid
     AND asset.rights_status = 'cleared'
     AND asset.publication_status = 'public'
     AND asset.processing_status = 'ready'
     AND asset.deleted_at IS NULL
) AS media_assets ON true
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
    pv.snapshot,
    city_names.names AS city_names,
    COALESCE(category_reference.reference, 'null'::jsonb) AS category_reference,
    facilities.references AS facilities,
    media_assets.assets AS media_assets
FROM content.pois AS p
JOIN content.poi_publication_versions AS pv
  ON pv.id = p.current_publication_id
 AND pv.poi_id = p.id
JOIN content.cities AS c
  ON c.id = pv.city_id
 AND c.status = 'online'
 AND c.deleted_at IS NULL
JOIN LATERAL (
    SELECT jsonb_object_agg(ct.locale, ct.name) AS names
    FROM content.city_translations AS ct
    WHERE ct.city_id = c.id
      AND ct.publication_status = 'published'
    HAVING count(*) FILTER (WHERE ct.locale = 'en') > 0
) AS city_names ON true
LEFT JOIN LATERAL (
    SELECT jsonb_build_object('id', reference.id, 'code', reference.code, 'names', reference_names.names) AS reference
    FROM (
        SELECT pt.id, pt.code, 'type'::text AS kind
        FROM content.poi_types AS pt
        WHERE pt.id = CASE
            WHEN pv.poi_category = 'attraction' THEN NULLIF(pv.snapshot #>> '{attraction,typeId}', '')::uuid
            WHEN pv.poi_category = 'museum' THEN NULLIF(pv.snapshot #>> '{museum,typeId}', '')::uuid
        END
        UNION ALL
        SELECT pc.id, pc.code, 'cuisine'::text AS kind
        FROM content.poi_cuisines AS pc
        WHERE pc.id = CASE WHEN pv.poi_category = 'restaurant' THEN NULLIF(pv.snapshot #>> '{restaurant,cuisineId}', '')::uuid END
        UNION ALL
        SELECT ps.id, ps.code, 'shopping_type'::text AS kind
        FROM content.poi_shopping_types AS ps
        WHERE ps.id = CASE WHEN pv.poi_category = 'shopping' THEN NULLIF(pv.snapshot #>> '{shopping,shoppingTypeId}', '')::uuid END
        UNION ALL
        SELECT pe.id, pe.code, 'experience_category'::text AS kind
        FROM content.poi_experience_categories AS pe
        WHERE pe.id = CASE WHEN pv.poi_category = 'experience' THEN NULLIF(pv.snapshot #>> '{experience,categoryId}', '')::uuid END
    ) AS reference
    CROSS JOIN LATERAL (
        SELECT COALESCE(jsonb_object_agg(dt.locale, dt.name), '{}'::jsonb) AS names
        FROM content.dictionary_translations AS dt
        WHERE dt.dictionary_kind = reference.kind
          AND dt.dictionary_item_id = reference.id
    ) AS reference_names
) AS category_reference ON true
JOIN LATERAL (
    SELECT COALESCE(jsonb_agg(jsonb_build_object('id', f.id, 'code', f.code, 'names', f.names) ORDER BY f.ordinality), '[]'::jsonb) AS references
    FROM (
        SELECT facility.id, facility.code, facility_names.names, ids.ordinality
        FROM jsonb_array_elements_text(
            CASE WHEN jsonb_typeof(pv.snapshot->'facilityIds') = 'array'
                THEN pv.snapshot->'facilityIds'
                ELSE '[]'::jsonb
            END
        ) WITH ORDINALITY AS ids(id, ordinality)
        JOIN content.poi_facilities AS facility ON facility.id = ids.id::uuid
        CROSS JOIN LATERAL (
            SELECT COALESCE(jsonb_object_agg(dt.locale, dt.name), '{}'::jsonb) AS names
            FROM content.dictionary_translations AS dt
            WHERE dt.dictionary_kind = 'facility'
              AND dt.dictionary_item_id = facility.id
        ) AS facility_names
    ) AS f
) AS facilities ON true
JOIN LATERAL (
    SELECT COALESCE(jsonb_agg(jsonb_build_object('id', asset.id, 'storageKey', asset.storage_key, 'mimeType', asset.mime_type, 'width', asset.width, 'height', asset.height)), '[]'::jsonb) AS assets
    FROM jsonb_array_elements(
        CASE WHEN jsonb_typeof(pv.snapshot->'media') = 'array'
            THEN pv.snapshot->'media'
            ELSE '[]'::jsonb
        END
    ) AS snapshot_media(value)
    JOIN platform.media_assets AS asset
      ON asset.id = NULLIF(snapshot_media.value->>'mediaAssetId', '')::uuid
     AND asset.rights_status = 'cleared'
     AND asset.publication_status = 'public'
     AND asset.processing_status = 'ready'
     AND asset.deleted_at IS NULL
) AS media_assets ON true
WHERE p.status = 'online'
  AND p.deleted_at IS NULL
  AND pv.publication_status = 'online'
  AND (sqlc.narg(city_id)::uuid IS NULL OR pv.city_id = sqlc.narg(city_id)::uuid)
  AND (sqlc.narg(poi_category)::text IS NULL OR pv.poi_category = sqlc.narg(poi_category)::text)
  AND (sqlc.narg(cuisine_id)::uuid IS NULL OR pv.snapshot #>> '{restaurant,cuisineId}' = (sqlc.narg(cuisine_id)::uuid)::text)
  AND (
      sqlc.narg(facility_id)::uuid IS NULL
      OR EXISTS (
          SELECT 1 FROM jsonb_array_elements_text(
              CASE WHEN jsonb_typeof(pv.snapshot->'facilityIds') = 'array'
                  THEN pv.snapshot->'facilityIds'
                  ELSE '[]'::jsonb
              END
          ) AS facility(value)
          WHERE facility.value = (sqlc.narg(facility_id)::uuid)::text
      )
  )
  AND (
      sqlc.narg(latitude)::double precision IS NULL
      OR ST_DWithin(
          pv.location,
          ST_SetSRID(ST_MakePoint(sqlc.narg(longitude)::double precision, sqlc.narg(latitude)::double precision), 4326)::geography,
          sqlc.narg(radius_meters)::double precision
      )
  )
  AND (
      sqlc.narg(after_sort_order)::integer IS NULL
      OR (pv.sort_order, pv.poi_id) > (sqlc.narg(after_sort_order)::integer, sqlc.narg(after_poi_id)::uuid)
  )
ORDER BY pv.sort_order, pv.poi_id
LIMIT sqlc.arg(row_limit)::integer;
