-- name: CreateSession :one
INSERT INTO sessions (user_id, user_agent, ip, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetSessionPrincipal :one
-- Used on every authenticated request: the session must be live and the user active.
SELECT s.id AS session_id, s.revoked_at, s.expires_at, u.id AS user_id, u.role, u.status
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.id = $1 AND s.user_id = $2;

-- name: TouchSession :exec
UPDATE sessions SET last_used_at = now(), ip = $2, user_agent = $3 WHERE id = $1;

-- name: ListActiveSessions :many
SELECT * FROM sessions
WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > now()
ORDER BY last_used_at DESC;

-- name: RevokeSession :execrows
UPDATE sessions SET revoked_at = now(), revoke_reason = $3
WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL;

-- name: RevokeUserSessions :execrows
-- Revokes every live session of a user, optionally keeping one (the caller's).
UPDATE sessions SET revoked_at = now(), revoke_reason = $2
WHERE user_id = $1 AND revoked_at IS NULL
  AND (sqlc.narg('keep_id')::uuid IS NULL OR id <> sqlc.narg('keep_id'));

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (session_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetRefreshToken :one
SELECT rt.id, rt.session_id, rt.expires_at, rt.used_at,
       s.user_id, s.revoked_at AS session_revoked_at, s.expires_at AS session_expires_at,
       u.role, u.status
FROM refresh_tokens rt
JOIN sessions s ON s.id = rt.session_id
JOIN users u ON u.id = s.user_id
WHERE rt.token_hash = $1;

-- name: MarkRefreshTokenUsed :execrows
UPDATE refresh_tokens SET used_at = now() WHERE id = $1 AND used_at IS NULL;

-- name: CreateOneTimeToken :one
INSERT INTO one_time_tokens (user_id, purpose, token_hash, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: InvalidateOneTimeTokens :exec
UPDATE one_time_tokens SET used_at = now()
WHERE user_id = $1 AND purpose = $2 AND used_at IS NULL;

-- name: ConsumeOneTimeToken :one
UPDATE one_time_tokens SET used_at = now()
WHERE token_hash = $1 AND purpose = $2 AND used_at IS NULL AND expires_at > now()
RETURNING user_id;

-- name: DeleteExpiredAuthData :exec
-- Housekeeping: drop rows that can no longer be used or replay-checked.
WITH t AS (
    DELETE FROM refresh_tokens WHERE expires_at < now() - interval '1 day'
), o AS (
    DELETE FROM one_time_tokens WHERE expires_at < now() - interval '1 day'
)
DELETE FROM sessions WHERE expires_at < now() - interval '30 days';
