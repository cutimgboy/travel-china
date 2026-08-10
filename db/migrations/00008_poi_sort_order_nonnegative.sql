-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM content.pois WHERE sort_order < 0) THEN
        RAISE EXCEPTION
            'cannot add pois_sort_order_nonnegative_check: content.pois contains negative sort_order values; repair them explicitly before retrying migration';
    END IF;
END
$$;
-- +goose StatementEnd

ALTER TABLE content.pois
    ADD CONSTRAINT pois_sort_order_nonnegative_check
        CHECK (sort_order >= 0);

-- +goose Down
ALTER TABLE content.pois
    DROP CONSTRAINT pois_sort_order_nonnegative_check;
