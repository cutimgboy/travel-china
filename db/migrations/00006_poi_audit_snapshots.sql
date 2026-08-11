-- +goose Up
ALTER TABLE content.poi_status_log
    ADD COLUMN before_state jsonb,
    ADD COLUMN after_state jsonb,
    ADD COLUMN client_ip inet,
    ADD CONSTRAINT poi_status_log_state_present_check
        CHECK (before_state IS NOT NULL OR after_state IS NOT NULL);

-- +goose Down
ALTER TABLE content.poi_status_log
    DROP CONSTRAINT poi_status_log_state_present_check,
    DROP COLUMN client_ip,
    DROP COLUMN after_state,
    DROP COLUMN before_state;
