-- name: LockCity :one
SELECT id, status, (deleted_at IS NOT NULL)::boolean AS deleted
FROM content.cities
WHERE id = sqlc.arg(id)
FOR SHARE;

-- name: LockPOIType :one
SELECT item.id, item.poi_category, item.status,
       ((SELECT count(*) FROM content.dictionary_translations dt WHERE dt.dictionary_kind='type' AND dt.dictionary_item_id=item.id) = 13)::boolean AS publication_ready
FROM content.poi_types item
WHERE item.id = sqlc.arg(id)
FOR SHARE;

-- name: LockCuisine :one
SELECT item.id, item.status,
       ((SELECT count(*) FROM content.dictionary_translations dt WHERE dt.dictionary_kind='cuisine' AND dt.dictionary_item_id=item.id) = 13)::boolean AS publication_ready
FROM content.poi_cuisines item
WHERE item.id = sqlc.arg(id)
FOR SHARE;

-- name: LockShoppingType :one
SELECT item.id, item.status,
       ((SELECT count(*) FROM content.dictionary_translations dt WHERE dt.dictionary_kind='shopping_type' AND dt.dictionary_item_id=item.id) = 13)::boolean AS publication_ready
FROM content.poi_shopping_types item
WHERE item.id = sqlc.arg(id)
FOR SHARE;

-- name: LockExperienceCategory :one
SELECT item.id, item.status,
       ((SELECT count(*) FROM content.dictionary_translations dt WHERE dt.dictionary_kind='experience_category' AND dt.dictionary_item_id=item.id) = 13)::boolean AS publication_ready
FROM content.poi_experience_categories item
WHERE item.id = sqlc.arg(id)
FOR SHARE;

-- name: LockFacility :one
SELECT item.id, item.status,
       ((SELECT count(*) FROM content.dictionary_translations dt WHERE dt.dictionary_kind='facility' AND dt.dictionary_item_id=item.id) = 13)::boolean AS publication_ready
FROM content.poi_facilities item
WHERE item.id = sqlc.arg(id)
FOR SHARE;

-- name: LockMedia :one
SELECT id, rights_status, publication_status, processing_status,
       (deleted_at IS NOT NULL)::boolean AS deleted
FROM platform.media_assets
WHERE id = sqlc.arg(id)
FOR SHARE;

-- name: FindDictionaryKind :one
SELECT CASE
    WHEN EXISTS (SELECT 1 FROM content.poi_types WHERE poi_types.id = sqlc.arg(dictionary_id)) THEN 'type'
    WHEN EXISTS (SELECT 1 FROM content.poi_cuisines WHERE poi_cuisines.id = sqlc.arg(dictionary_id)) THEN 'cuisine'
    WHEN EXISTS (SELECT 1 FROM content.poi_shopping_types WHERE poi_shopping_types.id = sqlc.arg(dictionary_id)) THEN 'shopping_type'
    WHEN EXISTS (SELECT 1 FROM content.poi_experience_categories WHERE poi_experience_categories.id = sqlc.arg(dictionary_id)) THEN 'experience_category'
    WHEN EXISTS (SELECT 1 FROM content.poi_facilities WHERE poi_facilities.id = sqlc.arg(dictionary_id)) THEN 'facility'
END::text AS dictionary_kind
WHERE EXISTS (SELECT 1 FROM content.poi_types WHERE poi_types.id = sqlc.arg(dictionary_id))
   OR EXISTS (SELECT 1 FROM content.poi_cuisines WHERE poi_cuisines.id = sqlc.arg(dictionary_id))
   OR EXISTS (SELECT 1 FROM content.poi_shopping_types WHERE poi_shopping_types.id = sqlc.arg(dictionary_id))
   OR EXISTS (SELECT 1 FROM content.poi_experience_categories WHERE poi_experience_categories.id = sqlc.arg(dictionary_id))
   OR EXISTS (SELECT 1 FROM content.poi_facilities WHERE poi_facilities.id = sqlc.arg(dictionary_id));

