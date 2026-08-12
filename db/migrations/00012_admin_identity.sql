-- +goose Up
CREATE SCHEMA identity;

CREATE TABLE identity.admin_accounts (
    id uuid PRIMARY KEY,
    email text,
    email_normalized text,
    display_name text,
    locale text NOT NULL DEFAULT 'zh-CN' CHECK (char_length(locale) BETWEEN 2 AND 35),
    note text NOT NULL DEFAULT '' CHECK (char_length(note) <= 2000),
    status text NOT NULL CHECK (status IN ('invited', 'active', 'disabled', 'anonymized')),
    auth_version bigint NOT NULL DEFAULT 1 CHECK (auth_version > 0),
    failed_login_count integer NOT NULL DEFAULT 0 CHECK (failed_login_count >= 0),
    failed_window_started_at timestamptz,
    locked_until timestamptz,
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by_id uuid,
    activated_at timestamptz,
    activated_by_id uuid,
    last_login_at timestamptz,
    disabled_at timestamptz,
    disabled_by_id uuid,
    anonymized_at timestamptz,
    anonymized_by_id uuid,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by_id uuid,
    CHECK (
        (status = 'anonymized' AND email IS NULL AND email_normalized IS NULL AND display_name IS NULL AND anonymized_at IS NOT NULL)
        OR
        (status <> 'anonymized' AND email IS NOT NULL AND email_normalized IS NOT NULL AND display_name IS NOT NULL AND anonymized_at IS NULL)
    ),
    CHECK (email_normalized IS NULL OR (email_normalized = lower(email_normalized) AND email_normalized = btrim(email_normalized) AND char_length(email_normalized) BETWEEN 3 AND 320)),
    CHECK (email IS NULL OR (email = btrim(email) AND char_length(email) BETWEEN 3 AND 320)),
    CHECK (display_name IS NULL OR (display_name = btrim(display_name) AND char_length(display_name) BETWEEN 1 AND 200)),
    CHECK ((failed_login_count = 0 AND failed_window_started_at IS NULL) OR (failed_login_count > 0 AND failed_window_started_at IS NOT NULL)),
    CHECK (status = 'active' OR locked_until IS NULL),
    CHECK ((status = 'disabled') = (disabled_at IS NOT NULL)),
    CHECK (activated_at IS NULL OR activated_at >= created_at),
    CHECK (updated_at >= created_at)
);

CREATE UNIQUE INDEX admin_accounts_email_normalized_uidx ON identity.admin_accounts (email_normalized) WHERE status <> 'anonymized';
CREATE INDEX admin_accounts_status_idx ON identity.admin_accounts (status, id);
CREATE INDEX admin_accounts_created_by_id_idx ON identity.admin_accounts (created_by_id);
CREATE INDEX admin_accounts_activated_by_id_idx ON identity.admin_accounts (activated_by_id);
CREATE INDEX admin_accounts_disabled_by_id_idx ON identity.admin_accounts (disabled_by_id);
CREATE INDEX admin_accounts_anonymized_by_id_idx ON identity.admin_accounts (anonymized_by_id);
CREATE INDEX admin_accounts_updated_by_id_idx ON identity.admin_accounts (updated_by_id);
CREATE INDEX admin_accounts_locked_until_idx ON identity.admin_accounts (locked_until) WHERE locked_until IS NOT NULL;

CREATE TABLE identity.admin_password_credentials (
    id uuid PRIMARY KEY,
    admin_id uuid NOT NULL,
    password_hash text NOT NULL CHECK (char_length(password_hash) BETWEEN 1 AND 1000),
    password_changed_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (password_changed_at >= created_at),
    CHECK (updated_at >= created_at)
);

CREATE UNIQUE INDEX admin_password_credentials_admin_id_uidx ON identity.admin_password_credentials (admin_id);

CREATE TABLE identity.permissions (
    code text PRIMARY KEY CHECK (code ~ '^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$'),
    module text NOT NULL CHECK (module ~ '^[a-z][a-z0-9_]*$'),
    description text NOT NULL CHECK (char_length(description) BETWEEN 1 AND 500),
    delegation_policy text NOT NULL CHECK (delegation_policy IN ('assignable', 'system_only')),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'retired')),
    introduced_at timestamptz NOT NULL DEFAULT now(),
    retired_at timestamptz,
    CHECK ((status = 'active' AND retired_at IS NULL) OR (status = 'retired' AND retired_at IS NOT NULL AND retired_at >= introduced_at))
);

