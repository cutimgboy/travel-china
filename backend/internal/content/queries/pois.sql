-- name: CreatePOI :exec
INSERT INTO content.pois (
    id, city_id, poi_category, status, version, location, phone, phone_normalized, price_cny,
    price_range, rating, review_count, sort_order, sub_type_id, cuisine_id,
    shopping_type_id, experience_category_id, is_halal, is_vegetarian,
    recommended_duration_minutes, representative_brands, has_dining_area,
    has_parking, duration_minutes, current_publication_id,
    created_by_id, updated_by_id, deleted_by_id, created_at, updated_at, deleted_at
) VALUES (
    sqlc.arg(id), sqlc.arg(city_id), sqlc.arg(poi_category), sqlc.arg(status), sqlc.arg(version),
    CASE
        WHEN sqlc.narg(longitude)::double precision IS NULL OR sqlc.narg(latitude)::double precision IS NULL THEN NULL
        ELSE ST_SetSRID(ST_MakePoint(sqlc.narg(longitude)::double precision, sqlc.narg(latitude)::double precision), 4326)::geography
    END,
    sqlc.narg(phone)::text, sqlc.narg(phone_normalized)::text,
    sqlc.narg(price_cny)::numeric(12,2), sqlc.narg(price_range)::smallint,
    sqlc.arg(rating)::numeric(2,1), sqlc.arg(review_count), sqlc.arg(sort_order),
    sqlc.narg(sub_type_id)::uuid, sqlc.narg(cuisine_id)::uuid,
    sqlc.narg(shopping_type_id)::uuid, sqlc.narg(experience_category_id)::uuid,
    sqlc.narg(is_halal)::boolean, sqlc.narg(is_vegetarian)::boolean,
    sqlc.narg(recommended_duration_minutes)::integer,
    sqlc.narg(representative_brands)::text[], sqlc.narg(has_dining_area)::boolean,
    sqlc.narg(has_parking)::boolean, sqlc.narg(duration_minutes)::integer,
    sqlc.narg(current_publication_id)::uuid, sqlc.narg(created_by_id)::uuid,
    sqlc.narg(updated_by_id)::uuid, sqlc.narg(deleted_by_id)::uuid,
    sqlc.arg(created_at), sqlc.arg(updated_at), sqlc.narg(deleted_at)::timestamptz
);

-- name: GetPOI :one
SELECT
    id, city_id, poi_category, status, version,
    (location IS NOT NULL)::boolean AS has_location,
    COALESCE(ST_X(location::geometry), 0)::double precision AS longitude,
    COALESCE(ST_Y(location::geometry), 0)::double precision AS latitude,
    phone, phone_normalized,
    price_cny, price_range, rating, review_count, sort_order,
    sub_type_id, cuisine_id, shopping_type_id, experience_category_id,
    is_halal, is_vegetarian, recommended_duration_minutes,
    representative_brands, has_dining_area, has_parking, duration_minutes,
    current_publication_id, created_by_id, updated_by_id, deleted_by_id,
    created_at, updated_at, deleted_at
FROM content.pois
WHERE id = sqlc.arg(id);

