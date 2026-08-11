-- +goose Up
CREATE TABLE content.poi_types (
    id uuid PRIMARY KEY,
    poi_category text NOT NULL CHECK (poi_category IN ('attraction', 'restaurant', 'museum', 'shopping', 'experience', 'embassy')),
    code text NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9][a-z0-9_]*$'),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    sort_order integer NOT NULL DEFAULT 0,
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (updated_at >= created_at)
);

CREATE INDEX poi_types_category_status_idx ON content.poi_types (poi_category, status, sort_order, id);
CREATE INDEX poi_types_created_by_id_idx ON content.poi_types (created_by_id);
CREATE INDEX poi_types_updated_by_id_idx ON content.poi_types (updated_by_id);

CREATE TABLE content.poi_cuisines (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9][a-z0-9_]*$'),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    sort_order integer NOT NULL DEFAULT 0,
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (updated_at >= created_at)
);

CREATE INDEX poi_cuisines_status_idx ON content.poi_cuisines (status, sort_order, id);
CREATE INDEX poi_cuisines_created_by_id_idx ON content.poi_cuisines (created_by_id);
CREATE INDEX poi_cuisines_updated_by_id_idx ON content.poi_cuisines (updated_by_id);

CREATE TABLE content.poi_shopping_types (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9][a-z0-9_]*$'),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    sort_order integer NOT NULL DEFAULT 0,
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (updated_at >= created_at)
);

CREATE INDEX poi_shopping_types_status_idx ON content.poi_shopping_types (status, sort_order, id);
CREATE INDEX poi_shopping_types_created_by_id_idx ON content.poi_shopping_types (created_by_id);
CREATE INDEX poi_shopping_types_updated_by_id_idx ON content.poi_shopping_types (updated_by_id);

CREATE TABLE content.poi_experience_categories (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9][a-z0-9_]*$'),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    sort_order integer NOT NULL DEFAULT 0,
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (updated_at >= created_at)
);

CREATE INDEX poi_experience_categories_status_idx ON content.poi_experience_categories (status, sort_order, id);
CREATE INDEX poi_experience_categories_created_by_id_idx ON content.poi_experience_categories (created_by_id);
CREATE INDEX poi_experience_categories_updated_by_id_idx ON content.poi_experience_categories (updated_by_id);

CREATE TABLE content.poi_facilities (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9][a-z0-9_]*$'),
    icon text,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    sort_order integer NOT NULL DEFAULT 0,
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (updated_at >= created_at)
);

CREATE INDEX poi_facilities_status_idx ON content.poi_facilities (status, sort_order, id);
CREATE INDEX poi_facilities_created_by_id_idx ON content.poi_facilities (created_by_id);
CREATE INDEX poi_facilities_updated_by_id_idx ON content.poi_facilities (updated_by_id);

CREATE TABLE content.dictionary_translations (
    id uuid PRIMARY KEY,
    dictionary_kind text NOT NULL CHECK (dictionary_kind IN ('type', 'cuisine', 'shopping_type', 'experience_category', 'facility')),
    dictionary_item_id uuid NOT NULL,
    locale text NOT NULL CHECK (locale IN ('en', 'zh', 'zh-TW', 'ja', 'ko', 'vi', 'th', 'ms', 'fr', 'it', 'id', 'ru', 'pt')),
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 300),
    description text CHECK (description IS NULL OR length(description) <= 2000),
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (dictionary_kind, dictionary_item_id, locale),
    CHECK (updated_at >= created_at)
);

CREATE INDEX dictionary_translations_dictionary_item_id_idx ON content.dictionary_translations (dictionary_item_id);
CREATE INDEX dictionary_translations_locale_idx ON content.dictionary_translations (locale, dictionary_kind);
CREATE INDEX dictionary_translations_created_by_id_idx ON content.dictionary_translations (created_by_id);
CREATE INDEX dictionary_translations_updated_by_id_idx ON content.dictionary_translations (updated_by_id);

