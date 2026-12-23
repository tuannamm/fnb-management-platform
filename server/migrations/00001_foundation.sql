-- +goose Up
CREATE SCHEMA core;

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'fnb_app') THEN
        CREATE ROLE fnb_app NOLOGIN;
    END IF;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA core TO fnb_app;

-- The organization that db.InOrganization states for one transaction. Without it, no row matches.
CREATE FUNCTION core.current_organization() RETURNS uuid
LANGUAGE sql STABLE AS $$ SELECT nullif(current_setting('app.organization_id', true), '')::uuid $$;

-- Every table of an organization calls this once (T1-Q02.1). FORCE also binds the table owner, but never a superuser.
-- +goose StatementBegin
CREATE FUNCTION core.isolate(target regclass, organization_column text DEFAULT 'organization_id') RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    EXECUTE format('ALTER TABLE %s ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY', target);
    EXECUTE format('CREATE POLICY one_organization ON %1$s USING (%2$I = (SELECT core.current_organization())) WITH CHECK (%2$I = (SELECT core.current_organization()))', target, organization_column);
END
$$;
-- +goose StatementEnd
REVOKE EXECUTE ON FUNCTION core.isolate FROM PUBLIC;

CREATE TABLE core.log_entries (
    id               uuid PRIMARY KEY,
    at               timestamptz NOT NULL DEFAULT now(),
    organization_id  uuid,
    actor_account_id uuid,
    actor_role       text NOT NULL DEFAULT '',
    scope            text NOT NULL DEFAULT '',
    permission       text NOT NULL DEFAULT '',
    event            text NOT NULL,
    object_type      text NOT NULL DEFAULT '',
    object_id        uuid,
    result           text NOT NULL CHECK (result IN ('allowed', 'refused', 'failed')),
    reason           text NOT NULL DEFAULT '',
    old_values       jsonb,
    new_values       jsonb,
    request_id       text NOT NULL DEFAULT ''
);
CREATE INDEX log_entries_by_time ON core.log_entries (organization_id, at);
SELECT core.isolate('core.log_entries');
-- Nobody changes a log entry (BR-614), so the application may only add and read.
-- The time comes from the database.
GRANT SELECT, INSERT (id, organization_id, actor_account_id, actor_role, scope, permission, event, object_type, object_id, result, reason, old_values, new_values, request_id)
    ON core.log_entries TO fnb_app;

CREATE TABLE core.action_results (
    scope_id     uuid NOT NULL,
    action_id    uuid NOT NULL,
    content_hash bytea NOT NULL,
    status       smallint,
    record_id    uuid,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (scope_id, action_id)
);
SELECT core.isolate('core.action_results', 'scope_id');
GRANT SELECT, INSERT (scope_id, action_id, content_hash), UPDATE (status, record_id) ON core.action_results TO fnb_app;

-- +goose Down
DROP SCHEMA core CASCADE;
