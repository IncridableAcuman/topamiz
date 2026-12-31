-- name: InsertAuditLog :exec
INSERT INTO audit_logs (actor_id, action, target_type, target_id, ip, user_agent, metadata)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListAuditLogsForTarget :many
SELECT * FROM audit_logs
WHERE target_type = $1 AND target_id = $2
ORDER BY created_at DESC
LIMIT $3;