CREATE INDEX permissions_module_status_idx ON identity.permissions (module, status, code);

CREATE TABLE identity.roles (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE CHECK (code ~ '^[a-z][a-z0-9_]{2,99}$'),
    display_name text NOT NULL CHECK (display_name = btrim(display_name) AND char_length(display_name) BETWEEN 1 AND 200),
    description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 1000),
    kind text NOT NULL CHECK (kind IN ('system_administrator', 'default_administrator', 'custom')),
    status text NOT NULL CHECK (status IN ('active', 'disabled')),
    protected boolean NOT NULL,
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by_id uuid,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by_id uuid,
    disabled_at timestamptz,
    disabled_by_id uuid,
    CHECK (
        (kind = 'system_administrator' AND code = 'system_administrator' AND protected AND status = 'active' AND disabled_at IS NULL)
        OR (kind = 'default_administrator' AND code = 'default_administrator' AND protected AND status = 'active' AND disabled_at IS NULL)
        OR (kind = 'custom' AND NOT protected AND ((status = 'active' AND disabled_at IS NULL) OR (status = 'disabled' AND disabled_at IS NOT NULL)))
    ),
    CHECK (updated_at >= created_at)
);

CREATE UNIQUE INDEX roles_system_administrator_kind_uidx ON identity.roles (kind) WHERE kind = 'system_administrator';
CREATE UNIQUE INDEX roles_default_administrator_kind_uidx ON identity.roles (kind) WHERE kind = 'default_administrator';
CREATE INDEX roles_status_idx ON identity.roles (status, id);
CREATE INDEX roles_created_by_id_idx ON identity.roles (created_by_id);
CREATE INDEX roles_updated_by_id_idx ON identity.roles (updated_by_id);
CREATE INDEX roles_disabled_by_id_idx ON identity.roles (disabled_by_id);

CREATE TABLE identity.role_permissions (
    role_id uuid NOT NULL,
    permission_code text NOT NULL,
    granted_by_id uuid,
    granted_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (role_id, permission_code),
    CHECK (char_length(permission_code) BETWEEN 1 AND 200)
);

CREATE INDEX role_permissions_permission_code_idx ON identity.role_permissions (permission_code, role_id);
CREATE INDEX role_permissions_granted_by_id_idx ON identity.role_permissions (granted_by_id);

CREATE TABLE identity.admin_role_assignments (
    admin_id uuid NOT NULL,
    role_id uuid NOT NULL,
    assigned_by_id uuid NOT NULL,
    assigned_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (admin_id, role_id)
);

CREATE INDEX admin_role_assignments_role_id_idx ON identity.admin_role_assignments (role_id, admin_id);
CREATE INDEX admin_role_assignments_assigned_by_id_idx ON identity.admin_role_assignments (assigned_by_id);