CREATE TABLE content.pois (
    id uuid PRIMARY KEY,
    city_id uuid NOT NULL,
    poi_category text NOT NULL CHECK (poi_category IN ('attraction', 'restaurant', 'museum', 'shopping', 'experience', 'embassy')),
    status text NOT NULL CHECK (status IN ('draft', 'online', 'offline')),
    version bigint NOT NULL CHECK (version > 0),
    location geography(Point, 4326),
    price_cny numeric(12,2) CHECK (price_cny IS NULL OR price_cny >= 0),
    price_range smallint CHECK (price_range IS NULL OR price_range BETWEEN 1 AND 5),
    rating numeric(2,1) NOT NULL DEFAULT 0 CHECK (rating BETWEEN 0 AND 5),
    review_count bigint NOT NULL DEFAULT 0 CHECK (review_count >= 0),
    sort_order integer NOT NULL DEFAULT 0,
    sub_type_id uuid,
    cuisine_id uuid,
    shopping_type_id uuid,
    experience_category_id uuid,
    is_halal boolean,
    is_vegetarian boolean,
    recommended_duration_minutes integer CHECK (recommended_duration_minutes IS NULL OR recommended_duration_minutes > 0),
    representative_brands text[] CHECK (
        representative_brands IS NULL
        OR (array_position(representative_brands, NULL) IS NULL AND array_position(representative_brands, '') IS NULL)
    ),
    has_dining_area boolean,
    has_parking boolean,
    duration_minutes integer CHECK (duration_minutes IS NULL OR duration_minutes > 0),
    current_publication_id uuid,
    created_by_id uuid,
    updated_by_id uuid,
    deleted_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CHECK (status <> 'online' OR current_publication_id IS NOT NULL),
    CHECK (sub_type_id IS NULL OR poi_category IN ('attraction', 'museum')),
    CHECK (cuisine_id IS NULL OR poi_category = 'restaurant'),
    CHECK (shopping_type_id IS NULL OR poi_category = 'shopping'),
    CHECK (experience_category_id IS NULL OR poi_category = 'experience'),
    CHECK (poi_category = 'restaurant' OR (price_range IS NULL AND is_halal IS NULL AND is_vegetarian IS NULL)),
    CHECK (recommended_duration_minutes IS NULL OR poi_category = 'attraction'),
    CHECK (poi_category = 'shopping' OR (representative_brands IS NULL AND has_dining_area IS NULL AND has_parking IS NULL)),
    CHECK (duration_minutes IS NULL OR poi_category = 'experience'),
    CHECK (poi_category <> 'embassy' OR (rating = 0 AND review_count = 0)),
    CHECK (updated_at >= created_at),
    CHECK ((deleted_at IS NULL AND deleted_by_id IS NULL) OR (deleted_at IS NOT NULL AND deleted_by_id IS NOT NULL)),
    CHECK (deleted_at IS NULL OR status = 'offline')
);

CREATE INDEX pois_city_id_idx ON content.pois (city_id);
CREATE INDEX pois_sub_type_id_idx ON content.pois (sub_type_id);
CREATE INDEX pois_cuisine_id_idx ON content.pois (cuisine_id);
CREATE INDEX pois_shopping_type_id_idx ON content.pois (shopping_type_id);
CREATE INDEX pois_experience_category_id_idx ON content.pois (experience_category_id);
CREATE INDEX pois_current_publication_id_idx ON content.pois (current_publication_id);
CREATE INDEX pois_created_by_id_idx ON content.pois (created_by_id);
CREATE INDEX pois_updated_by_id_idx ON content.pois (updated_by_id);
CREATE INDEX pois_deleted_by_id_idx ON content.pois (deleted_by_id);
CREATE INDEX pois_active_listing_idx ON content.pois (city_id, poi_category, status, sort_order, id) WHERE deleted_at IS NULL;
CREATE INDEX pois_location_gist_idx ON content.pois USING gist (location);