-- name: ListPOIDictionaries :many
SELECT id, kind, code, name, active, applicable_categories
FROM (
    SELECT t.id, 'type'::text AS kind, t.code, COALESCE(dt.name, t.code)::text AS name, (t.status = 'active') AS active, ARRAY[t.poi_category]::text[] AS applicable_categories
    FROM content.poi_types t LEFT JOIN content.dictionary_translations dt ON dt.dictionary_item_id=t.id AND dt.dictionary_kind='type' AND dt.locale=sqlc.arg(locale)
    UNION ALL
    SELECT c.id, 'cuisine', c.code, COALESCE(dt.name, c.code)::text, (c.status = 'active'), ARRAY['restaurant']::text[] FROM content.poi_cuisines c LEFT JOIN content.dictionary_translations dt ON dt.dictionary_item_id=c.id AND dt.dictionary_kind='cuisine' AND dt.locale=sqlc.arg(locale)
    UNION ALL
    SELECT s.id, 'shopping_type', s.code, COALESCE(dt.name, s.code)::text, (s.status = 'active'), ARRAY['shopping']::text[] FROM content.poi_shopping_types s LEFT JOIN content.dictionary_translations dt ON dt.dictionary_item_id=s.id AND dt.dictionary_kind='shopping_type' AND dt.locale=sqlc.arg(locale)
    UNION ALL
    SELECT e.id, 'experience_category', e.code, COALESCE(dt.name, e.code)::text, (e.status = 'active'), ARRAY['experience']::text[] FROM content.poi_experience_categories e LEFT JOIN content.dictionary_translations dt ON dt.dictionary_item_id=e.id AND dt.dictionary_kind='experience_category' AND dt.locale=sqlc.arg(locale)
    UNION ALL
    SELECT f.id, 'facility', f.code, COALESCE(dt.name, f.code)::text, (f.status = 'active'), ARRAY['attraction','restaurant','museum','shopping','experience','embassy']::text[] FROM content.poi_facilities f LEFT JOIN content.dictionary_translations dt ON dt.dictionary_item_id=f.id AND dt.dictionary_kind='facility' AND dt.locale=sqlc.arg(locale)
) dictionary
WHERE (sqlc.narg(after_kind)::text IS NULL
       OR (kind, id) > (sqlc.narg(after_kind)::text, sqlc.narg(after_id)::uuid))
ORDER BY kind, id
LIMIT sqlc.arg(row_limit);

-- name: ListPOIEditorReferences :many
SELECT id, kind, name
FROM (
    SELECT c.id, 'city'::text AS kind, COALESCE(dt.name, c.code)::text AS name
    FROM content.cities c
    LEFT JOIN content.city_translations dt ON dt.city_id=c.id AND dt.locale=sqlc.arg(locale) AND dt.publication_status='published'
    WHERE c.status='online' AND c.deleted_at IS NULL
    UNION ALL
    SELECT m.id, 'media_asset'::text, m.storage_key
    FROM platform.media_assets m
    WHERE m.deleted_at IS NULL AND m.rights_status='cleared' AND m.publication_status='public' AND m.processing_status='ready'
) reference
WHERE (sqlc.narg(after_kind)::text IS NULL
       OR (kind, id) > (sqlc.narg(after_kind)::text, sqlc.narg(after_id)::uuid))
ORDER BY kind, id
LIMIT sqlc.arg(row_limit);

-- name: LockCityForDelete :one
SELECT id
FROM content.cities
WHERE id = sqlc.arg(id)
FOR UPDATE;

-- name: LockPOITypeForDelete :one
SELECT id
FROM content.poi_types
WHERE id = sqlc.arg(id)
FOR UPDATE;

-- name: LockCuisineForDelete :one
SELECT id
FROM content.poi_cuisines
WHERE id = sqlc.arg(id)
FOR UPDATE;

-- name: LockShoppingTypeForDelete :one
SELECT id
FROM content.poi_shopping_types
WHERE id = sqlc.arg(id)
FOR UPDATE;

-- name: LockExperienceCategoryForDelete :one
SELECT id
FROM content.poi_experience_categories
WHERE id = sqlc.arg(id)
FOR UPDATE;

-- name: LockFacilityForDelete :one
SELECT id
FROM content.poi_facilities
WHERE id = sqlc.arg(id)
FOR UPDATE;

-- name: LockMediaForDelete :one
SELECT id
FROM platform.media_assets
WHERE id = sqlc.arg(id)
FOR UPDATE;

-- name: CountCityPOIReferences :one
SELECT count(*)::bigint
FROM content.pois
WHERE city_id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: CountPOITypeReferences :one
SELECT count(*)::bigint
FROM content.pois
WHERE sub_type_id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: CountCuisineReferences :one
SELECT count(*)::bigint
FROM content.pois
WHERE cuisine_id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: CountShoppingTypeReferences :one
SELECT count(*)::bigint
FROM content.pois
WHERE shopping_type_id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: CountExperienceCategoryReferences :one
SELECT count(*)::bigint
FROM content.pois
WHERE experience_category_id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: CountFacilityReferences :one
SELECT count(*)::bigint
FROM content.poi_facility_links l
JOIN content.pois p ON p.id = l.poi_id
WHERE l.facility_id = sqlc.arg(id) AND p.deleted_at IS NULL;

-- name: CountMediaReferences :one
SELECT count(*)::bigint
FROM content.poi_media m
JOIN content.pois p ON p.id = m.poi_id
WHERE m.media_asset_id = sqlc.arg(id) AND p.deleted_at IS NULL;
