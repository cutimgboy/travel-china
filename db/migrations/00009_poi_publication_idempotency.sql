-- +goose Up
ALTER TABLE content.poi_publication_versions
    ADD COLUMN idempotency_key text,
    ADD CONSTRAINT poi_publication_versions_idempotency_key_check
        CHECK (idempotency_key IS NULL OR char_length(idempotency_key) BETWEEN 1 AND 200);

CREATE UNIQUE INDEX poi_publication_versions_idempotency_key_uidx
    ON content.poi_publication_versions (idempotency_key)
    WHERE idempotency_key IS NOT NULL;

DROP INDEX content.poi_publication_versions_public_listing_idx;
CREATE INDEX poi_publication_versions_public_listing_idx
    ON content.poi_publication_versions (
        publication_status, city_id, poi_category, sort_order, poi_id
    );

-- +goose Down
DROP INDEX content.poi_publication_versions_public_listing_idx;
CREATE INDEX poi_publication_versions_public_listing_idx
    ON content.poi_publication_versions (
        publication_status, city_id, poi_category, sort_order, id
    );

DROP INDEX content.poi_publication_versions_idempotency_key_uidx;
ALTER TABLE content.poi_publication_versions
    DROP CONSTRAINT poi_publication_versions_idempotency_key_check,
    DROP COLUMN idempotency_key;
