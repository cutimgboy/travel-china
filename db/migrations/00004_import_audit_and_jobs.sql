-- +goose Up
CREATE TABLE content.poi_import_batches (
    id uuid PRIMARY KEY,
    storage_key text NOT NULL CHECK (length(storage_key) BETWEEN 1 AND 1000),
    original_filename text NOT NULL CHECK (length(original_filename) BETWEEN 1 AND 500),
    file_sha256 text NOT NULL CHECK (file_sha256 ~ '^[0-9a-f]{64}$'),
    file_size bigint NOT NULL CHECK (file_size > 0),
    mime_type text NOT NULL CHECK (length(mime_type) BETWEEN 1 AND 200),
    source_kind text NOT NULL CHECK (source_kind = 'crawler_spreadsheet'),
    trust_level text NOT NULL CHECK (trust_level = 'unverified'),
    scope_city text,
    scope_primary_category text,
    scope_secondary_category text,
    source_timezone text NOT NULL CHECK (length(source_timezone) BETWEEN 1 AND 100),
    parser_version text NOT NULL CHECK (length(parser_version) BETWEEN 1 AND 100),
    normalizer_version text NOT NULL CHECK (length(normalizer_version) BETWEEN 1 AND 100),
    matcher_version text NOT NULL CHECK (length(matcher_version) BETWEEN 1 AND 100),
    uploaded_by_id uuid,
    source_batch_id uuid,
    job_id uuid,
    status text NOT NULL CHECK (status IN ('uploaded', 'processing', 'ready_for_review', 'applying', 'completed', 'failed')),
    total_records integer NOT NULL DEFAULT 0 CHECK (total_records >= 0),
    valid_records integer NOT NULL DEFAULT 0 CHECK (valid_records >= 0),
    pending_review_records integer NOT NULL DEFAULT 0 CHECK (pending_review_records >= 0),
    ignored_records integer NOT NULL DEFAULT 0 CHECK (ignored_records >= 0),
    failed_records integer NOT NULL DEFAULT 0 CHECK (failed_records >= 0),
    error_code text,
    error_summary text,
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    started_at timestamptz,
    completed_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (file_sha256, parser_version),
    CHECK (updated_at >= created_at),
    CHECK (started_at IS NULL OR started_at >= created_at),
    CHECK (completed_at IS NULL OR completed_at >= created_at),
    CHECK (valid_records <= total_records),
    CHECK (pending_review_records <= total_records),
    CHECK (ignored_records <= total_records),
    CHECK (failed_records <= total_records),
    CHECK (source_batch_id IS NULL OR source_batch_id <> id)
);

CREATE INDEX poi_import_batches_uploaded_by_id_idx ON content.poi_import_batches (uploaded_by_id);
CREATE INDEX poi_import_batches_source_batch_id_idx ON content.poi_import_batches (source_batch_id);
CREATE INDEX poi_import_batches_job_id_idx ON content.poi_import_batches (job_id);
CREATE INDEX poi_import_batches_status_created_at_idx ON content.poi_import_batches (status, created_at, id);

CREATE TABLE content.poi_import_records (
    id uuid PRIMARY KEY,
    batch_id uuid NOT NULL,
    row_number integer NOT NULL CHECK (row_number > 0),
    source_record_id text,
    raw_payload jsonb NOT NULL CHECK (jsonb_typeof(raw_payload) = 'object'),
    raw_name text,
    normalized_name text,
    normalization_version text NOT NULL CHECK (length(normalization_version) BETWEEN 1 AND 100),
    raw_address text,
    normalized_address text,
    raw_phone text,
    normalized_phone text,
    raw_city text,
    raw_primary_category text,
    raw_secondary_category text,
    raw_tags text[] NOT NULL DEFAULT '{}',
    raw_opening_hours text,
    raw_price text,
    raw_rating text,
    raw_ranking text,
    raw_review_count text,
    raw_summary text,
    collected_at timestamptz,
    parsed_poi_category text CHECK (parsed_poi_category IS NULL OR parsed_poi_category IN ('attraction', 'restaurant', 'museum', 'shopping', 'experience', 'embassy')),
    parsed_explore_category text,
    parsed_explore_subcategory text,
    parsed_price_cny numeric(12,2) CHECK (parsed_price_cny IS NULL OR parsed_price_cny >= 0),
    parsed_opening_periods jsonb CHECK (parsed_opening_periods IS NULL OR jsonb_typeof(parsed_opening_periods) = 'array'),
    quality_codes text[] NOT NULL DEFAULT '{}',
    status text NOT NULL CHECK (status IN ('unmatched', 'suggested_match', 'create_draft', 'link_existing', 'ignored', 'invalid')),
    final_decision text CHECK (final_decision IS NULL OR final_decision IN ('create_draft', 'link_existing', 'ignore')),
    linked_poi_id uuid,
    decided_by_id uuid,
    decided_at timestamptz,
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (batch_id, row_number),
    CHECK (updated_at >= created_at),
    CHECK ((final_decision IS NULL AND decided_by_id IS NULL AND decided_at IS NULL) OR (final_decision IS NOT NULL AND decided_by_id IS NOT NULL AND decided_at IS NOT NULL)),
    CHECK (final_decision <> 'link_existing' OR linked_poi_id IS NOT NULL)
);

