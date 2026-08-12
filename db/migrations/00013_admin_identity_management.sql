-- +goose Up
ALTER TABLE identity.admin_one_time_tokens
    ADD COLUMN issuance_context text
    CHECK (issuance_context IS NULL OR char_length(issuance_context) BETWEEN 1 AND 1000);

CREATE TABLE identity.management_idempotency (
    actor_admin_id uuid NOT NULL,
    operation text NOT NULL CHECK (operation ~ '^[a-z][a-z0-9_.]{0,199}$'),
    key_digest bytea NOT NULL CHECK (octet_length(key_digest) = 32),
    request_digest bytea NOT NULL CHECK (octet_length(request_digest) = 32),
    response_kind text NOT NULL CHECK (response_kind IN ('admin', 'role', 'token')),
    response_snapshot jsonb NOT NULL CHECK (jsonb_typeof(response_snapshot) = 'object'),
    token_id bytea CHECK (token_id IS NULL OR octet_length(token_id) = 32),
    token_key_version integer CHECK (token_key_version IS NULL OR token_key_version > 0),
    token_purpose text CHECK (token_purpose IS NULL OR token_purpose IN ('activation', 'password_reset')),
    token_context text CHECK (token_context IS NULL OR char_length(token_context) BETWEEN 1 AND 1000),
    token_expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (actor_admin_id, operation, key_digest),
    CHECK (
        (response_kind <> 'token' AND token_id IS NULL AND token_key_version IS NULL AND token_purpose IS NULL AND token_context IS NULL AND token_expires_at IS NULL)
        OR
        (response_kind = 'token' AND token_id IS NOT NULL AND token_key_version IS NOT NULL AND token_purpose IS NOT NULL AND token_context IS NOT NULL AND token_expires_at IS NOT NULL)
    )
);

CREATE INDEX management_idempotency_created_at_idx ON identity.management_idempotency (created_at);

-- +goose Down
DROP TABLE identity.management_idempotency;
ALTER TABLE identity.admin_one_time_tokens DROP COLUMN issuance_context;
