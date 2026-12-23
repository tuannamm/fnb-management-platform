-- name: ListNotes :many
SELECT * FROM sample.notes
WHERE sqlc.arg(whole_organization)::boolean OR unit_id = ANY(sqlc.arg(units)::uuid[])
ORDER BY id;

-- name: GetNote :one
SELECT * FROM sample.notes WHERE id = $1;

-- name: AddNote :exec
INSERT INTO sample.notes (id, organization_id, unit_kind, unit_id, title, phone_enc, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: SetNoteTitle :exec
UPDATE sample.notes SET title = $2 WHERE id = $1;

-- name: ApproveNote :exec
UPDATE sample.notes SET approved = true WHERE id = $1;
