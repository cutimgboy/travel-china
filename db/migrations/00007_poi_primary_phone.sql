-- +goose Up
ALTER TABLE content.pois
    ADD COLUMN phone text,
    ADD COLUMN phone_normalized text,
    ADD CONSTRAINT pois_phone_pair_check
        CHECK ((phone IS NULL) = (phone_normalized IS NULL)),
    ADD CONSTRAINT pois_phone_display_check
        CHECK (phone IS NULL OR (phone = btrim(phone) AND length(phone) BETWEEN 8 AND 50)),
    ADD CONSTRAINT pois_phone_normalized_check
        CHECK (phone_normalized IS NULL OR phone_normalized ~ '^\+[1-9][0-9]{7,14}$');

CREATE INDEX pois_phone_normalized_idx
    ON content.pois (phone_normalized)
    WHERE phone_normalized IS NOT NULL;

-- +goose Down
DROP INDEX content.pois_phone_normalized_idx;

ALTER TABLE content.pois
    DROP CONSTRAINT pois_phone_normalized_check,
    DROP CONSTRAINT pois_phone_display_check,
    DROP CONSTRAINT pois_phone_pair_check,
    DROP COLUMN phone_normalized,
    DROP COLUMN phone;