-- name: ListAdminPOIIDs :many
SELECT p.id, p.sort_order, p.updated_at
FROM content.pois p
WHERE p.deleted_at IS NULL
  AND (sqlc.narg(city_id)::uuid IS NULL OR p.city_id = sqlc.narg(city_id)::uuid)
  AND (sqlc.narg(poi_category)::text IS NULL OR p.poi_category = sqlc.narg(poi_category)::text)
  AND (sqlc.narg(status)::text IS NULL OR p.status = sqlc.narg(status)::text)
  AND (
    btrim(sqlc.arg(keyword)::text) = ''
    OR strpos(lower(p.id::text), lower(btrim(sqlc.arg(keyword)::text))) > 0
    OR EXISTS (
      SELECT 1
      FROM content.poi_translations translation
      WHERE translation.poi_id = p.id
        AND translation.field_code = 'name'
        AND strpos(lower(translation.content), lower(btrim(sqlc.arg(keyword)::text))) > 0
    )
  )
  AND (
    sqlc.narg(dictionary_id)::uuid IS NULL
    OR (p.poi_category IN ('attraction', 'museum') AND p.sub_type_id = sqlc.narg(dictionary_id)::uuid)
    OR (p.poi_category = 'restaurant' AND p.cuisine_id = sqlc.narg(dictionary_id)::uuid)
    OR (p.poi_category = 'shopping' AND p.shopping_type_id = sqlc.narg(dictionary_id)::uuid)
    OR (p.poi_category = 'experience' AND p.experience_category_id = sqlc.narg(dictionary_id)::uuid)
  )
  AND (
    sqlc.narg(facility_id)::uuid IS NULL
    OR EXISTS (
      SELECT 1
      FROM content.poi_facility_links facility
      WHERE facility.poi_id = p.id
        AND facility.facility_id = sqlc.narg(facility_id)::uuid
    )
  )
  AND (
    sqlc.narg(after_id)::uuid IS NULL
    OR (
      sqlc.arg(list_sort)::text = 'sortOrder'
      AND (p.sort_order, p.id) > (sqlc.narg(after_sort_order)::integer, sqlc.narg(after_id)::uuid)
    )
    OR (
      sqlc.arg(list_sort)::text = 'updatedAt'
      AND (p.updated_at, p.id) < (sqlc.narg(after_updated_at)::timestamptz, sqlc.narg(after_id)::uuid)
    )
  )
ORDER BY
  CASE WHEN sqlc.arg(list_sort)::text = 'sortOrder' THEN p.sort_order END ASC,
  CASE WHEN sqlc.arg(list_sort)::text = 'sortOrder' THEN p.id END ASC,
  CASE WHEN sqlc.arg(list_sort)::text = 'updatedAt' THEN p.updated_at END DESC,
  CASE WHEN sqlc.arg(list_sort)::text = 'updatedAt' THEN p.id END DESC
LIMIT sqlc.arg(row_limit);

-- name: CountAdminPOIs :one
WITH filtered AS (
  SELECT
    p.id,
    p.status,
    NOT EXISTS (
      SELECT 1
      FROM unnest(ARRAY['en', 'zh', 'zh-TW', 'ja', 'ko', 'vi', 'th', 'ms', 'fr', 'it', 'id', 'ru', 'pt']::text[]) required_locale
      CROSS JOIN unnest(ARRAY['name', 'description', 'address', 'seo_title', 'seo_description']::text[]) required_field
      WHERE NOT EXISTS (
        SELECT 1
        FROM content.poi_translations translation
        WHERE translation.poi_id = p.id
          AND translation.locale = required_locale
          AND translation.field_code = required_field
          AND btrim(translation.content) <> ''
      )
    ) AS translations_complete
  FROM content.pois p
  WHERE p.deleted_at IS NULL
    AND (sqlc.narg(city_id)::uuid IS NULL OR p.city_id = sqlc.narg(city_id)::uuid)
    AND (sqlc.narg(poi_category)::text IS NULL OR p.poi_category = sqlc.narg(poi_category)::text)
    AND (
      btrim(sqlc.arg(keyword)::text) = ''
      OR strpos(lower(p.id::text), lower(btrim(sqlc.arg(keyword)::text))) > 0
      OR EXISTS (
        SELECT 1
        FROM content.poi_translations translation
        WHERE translation.poi_id = p.id
          AND translation.field_code = 'name'
          AND strpos(lower(translation.content), lower(btrim(sqlc.arg(keyword)::text))) > 0
      )
    )
    AND (
      sqlc.narg(dictionary_id)::uuid IS NULL
      OR (p.poi_category IN ('attraction', 'museum') AND p.sub_type_id = sqlc.narg(dictionary_id)::uuid)
      OR (p.poi_category = 'restaurant' AND p.cuisine_id = sqlc.narg(dictionary_id)::uuid)
      OR (p.poi_category = 'shopping' AND p.shopping_type_id = sqlc.narg(dictionary_id)::uuid)
      OR (p.poi_category = 'experience' AND p.experience_category_id = sqlc.narg(dictionary_id)::uuid)
    )
    AND (
      sqlc.narg(facility_id)::uuid IS NULL
      OR EXISTS (
        SELECT 1
        FROM content.poi_facility_links facility
        WHERE facility.poi_id = p.id
          AND facility.facility_id = sqlc.narg(facility_id)::uuid
      )
    )
)
SELECT
  count(*) FILTER (WHERE sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)::bigint AS total,
  count(*)::bigint AS all_count,
  count(*) FILTER (WHERE status = 'draft')::bigint AS draft_count,
  count(*) FILTER (WHERE status = 'online')::bigint AS online_count,
  count(*) FILTER (WHERE status = 'offline')::bigint AS offline_count,
  count(*) FILTER (WHERE NOT translations_complete)::bigint AS translation_missing_count
