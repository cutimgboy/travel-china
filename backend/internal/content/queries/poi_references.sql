-- name: LockCity :one
SELECT id, (deleted_at IS NOT NULL)::boolean AS deleted
FROM content.cities
WHERE id = sqlc.arg(id)
FOR SHARE;

-- name: LockPOIType :one
SELECT id, poi_category, status
FROM content.poi_types
WHERE id = sqlc.arg(id)
FOR SHARE;

-- name: LockCuisine :one
SELECT id, status
FROM content.poi_cuisines
WHERE id = sqlc.arg(id)
FOR SHARE;

-- name: LockShoppingType :one
SELECT id, status
FROM content.poi_shopping_types
WHERE id = sqlc.arg(id)
FOR SHARE;

-- name: LockExperienceCategory :one
SELECT id, status
FROM content.poi_experience_categories
WHERE id = sqlc.arg(id)
FOR SHARE;

-- name: LockFacility :one
SELECT id, status
FROM content.poi_facilities
WHERE id = sqlc.arg(id)
FOR SHARE;

-- name: LockMedia :one
SELECT id, (deleted_at IS NOT NULL)::boolean AS deleted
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
