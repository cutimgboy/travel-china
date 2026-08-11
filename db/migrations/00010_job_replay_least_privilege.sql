-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION platform.replay_dead_job(
    p_job_id uuid,
    p_operator_id uuid,
    p_operator_name text,
    p_reason text,
    p_occurred_at timestamptz
) RETURNS boolean
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
    v_job platform.jobs%ROWTYPE;
BEGIN
    IF p_job_id IS NULL
       OR p_job_id = '00000000-0000-0000-0000-000000000000'::uuid
       OR p_operator_id IS NULL
       OR p_operator_id = '00000000-0000-0000-0000-000000000000'::uuid
       OR p_operator_name IS NULL
       OR pg_catalog.btrim(p_operator_name) = ''
       OR pg_catalog.char_length(pg_catalog.btrim(p_operator_name)) > 200
       OR p_reason IS NULL
       OR pg_catalog.btrim(p_reason) = ''
       OR pg_catalog.char_length(pg_catalog.btrim(p_reason)) > 1000
       OR p_occurred_at IS NULL THEN
        RAISE EXCEPTION 'job replay requires job, operator id/name, reason, and occurrence time'
            USING ERRCODE = '22023';
    END IF;

    SELECT *
    INTO v_job
    FROM platform.jobs
    WHERE id = p_job_id AND status = 'dead'
    FOR UPDATE;
    IF NOT FOUND THEN
        RETURN false;
    END IF;

    UPDATE platform.jobs
    SET status = 'pending', attempts = 0, available_at = p_occurred_at,
        lease_owner = NULL, lease_expires_at = NULL, last_error_code = NULL,
        completed_at = NULL, updated_at = p_occurred_at
    WHERE id = p_job_id AND status = 'dead';

    INSERT INTO platform.audit_log (
        id,actor_id,actor_name,action,object_kind,object_id,
        before_state,after_state,request_id,occurred_at
    ) VALUES (
        pg_catalog.gen_random_uuid(),
        p_operator_id,
        pg_catalog.btrim(p_operator_name),
        'platform.job.replayed',
        'job',
        p_job_id,
        pg_catalog.jsonb_build_object(
            'status', v_job.status,
            'attempts', v_job.attempts,
            'lastErrorCode', v_job.last_error_code
        ),
        pg_catalog.jsonb_build_object(
            'status', 'pending',
            'attempts', 0,
            'reason', pg_catalog.btrim(p_reason)
        ),
        pg_catalog.format('jobctl-replay:%s:%s', p_job_id, pg_catalog.gen_random_uuid()),
        p_occurred_at
    );
    RETURN true;
END
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION platform.replay_dead_job(uuid,uuid,text,text,timestamptz) FROM PUBLIC;

-- +goose Down
DROP FUNCTION platform.replay_dead_job(uuid,uuid,text,text,timestamptz);