FROM filtered;

-- name: UpdatePOI :execrows
UPDATE content.pois
SET city_id = sqlc.arg(city_id),
    poi_category = sqlc.arg(poi_category),
    status = sqlc.arg(status),
    version = version + 1,
    location = CASE
        WHEN sqlc.narg(longitude)::double precision IS NULL OR sqlc.narg(latitude)::double precision IS NULL THEN NULL
        ELSE ST_SetSRID(ST_MakePoint(sqlc.narg(longitude)::double precision, sqlc.narg(latitude)::double precision), 4326)::geography
    END,
    phone = sqlc.narg(phone)::text,
    phone_normalized = sqlc.narg(phone_normalized)::text,
    price_cny = sqlc.narg(price_cny)::numeric(12,2),
    price_range = sqlc.narg(price_range)::smallint,
    sort_order = sqlc.arg(sort_order),
    sub_type_id = sqlc.narg(sub_type_id)::uuid,
    cuisine_id = sqlc.narg(cuisine_id)::uuid,
    shopping_type_id = sqlc.narg(shopping_type_id)::uuid,
    experience_category_id = sqlc.narg(experience_category_id)::uuid,
    is_halal = sqlc.narg(is_halal)::boolean,
    is_vegetarian = sqlc.narg(is_vegetarian)::boolean,
    recommended_duration_minutes = sqlc.narg(recommended_duration_minutes)::integer,
    representative_brands = sqlc.narg(representative_brands)::text[],
    has_dining_area = sqlc.narg(has_dining_area)::boolean,
    has_parking = sqlc.narg(has_parking)::boolean,
    duration_minutes = sqlc.narg(duration_minutes)::integer,
    current_publication_id = sqlc.narg(current_publication_id)::uuid,
    updated_by_id = sqlc.narg(updated_by_id)::uuid,
    deleted_by_id = sqlc.narg(deleted_by_id)::uuid,
    updated_at = sqlc.arg(updated_at),
    deleted_at = sqlc.narg(deleted_at)::timestamptz
WHERE id = sqlc.arg(id)
  AND version = sqlc.arg(expected_version)
  AND deleted_at IS NULL;

-- name: FindPOICandidates :many
SELECT DISTINCT ON (p.id)
    p.id, p.city_id, p.poi_category, p.version, p.phone,
    name.content AS normalized_name,
    COALESCE(address.content, '')::text AS address,
    (p.location IS NOT NULL)::boolean AS has_location,
    COALESCE(ST_X(p.location::geometry), 0)::double precision AS longitude,
    COALESCE(ST_Y(p.location::geometry), 0)::double precision AS latitude
FROM content.pois p
JOIN content.poi_translations name
  ON name.poi_id = p.id AND name.field_code = 'name'
LEFT JOIN content.poi_translations address
  ON address.poi_id = p.id AND address.field_code = 'address' AND address.locale = name.locale
WHERE p.city_id = sqlc.arg(city_id)
  AND p.deleted_at IS NULL
  AND (
    lower(btrim(name.content)) = lower(btrim(sqlc.arg(normalized_name)))
    OR (
      NULLIF(sqlc.narg(normalized_phone)::text, '') IS NOT NULL
      AND p.phone_normalized = sqlc.narg(normalized_phone)::text
    )
  )
ORDER BY p.id, name.locale
LIMIT sqlc.arg(row_limit);
