-- +goose Up
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE SCHEMA content;
CREATE SCHEMA platform;

-- +goose Down
DROP SCHEMA platform;
DROP SCHEMA content;
