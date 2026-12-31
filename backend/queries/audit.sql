-- name: InsertAuditLog :exec
INSERT INTO audit_logs (actor_id, action, target_type, target_id, ip, user_agent, metadata)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListAuditLogsForTarget :many
SELECT * FROM audit_logs
WHERE target_type = $1 AND target_id = $2
ORDER BY created_at DESC
LIMIT $3;

-- name: ListAuditLogs :many
SELECT * FROM audit_logs
WHERE (sqlc.narg('action')::text IS NULL OR action LIKE sqlc.narg('action') || '%')
  AND (sqlc.narg('actor_id')::uuid IS NULL OR actor_id = sqlc.narg('actor_id'))
  AND (sqlc.narg('target_type')::text IS NULL OR target_type = sqlc.narg('target_type'))
  AND (sqlc.narg('target_id')::text IS NULL OR target_id = sqlc.narg('target_id'))
  AND (sqlc.narg('before_id')::bigint IS NULL OR id < sqlc.narg('before_id'))
ORDER BY id DESC
LIMIT sqlc.arg('lim');
