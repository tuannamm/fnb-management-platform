-- A business table as every module writes it. It exists only in tests.
CREATE SCHEMA sample;
GRANT USAGE ON SCHEMA sample TO fnb_app;

CREATE TABLE sample.notes (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL,
    unit_kind       text NOT NULL,
    unit_id         uuid NOT NULL,
    title           text NOT NULL,
    phone_enc       bytea,
    created_by      uuid NOT NULL,
    approved        boolean NOT NULL DEFAULT false,
    UNIQUE (organization_id, id)
);
CREATE INDEX notes_by_unit ON sample.notes (organization_id, unit_id);
SELECT core.isolate('sample.notes');
GRANT SELECT, INSERT, UPDATE, DELETE ON sample.notes TO fnb_app;

CREATE TABLE sample.comments (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL,
    note_id         uuid NOT NULL,
    FOREIGN KEY (organization_id, note_id) REFERENCES sample.notes (organization_id, id)
);
SELECT core.isolate('sample.comments');
GRANT SELECT, INSERT, UPDATE, DELETE ON sample.comments TO fnb_app