CREATE TABLE identity.admin_sessions (
    id uuid PRIMARY KEY,
    admin_id uuid NOT NULL,
    token_digest bytea NOT NULL CHECK (octet_length(token_digest) = 32),
    issued_auth_version bigint NOT NULL CHECK (issued_auth_version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL,
    idle_expires_at timestamptz NOT NULL,
    absolute_expires_at timestamptz NOT NULL,
    last_ip inet,
    user_agent text NOT NULL DEFAULT '' CHECK (char_length(user_agent) <= 512),
    revoked_at timestamptz,
    revoked_reason text CHECK (revoked_reason IS NULL OR char_length(revoked_reason) BETWEEN 1 AND 200),
    revoked_by_id uuid,
    CHECK (last_seen_at >= created_at),
    CHECK (idle_expires_at > last_seen_at),
    CHECK (absolute_expires_at > created_at),
    CHECK (idle_expires_at <= absolute_expires_at),
    CHECK ((revoked_at IS NULL AND revoked_reason IS NULL AND revoked_by_id IS NULL) OR (revoked_at IS NOT NULL AND revoked_reason IS NOT NULL AND revoked_at >= created_at))
);

CREATE UNIQUE INDEX admin_sessions_token_digest_uidx ON identity.admin_sessions (token_digest);
CREATE INDEX admin_sessions_admin_id_idx ON identity.admin_sessions (admin_id);
CREATE INDEX admin_sessions_revoked_by_id_idx ON identity.admin_sessions (revoked_by_id);
CREATE INDEX admin_sessions_active_admin_idx ON identity.admin_sessions (admin_id, absolute_expires_at, idle_expires_at, created_at, id) WHERE revoked_at IS NULL;

CREATE TABLE identity.admin_one_time_tokens (
    id uuid PRIMARY KEY,
    admin_id uuid NOT NULL,
    purpose text NOT NULL CHECK (purpose IN ('activation', 'password_reset')),
    key_version integer NOT NULL CHECK (key_version > 0),
    token_id bytea NOT NULL CHECK (octet_length(token_id) = 32),
    token_digest bytea NOT NULL CHECK (octet_length(token_digest) = 32),
    idempotency_digest bytea NOT NULL CHECK (octet_length(idempotency_digest) = 32),
    issued_by_id uuid,
    issued_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    revoked_at timestamptz,
    CHECK (expires_at > issued_at),
    CHECK (used_at IS NULL OR (used_at >= issued_at AND used_at <= expires_at)),
    CHECK (revoked_at IS NULL OR revoked_at >= issued_at),
    CHECK (used_at IS NULL OR revoked_at IS NULL)
);

CREATE UNIQUE INDEX admin_one_time_tokens_token_digest_uidx ON identity.admin_one_time_tokens (token_digest);
CREATE UNIQUE INDEX admin_one_time_tokens_token_id_uidx ON identity.admin_one_time_tokens (token_id);
CREATE UNIQUE INDEX admin_one_time_tokens_idempotency_digest_uidx ON identity.admin_one_time_tokens (idempotency_digest);
CREATE INDEX admin_one_time_tokens_admin_id_idx ON identity.admin_one_time_tokens (admin_id);
CREATE INDEX admin_one_time_tokens_issued_by_id_idx ON identity.admin_one_time_tokens (issued_by_id);
CREATE INDEX admin_one_time_tokens_active_admin_purpose_idx ON identity.admin_one_time_tokens (admin_id, purpose, expires_at, issued_at, id) WHERE used_at IS NULL AND revoked_at IS NULL;

CREATE TABLE identity.security_events (
    id uuid PRIMARY KEY,
    event_kind text NOT NULL CHECK (event_kind ~ '^[a-z][a-z0-9_.]{0,199}$'),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    result text NOT NULL CHECK (result IN ('succeeded', 'failed', 'denied')),
    reason_code text CHECK (reason_code IS NULL OR reason_code ~ '^[A-Z][A-Z0-9_]{0,99}$'),
    target_admin_id uuid,
    actor_admin_id uuid,
    session_id uuid,
    request_id text CHECK (request_id IS NULL OR char_length(request_id) BETWEEN 1 AND 200),
    client_ip inet,
    user_agent text NOT NULL DEFAULT '' CHECK (char_length(user_agent) <= 512),
    subject_fingerprint bytea CHECK (subject_fingerprint IS NULL OR octet_length(subject_fingerprint) = 32),
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(metadata) = 'object'),
    CHECK ((result = 'succeeded' AND reason_code IS NULL) OR (result <> 'succeeded' AND reason_code IS NOT NULL))
);

CREATE INDEX security_events_target_admin_id_idx ON identity.security_events (target_admin_id, occurred_at DESC, id);
CREATE INDEX security_events_actor_admin_id_idx ON identity.security_events (actor_admin_id, occurred_at DESC, id);
CREATE INDEX security_events_session_id_idx ON identity.security_events (session_id, occurred_at DESC, id);
CREATE INDEX security_events_request_id_idx ON identity.security_events (request_id) WHERE request_id IS NOT NULL;
CREATE INDEX security_events_subject_fingerprint_idx ON identity.security_events (subject_fingerprint, occurred_at DESC) WHERE subject_fingerprint IS NOT NULL;
CREATE INDEX security_events_kind_occurred_at_idx ON identity.security_events (event_kind, occurred_at DESC, id);

