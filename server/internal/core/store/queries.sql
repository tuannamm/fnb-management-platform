-- name: AddLogEntry :exec
INSERT INTO core.log_entries (id, organization_id, actor_account_id, actor_role, scope, permission, event, object_type, object_id, result, reason, old_values, new_values, request_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);

-- name: ClaimAction :execrows
INSERT INTO core.action_results (scope_id, action_id, content_hash)
VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: FinishAction :exec
UPDATE core.action_results SET status = $3, record_id = $4 WHERE scope_id = $1 AND action_id = $2;

-- name: GetAction :one
SELECT content_hash, status, record_id FROM core.action_results WHERE scope_id = $1 AND action_id = $2;