CREATE TABLE content.poi_translations (
    id uuid PRIMARY KEY,
    poi_id uuid NOT NULL,
    locale text NOT NULL CHECK (locale IN ('en', 'zh', 'zh-TW', 'ja', 'ko', 'vi', 'th', 'ms', 'fr', 'it', 'id', 'ru', 'pt')),
    field_code text NOT NULL CHECK (field_code IN ('name', 'address', 'summary', 'description', 'opening_notes', 'seo_title', 'seo_description', 'best_time_to_visit', 'tips', 'free_policy', 'collection_highlights', 'representative_brand')),
    content text NOT NULL CHECK (length(content) > 0),
    source_kind text NOT NULL DEFAULT 'manual' CHECK (source_kind IN ('manual', 'import', 'machine')),
    translation_status text NOT NULL DEFAULT 'draft' CHECK (translation_status IN ('draft', 'reviewed', 'approved')),
    is_manually_edited boolean NOT NULL DEFAULT false,
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (poi_id, locale, field_code),
    CHECK (updated_at >= created_at)
);

CREATE INDEX poi_translations_locale_field_idx ON content.poi_translations (locale, field_code);
CREATE INDEX poi_translations_created_by_id_idx ON content.poi_translations (created_by_id);
CREATE INDEX poi_translations_updated_by_id_idx ON content.poi_translations (updated_by_id);

CREATE TABLE content.poi_opening_periods (
    id uuid PRIMARY KEY,
    poi_id uuid NOT NULL,
    weekday smallint NOT NULL CHECK (weekday BETWEEN 1 AND 7),
    period_order smallint NOT NULL DEFAULT 0 CHECK (period_order >= 0),
    opens_at time NOT NULL,
    closes_at time NOT NULL,
    crosses_midnight boolean NOT NULL,
    valid_from date,
    valid_until date,
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (poi_id, weekday, period_order, valid_from),
    CHECK (valid_until IS NULL OR valid_from IS NULL OR valid_until >= valid_from),
    CHECK ((crosses_midnight AND closes_at <= opens_at) OR (NOT crosses_midnight AND closes_at > opens_at)),
    CHECK (updated_at >= created_at)
);

CREATE INDEX poi_opening_periods_created_by_id_idx ON content.poi_opening_periods (created_by_id);
CREATE INDEX poi_opening_periods_updated_by_id_idx ON content.poi_opening_periods (updated_by_id);

CREATE TABLE content.poi_media (
    id uuid PRIMARY KEY,
    poi_id uuid NOT NULL,
    media_asset_id uuid NOT NULL,
    purpose text NOT NULL CHECK (purpose IN ('cover', 'gallery')),
    sort_order integer NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    crop_focus_x numeric(5,4) CHECK (crop_focus_x IS NULL OR crop_focus_x BETWEEN 0 AND 1),
    crop_focus_y numeric(5,4) CHECK (crop_focus_y IS NULL OR crop_focus_y BETWEEN 0 AND 1),
    created_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (poi_id, media_asset_id),
    UNIQUE (poi_id, purpose, sort_order)
);

CREATE INDEX poi_media_media_asset_id_idx ON content.poi_media (media_asset_id);
CREATE INDEX poi_media_created_by_id_idx ON content.poi_media (created_by_id);
CREATE UNIQUE INDEX poi_media_one_cover_idx ON content.poi_media (poi_id) WHERE purpose = 'cover';

CREATE TABLE content.poi_media_translations (
    id uuid PRIMARY KEY,
    poi_media_id uuid NOT NULL,
    locale text NOT NULL CHECK (locale IN ('en', 'zh', 'zh-TW', 'ja', 'ko', 'vi', 'th', 'ms', 'fr', 'it', 'id', 'ru', 'pt')),
    title text CHECK (title IS NULL OR length(title) <= 300),
    alt_text text NOT NULL CHECK (length(alt_text) BETWEEN 1 AND 500),
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (poi_media_id, locale),
    CHECK (updated_at >= created_at)
);

CREATE INDEX poi_media_translations_created_by_id_idx ON content.poi_media_translations (created_by_id);
CREATE INDEX poi_media_translations_updated_by_id_idx ON content.poi_media_translations (updated_by_id);

CREATE TABLE content.poi_facility_links (
    id uuid PRIMARY KEY,
    poi_id uuid NOT NULL,
    facility_id uuid NOT NULL,
    sort_order integer NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (poi_id, facility_id)
);

CREATE INDEX poi_facility_links_facility_id_idx ON content.poi_facility_links (facility_id);
CREATE INDEX poi_facility_links_created_by_id_idx ON content.poi_facility_links (created_by_id);