INSERT INTO identity.permissions (code, module, description, delegation_policy) VALUES
    ('content.poi.read', 'content', 'Read POI content', 'assignable'),
    ('content.poi.write', 'content', 'Create and edit POI content', 'assignable'),
    ('content.poi.publish', 'content', 'Publish and offline POI content', 'assignable'),
    ('content.poi.import', 'content', 'Import and reconcile POI content', 'assignable'),
    ('identity.admin.read', 'identity', 'Read administrator accounts', 'system_only'),
    ('identity.admin.manage', 'identity', 'Manage administrator accounts', 'system_only'),
    ('identity.rbac.read', 'identity', 'Read roles and permissions', 'system_only'),
    ('identity.rbac.manage', 'identity', 'Manage roles and assignments', 'system_only');

INSERT INTO identity.roles (id, code, display_name, description, kind, status, protected) VALUES
    ('10000000-0000-4000-8000-000000000001', 'system_administrator', '系统管理员', '受保护且隐式拥有全部有效权限', 'system_administrator', 'active', true),
    ('10000000-0000-4000-8000-000000000002', 'default_administrator', '普通管理员', '默认业务内容权限模板', 'default_administrator', 'active', true);

INSERT INTO identity.role_permissions (role_id, permission_code)
SELECT '10000000-0000-4000-8000-000000000002', code
FROM identity.permissions
WHERE code IN ('content.poi.read', 'content.poi.write', 'content.poi.publish', 'content.poi.import');

ALTER TABLE platform.audit_log DROP CONSTRAINT audit_log_check;
ALTER TABLE platform.audit_log ALTER COLUMN object_id DROP NOT NULL;
ALTER TABLE platform.audit_log
    ADD COLUMN session_id uuid,
    ADD COLUMN role_codes text[] NOT NULL DEFAULT '{}'::text[],
    ADD COLUMN module text NOT NULL DEFAULT 'legacy' CHECK (module ~ '^[a-z][a-z0-9_]{0,99}$'),
    ADD COLUMN result text NOT NULL DEFAULT 'succeeded' CHECK (result IN ('succeeded', 'failed', 'denied')),
    ADD COLUMN failure_code text CHECK (failure_code IS NULL OR failure_code ~ '^[A-Z][A-Z0-9_]{0,99}$'),
    ADD COLUMN user_agent text NOT NULL DEFAULT '' CHECK (char_length(user_agent) <= 512),
    ADD COLUMN query_summary jsonb CHECK (query_summary IS NULL OR jsonb_typeof(query_summary) = 'object'),
    ADD CONSTRAINT audit_log_snapshot_or_query_check CHECK (before_state IS NOT NULL OR after_state IS NOT NULL OR query_summary IS NOT NULL),
    ADD CONSTRAINT audit_log_result_failure_check CHECK ((result = 'succeeded' AND failure_code IS NULL) OR (result <> 'succeeded' AND failure_code IS NOT NULL));

CREATE INDEX audit_log_session_id_idx ON platform.audit_log (session_id) WHERE session_id IS NOT NULL;
CREATE INDEX audit_log_module_occurred_at_idx ON platform.audit_log (module, occurred_at DESC, id);

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM platform.audit_log
        WHERE object_id IS NULL
           OR (before_state IS NULL AND after_state IS NULL)
    ) THEN
        RAISE EXCEPTION 'cannot roll back identity audit expansion without losing audit data'
            USING ERRCODE = '55000';
    END IF;
END
$$;
-- +goose StatementEnd

DROP INDEX platform.audit_log_module_occurred_at_idx;
DROP INDEX platform.audit_log_session_id_idx;
ALTER TABLE platform.audit_log
    DROP CONSTRAINT audit_log_result_failure_check,
    DROP CONSTRAINT audit_log_snapshot_or_query_check,
    DROP COLUMN query_summary,
    DROP COLUMN user_agent,
    DROP COLUMN failure_code,
    DROP COLUMN result,
    DROP COLUMN module,
    DROP COLUMN role_codes,
    DROP COLUMN session_id;
ALTER TABLE platform.audit_log ALTER COLUMN object_id SET NOT NULL;
ALTER TABLE platform.audit_log ADD CONSTRAINT audit_log_check CHECK (before_state IS NOT NULL OR after_state IS NOT NULL);
DROP TABLE identity.security_events;
DROP TABLE identity.admin_one_time_tokens;
DROP TABLE identity.admin_sessions;
DROP TABLE identity.admin_role_assignments;
DROP TABLE identity.role_permissions;
DROP TABLE identity.roles;
DROP TABLE identity.permissions;
DROP TABLE identity.admin_password_credentials;
DROP TABLE identity.admin_accounts;
DROP SCHEMA identity;
