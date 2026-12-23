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

-- Stub: isolation is not switched on yet.
-- +goose StatementBegin
CREATE FUNCTION core.isolate(target regclass, organization_column text DEFAULT 'organization_id') RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    RETURN;
END
$$;
-- +goose StatementEnd

CREATE TABLE core.log_entries (
    id               uuid PRIMARY KEY,
    at               timestamptz NOT NULL DEFAULT now(),
    organization_id  uuid,
    actor_account_id uuid,
    actor_role       text NOT NULL DEFAULT '',
    scope            text NOT NULL DEFAULT '',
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
GRANT ALL ON core.log_entries TO fnb_app;

CREATE TABLE core.action_results (
    scope_id     uuid NOT NULL,
    action_id    uuid NOT NULL,
    content_hash bytea NOT NULL,
    status       smallint,
    result       jsonb,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (scope_id, action_id)
);
SELECT core.isolate('core.action_results', 'scope_id');
GRANT SELECT, INSERT, UPDATE ON core.action_results TO fnb_app;

-- +goose Down
DROP SCHEMA core CASCADE;