CREATE TABLE content.poi_embassies (
    id uuid PRIMARY KEY,
    poi_id uuid NOT NULL UNIQUE,
    country_code text NOT NULL CHECK (country_code ~ '^[A-Z]{2}$'),
    mission_type text NOT NULL CHECK (mission_type IN ('embassy', 'consulate', 'consulate_general')),
    phone text,
    emergency_phone text,
    website text,
    email text,
    consular_hours text,
    visa_service boolean NOT NULL DEFAULT false,
    visa_appointment_url text,
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (email IS NULL OR position('@' IN email) > 1),
    CHECK (updated_at >= created_at)
);

CREATE INDEX poi_embassies_created_by_id_idx ON content.poi_embassies (created_by_id);
CREATE INDEX poi_embassies_updated_by_id_idx ON content.poi_embassies (updated_by_id);

CREATE TABLE content.poi_status_log (
    id uuid PRIMARY KEY,
    poi_id uuid NOT NULL,
    actor_id uuid,
    actor_name text,
    action text NOT NULL CHECK (action IN ('created', 'updated', 'copied', 'deleted', 'published', 'offlined', 'import_resolved')),
    before_version bigint CHECK (before_version IS NULL OR before_version > 0),
    after_version bigint CHECK (after_version IS NULL OR after_version > 0),
    note text,
    request_id text NOT NULL CHECK (length(request_id) BETWEEN 1 AND 200),
    occurred_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX poi_status_log_poi_id_occurred_at_idx ON content.poi_status_log (poi_id, occurred_at DESC, id);
CREATE INDEX poi_status_log_actor_id_idx ON content.poi_status_log (actor_id);

CREATE TABLE content.poi_publication_versions (
    id uuid PRIMARY KEY,
    poi_id uuid NOT NULL,
    publication_number bigint NOT NULL CHECK (publication_number > 0),
    source_poi_version bigint NOT NULL CHECK (source_poi_version > 0),
    schema_version integer NOT NULL CHECK (schema_version > 0),
    publication_status text NOT NULL CHECK (publication_status IN ('online', 'offline')),
    city_id uuid NOT NULL,
    poi_category text NOT NULL CHECK (poi_category IN ('attraction', 'restaurant', 'museum', 'shopping', 'experience', 'embassy')),
    location geography(Point, 4326),
    sort_order integer NOT NULL,
    snapshot jsonb NOT NULL CHECK (jsonb_typeof(snapshot) = 'object'),
    published_by_id uuid,
    request_id text NOT NULL CHECK (length(request_id) BETWEEN 1 AND 200),
    published_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (poi_id, publication_number)
);

CREATE INDEX poi_publication_versions_city_id_idx ON content.poi_publication_versions (city_id);
CREATE INDEX poi_publication_versions_published_by_id_idx ON content.poi_publication_versions (published_by_id);
CREATE INDEX poi_publication_versions_public_listing_idx ON content.poi_publication_versions (publication_status, city_id, poi_category, sort_order, id);
CREATE INDEX poi_publication_versions_location_gist_idx ON content.poi_publication_versions USING gist (location);

-- +goose StatementBegin
CREATE FUNCTION content.reject_poi_publication_version_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'content.poi_publication_versions is append-only'
        USING ERRCODE = '55000';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER poi_publication_versions_append_only
BEFORE UPDATE OR DELETE ON content.poi_publication_versions
FOR EACH ROW
EXECUTE FUNCTION content.reject_poi_publication_version_mutation();

-- +goose Down
DROP TABLE content.poi_publication_versions;
DROP FUNCTION content.reject_poi_publication_version_mutation();
DROP TABLE content.poi_status_log;
DROP TABLE content.poi_embassies;
DROP TABLE content.poi_facility_links;
DROP TABLE content.poi_media_translations;
DROP TABLE content.poi_media;
DROP TABLE content.poi_opening_periods;
DROP TABLE content.poi_translations;
DROP TABLE content.pois;
DROP TABLE content.dictionary_translations;
DROP TABLE content.poi_facilities;
DROP TABLE content.poi_experience_categories;
DROP TABLE content.poi_shopping_types;
DROP TABLE content.poi_cuisines;
DROP TABLE content.poi_types;