CREATE INDEX poi_import_records_linked_poi_id_idx ON content.poi_import_records (linked_poi_id);
CREATE INDEX poi_import_records_decided_by_id_idx ON content.poi_import_records (decided_by_id);
CREATE INDEX poi_import_records_status_idx ON content.poi_import_records (batch_id, status, row_number, id);

CREATE TABLE content.poi_import_matches (
    id uuid PRIMARY KEY,
    record_id uuid NOT NULL,
    poi_id uuid NOT NULL,
    matcher_version text NOT NULL CHECK (length(matcher_version) BETWEEN 1 AND 100),
    score numeric(7,6) NOT NULL CHECK (score BETWEEN 0 AND 1),
    reason_codes text[] NOT NULL CHECK (cardinality(reason_codes) > 0),
    candidate_rank integer NOT NULL CHECK (candidate_rank > 0),
    decision text NOT NULL DEFAULT 'pending' CHECK (decision IN ('pending', 'accepted', 'rejected')),
    decided_by_id uuid,
    decided_at timestamptz,
    decision_reason text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (record_id, poi_id, matcher_version),
    CHECK ((decision = 'pending' AND decided_by_id IS NULL AND decided_at IS NULL) OR (decision <> 'pending' AND decided_by_id IS NOT NULL AND decided_at IS NOT NULL))
);

CREATE INDEX poi_import_matches_poi_id_idx ON content.poi_import_matches (poi_id);
CREATE INDEX poi_import_matches_decided_by_id_idx ON content.poi_import_matches (decided_by_id);
CREATE INDEX poi_import_matches_record_rank_idx ON content.poi_import_matches (record_id, candidate_rank, id);
CREATE UNIQUE INDEX poi_import_matches_one_accepted_idx ON content.poi_import_matches (record_id) WHERE decision = 'accepted';

CREATE TABLE content.poi_import_field_changes (
    id uuid PRIMARY KEY,
    record_id uuid NOT NULL,
    poi_id uuid NOT NULL,
    field_code text NOT NULL CHECK (field_code IN ('name', 'address', 'phone', 'opening_periods', 'price_cny', 'summary', 'location', 'sub_type_id', 'cuisine_id', 'shopping_type_id', 'experience_category_id', 'is_halal', 'is_vegetarian')),
    current_value jsonb NOT NULL,
    suggested_value jsonb NOT NULL,
    suggestion_version integer NOT NULL CHECK (suggestion_version > 0),
    source_poi_version bigint NOT NULL CHECK (source_poi_version > 0),
    decision text NOT NULL DEFAULT 'pending' CHECK (decision IN ('pending', 'accepted', 'rejected')),
    decided_by_id uuid,
    decided_at timestamptz,
    decision_reason text,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((decision = 'pending' AND decided_by_id IS NULL AND decided_at IS NULL) OR (decision <> 'pending' AND decided_by_id IS NOT NULL AND decided_at IS NOT NULL))
);

