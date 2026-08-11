-- +goose Up
CREATE TABLE content.city_translations (
    id uuid PRIMARY KEY,
    city_id uuid NOT NULL,
    locale text NOT NULL CHECK (locale IN ('en','zh','zh-TW','ja','ko','vi','th','ms','fr','it','id','ru','pt')),
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 300),
    source_kind text NOT NULL DEFAULT 'manual' CHECK (source_kind IN ('manual','import','machine')),
    publication_status text NOT NULL DEFAULT 'draft' CHECK (publication_status IN ('draft','published')),
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (city_id, locale),
    CHECK (updated_at >= created_at)
);
CREATE INDEX city_translations_city_id_idx ON content.city_translations (city_id);
CREATE INDEX city_translations_public_locale_idx
    ON content.city_translations (locale, city_id)
    WHERE publication_status = 'published';

-- +goose Down
DROP TABLE content.city_translations;
