-- name: DeletePOITranslations :exec
DELETE FROM content.poi_translations WHERE poi_id = sqlc.arg(poi_id);

-- name: InsertPOITranslation :exec
INSERT INTO content.poi_translations (
    id, poi_id, locale, field_code, content, source_kind, translation_status,
    is_manually_edited, version, created_by_id, updated_by_id, created_at, updated_at
) VALUES (
    sqlc.arg(id), sqlc.arg(poi_id), sqlc.arg(locale), sqlc.arg(field_code),
    sqlc.arg(content), sqlc.arg(source_kind), sqlc.arg(translation_status),
    sqlc.arg(is_manually_edited), sqlc.arg(version),
    sqlc.narg(created_by_id)::uuid, sqlc.narg(updated_by_id)::uuid,
    sqlc.arg(created_at), sqlc.arg(updated_at)
);

-- name: DeletePOIMedia :exec
DELETE FROM content.poi_media WHERE poi_id = sqlc.arg(poi_id);

-- name: DeletePOIMediaTranslations :exec
DELETE FROM content.poi_media_translations
WHERE poi_media_id IN (
    SELECT id FROM content.poi_media WHERE poi_id = sqlc.arg(poi_id)
);

-- name: InsertPOIMedia :exec
INSERT INTO content.poi_media (
    id, poi_id, media_asset_id, purpose, sort_order,
    crop_focus_x, crop_focus_y, created_by_id, created_at
) VALUES (
    sqlc.arg(id), sqlc.arg(poi_id), sqlc.arg(media_asset_id),
    sqlc.arg(purpose), sqlc.arg(sort_order),
    sqlc.narg(crop_focus_x)::numeric(5,4), sqlc.narg(crop_focus_y)::numeric(5,4),
    sqlc.narg(created_by_id)::uuid, sqlc.arg(created_at)
);

-- name: InsertPOIMediaTranslation :exec
INSERT INTO content.poi_media_translations (
    id, poi_media_id, locale, title, alt_text, version,
    created_by_id, updated_by_id, created_at, updated_at
) VALUES (
    sqlc.arg(id), sqlc.arg(poi_media_id), sqlc.arg(locale), sqlc.narg(title)::text,
    sqlc.arg(alt_text), sqlc.arg(version), sqlc.narg(created_by_id)::uuid,
    sqlc.narg(updated_by_id)::uuid, sqlc.arg(created_at), sqlc.arg(updated_at)
);

-- name: DeletePOIOpeningPeriods :exec
DELETE FROM content.poi_opening_periods WHERE poi_id = sqlc.arg(poi_id);

-- name: InsertPOIOpeningPeriod :exec
INSERT INTO content.poi_opening_periods (
    id, poi_id, weekday, period_order, opens_at, closes_at, crosses_midnight,
    valid_from, valid_until, created_by_id, updated_by_id, created_at, updated_at
) VALUES (
    sqlc.arg(id), sqlc.arg(poi_id), sqlc.arg(weekday), sqlc.arg(period_order),
    sqlc.arg(opens_at), sqlc.arg(closes_at), sqlc.arg(crosses_midnight),
    sqlc.narg(valid_from)::date, sqlc.narg(valid_until)::date,
    sqlc.narg(created_by_id)::uuid, sqlc.narg(updated_by_id)::uuid,
    sqlc.arg(created_at), sqlc.arg(updated_at)
);

-- name: DeletePOIFacilities :exec
DELETE FROM content.poi_facility_links WHERE poi_id = sqlc.arg(poi_id);

-- name: InsertPOIFacility :exec
INSERT INTO content.poi_facility_links (
    id, poi_id, facility_id, sort_order, created_by_id, created_at
) VALUES (
    sqlc.arg(id), sqlc.arg(poi_id), sqlc.arg(facility_id),
    sqlc.arg(sort_order), sqlc.narg(created_by_id)::uuid, sqlc.arg(created_at)
);

-- name: DeletePOIEmbassy :exec
DELETE FROM content.poi_embassies WHERE poi_id = sqlc.arg(poi_id);

-- name: InsertPOIEmbassy :exec
INSERT INTO content.poi_embassies (
    id, poi_id, country_code, mission_type, phone, emergency_phone,
    website, email, consular_hours, visa_service, visa_appointment_url,
    created_by_id, updated_by_id, created_at, updated_at
) VALUES (
    sqlc.arg(id), sqlc.arg(poi_id), sqlc.arg(country_code), sqlc.arg(mission_type),
    sqlc.narg(phone)::text, sqlc.narg(emergency_phone)::text,
    sqlc.narg(website)::text, sqlc.narg(email)::text, sqlc.narg(consular_hours)::text,
    sqlc.arg(visa_service), sqlc.narg(visa_appointment_url)::text,
    sqlc.narg(created_by_id)::uuid, sqlc.narg(updated_by_id)::uuid,
    sqlc.arg(created_at), sqlc.arg(updated_at)
);

-- name: ListPOITranslations :many
SELECT id, poi_id, locale, field_code, content, source_kind,
       translation_status, is_manually_edited, version,
       created_by_id, updated_by_id, created_at, updated_at
FROM content.poi_translations
WHERE poi_id = sqlc.arg(poi_id)
ORDER BY locale, field_code, id;

-- name: ListPOIOpeningPeriods :many
SELECT id, poi_id, weekday, period_order, opens_at, closes_at, crosses_midnight,
       valid_from, valid_until, created_by_id, updated_by_id, created_at, updated_at
FROM content.poi_opening_periods
WHERE poi_id = sqlc.arg(poi_id)
ORDER BY weekday, period_order, valid_from, id;

-- name: ListPOIMedia :many
SELECT id, poi_id, media_asset_id, purpose, sort_order,
       crop_focus_x, crop_focus_y, created_by_id, created_at
FROM content.poi_media
WHERE poi_id = sqlc.arg(poi_id)
ORDER BY purpose, sort_order, id;

-- name: ListPOIMediaTranslations :many
SELECT t.id, t.poi_media_id, t.locale, t.title, t.alt_text, t.version,
       t.created_by_id, t.updated_by_id, t.created_at, t.updated_at
FROM content.poi_media_translations AS t
JOIN content.poi_media AS m ON m.id = t.poi_media_id
WHERE m.poi_id = sqlc.arg(poi_id)
ORDER BY t.poi_media_id, t.locale, t.id;

-- name: ListPOIFacilities :many
SELECT id, poi_id, facility_id, sort_order, created_by_id, created_at
FROM content.poi_facility_links
WHERE poi_id = sqlc.arg(poi_id)
ORDER BY sort_order, id;

-- name: GetPOIEmbassy :one
SELECT id, poi_id, country_code, mission_type, phone, emergency_phone,
       website, email, consular_hours, visa_service, visa_appointment_url,
       created_by_id, updated_by_id, created_at, updated_at
FROM content.poi_embassies
WHERE poi_id = sqlc.arg(poi_id);