CREATE INDEX poi_import_field_changes_record_id_idx ON content.poi_import_field_changes (record_id);
CREATE INDEX poi_import_field_changes_poi_id_idx ON content.poi_import_field_changes (poi_id);
CREATE INDEX poi_import_field_changes_decided_by_id_idx ON content.poi_import_field_changes (decided_by_id);
CREATE UNIQUE INDEX poi_import_field_changes_one_pending_idx ON content.poi_import_field_changes (record_id, poi_id, field_code) WHERE decision = 'pending';

CREATE TABLE platform.audit_log (
    id uuid PRIMARY KEY,
    actor_id uuid,
    actor_name text,
    action text NOT NULL CHECK (length(action) BETWEEN 1 AND 200),
    object_kind text NOT NULL CHECK (length(object_kind) BETWEEN 1 AND 100),
    object_id uuid NOT NULL,
    before_state jsonb,
    after_state jsonb,
    request_id text NOT NULL CHECK (length(request_id) BETWEEN 1 AND 200),
    client_ip inet,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    CHECK (before_state IS NOT NULL OR after_state IS NOT NULL)
);

CREATE INDEX audit_log_actor_id_idx ON platform.audit_log (actor_id);
CREATE INDEX audit_log_object_id_idx ON platform.audit_log (object_id);
CREATE INDEX audit_log_object_occurred_at_idx ON platform.audit_log (object_kind, object_id, occurred_at DESC, id);
CREATE INDEX audit_log_request_id_idx ON platform.audit_log (request_id);

CREATE TABLE platform.outbox_events (
    id uuid PRIMARY KEY,
    event_kind text NOT NULL CHECK (length(event_kind) BETWEEN 1 AND 200),
    aggregate_kind text NOT NULL CHECK (length(aggregate_kind) BETWEEN 1 AND 100),
    aggregate_id uuid NOT NULL,
    payload jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    occurred_at timestamptz NOT NULL,
    dispatched_at timestamptz,
    dispatch_attempts integer NOT NULL DEFAULT 0 CHECK (dispatch_attempts >= 0),
    next_attempt_at timestamptz,
    dispatch_owner text,
    dispatch_lease_expires_at timestamptz,
    last_error_code text,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((dispatch_owner IS NULL AND dispatch_lease_expires_at IS NULL) OR (dispatch_owner IS NOT NULL AND dispatch_lease_expires_at IS NOT NULL)),
    CHECK (dispatched_at IS NULL OR dispatched_at >= occurred_at)
);

CREATE INDEX outbox_events_aggregate_id_idx ON platform.outbox_events (aggregate_id);
CREATE INDEX outbox_events_aggregate_idx ON platform.outbox_events (aggregate_kind, aggregate_id, occurred_at, id);
CREATE INDEX outbox_events_dispatch_idx ON platform.outbox_events (next_attempt_at, occurred_at, id) WHERE dispatched_at IS NULL;

CREATE TABLE platform.jobs (
    id uuid PRIMARY KEY,
    kind text NOT NULL CHECK (length(kind) BETWEEN 1 AND 200),
    dedupe_key text NOT NULL CHECK (length(dedupe_key) BETWEEN 1 AND 500),
    payload jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    status text NOT NULL CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'dead')),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    max_attempts integer NOT NULL CHECK (max_attempts > 0),
    available_at timestamptz NOT NULL,
    lease_owner text,
    lease_expires_at timestamptz,
    last_error_code text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    UNIQUE (kind, dedupe_key),
    CHECK (attempts <= max_attempts),
    CHECK ((lease_owner IS NULL AND lease_expires_at IS NULL) OR (lease_owner IS NOT NULL AND lease_expires_at IS NOT NULL)),
    CHECK (updated_at >= created_at),
    CHECK (completed_at IS NULL OR completed_at >= created_at)
);

CREATE INDEX jobs_claim_idx ON platform.jobs (available_at, created_at, id) WHERE status IN ('pending', 'failed');
CREATE INDEX jobs_lease_idx ON platform.jobs (lease_expires_at, id) WHERE status = 'running';

-- +goose Down
DROP TABLE platform.jobs;
DROP TABLE platform.outbox_events;
DROP TABLE platform.audit_log;
DROP TABLE content.poi_import_field_changes;
DROP TABLE content.poi_import_matches;
DROP TABLE content.poi_import_records;
DROP TABLE content.poi_import_batches;
