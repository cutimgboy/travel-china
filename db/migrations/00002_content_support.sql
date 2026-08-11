-- +goose Up
CREATE TABLE content.cities (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9][a-z0-9_-]*$'),
    country_code text NOT NULL CHECK (country_code ~ '^[A-Z]{2}$'),
    timezone text NOT NULL CHECK (length(timezone) BETWEEN 1 AND 100),
    status text NOT NULL CHECK (status IN ('draft', 'online', 'offline')),
    version bigint NOT NULL CHECK (version > 0),
    location geography(Point, 4326),
    sort_order integer NOT NULL DEFAULT 0,
    created_by_id uuid,
    updated_by_id uuid,
    deleted_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CHECK (updated_at >= created_at),
    CHECK ((deleted_at IS NULL AND deleted_by_id IS NULL) OR (deleted_at IS NOT NULL AND deleted_by_id IS NOT NULL)),
    CHECK (deleted_at IS NULL OR status = 'offline')
);

CREATE INDEX cities_status_sort_order_idx ON content.cities (status, sort_order, id) WHERE deleted_at IS NULL;
CREATE INDEX cities_location_gist_idx ON content.cities USING gist (location);
CREATE INDEX cities_created_by_id_idx ON content.cities (created_by_id);
CREATE INDEX cities_updated_by_id_idx ON content.cities (updated_by_id);
CREATE INDEX cities_deleted_by_id_idx ON content.cities (deleted_by_id);

CREATE TABLE platform.media_assets (
    id uuid PRIMARY KEY,
    storage_key text NOT NULL UNIQUE CHECK (length(storage_key) BETWEEN 1 AND 1000),
    mime_type text NOT NULL CHECK (mime_type ~ '^[-a-z0-9.+]+/[-a-z0-9.+]+$'),
    byte_size bigint NOT NULL CHECK (byte_size >= 0),
    sha256 text NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    width integer CHECK (width IS NULL OR width > 0),
    height integer CHECK (height IS NULL OR height > 0),
    rights_status text NOT NULL CHECK (rights_status IN ('pending', 'cleared', 'restricted')),
    rights_source text,
    rights_confirmed_at timestamptz,
    publication_status text NOT NULL CHECK (publication_status IN ('private', 'public', 'blocked')),
    processing_status text NOT NULL CHECK (processing_status IN ('pending', 'ready', 'failed')),
    version bigint NOT NULL CHECK (version > 0),
    created_by_id uuid,
    updated_by_id uuid,
    deleted_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CHECK (updated_at >= created_at),
    CHECK ((deleted_at IS NULL AND deleted_by_id IS NULL) OR (deleted_at IS NOT NULL AND deleted_by_id IS NOT NULL)),
    CHECK (rights_status <> 'cleared' OR rights_confirmed_at IS NOT NULL),
    CHECK (publication_status <> 'public' OR (rights_status = 'cleared' AND processing_status = 'ready' AND deleted_at IS NULL))
);

CREATE INDEX media_assets_sha256_idx ON platform.media_assets (sha256);
CREATE INDEX media_assets_publication_status_idx ON platform.media_assets (publication_status, processing_status) WHERE deleted_at IS NULL;
CREATE INDEX media_assets_created_by_id_idx ON platform.media_assets (created_by_id);
CREATE INDEX media_assets_updated_by_id_idx ON platform.media_assets (updated_by_id);
CREATE INDEX media_assets_deleted_by_id_idx ON platform.media_assets (deleted_by_id);

-- +goose Down
DROP TABLE platform.media_assets;
DROP TABLE content.cities;
