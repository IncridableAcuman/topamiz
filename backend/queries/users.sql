-- name: CreateUser :one
-- Returns no row when the email is taken (no aborted transaction on conflict).
INSERT INTO users (email, password_hash, full_name, locale)
VALUES ($1, $2, $3, $4)
ON CONFLICT (email) DO NOTHING
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: UpdateUserLastLogin :exec
UPDATE users SET last_login_at = now() WHERE id = $1;

-- name: UpdateUserPassword :exec
UPDATE users SET password_hash = $2, password_changed_at = now() WHERE id = $1;

-- name: RehashUserPassword :exec
UPDATE users SET password_hash = $2 WHERE id = $1;

-- name: MarkEmailVerified :one
UPDATE users SET email_verified_at = COALESCE(email_verified_at, now()) WHERE id = $1
RETURNING *;

-- name: UpdateUserProfile :one
UPDATE users
SET full_name = $2,
    phone = sqlc.narg('phone'),
    phone_verified_at = CASE WHEN phone IS DISTINCT FROM sqlc.narg('phone') THEN NULL ELSE phone_verified_at END
WHERE id = $1
RETURNING *;

-- name: UpdateUserAvatar :one
UPDATE users SET avatar_key = sqlc.narg('avatar_key') WHERE id = $1
RETURNING *;

-- name: UpdateUserRole :one
UPDATE users SET role = $2 WHERE id = $1 RETURNING *;

-- name: UpdateUserStatus :one
UPDATE users SET status = $2 WHERE id = $1 RETURNING *;

-- name: SetUserRoleByEmail :one
UPDATE users SET role = $2 WHERE email = $1 RETURNING *;

-- name: ListUsers :many
SELECT * FROM users
WHERE (sqlc.narg('query')::text IS NULL OR email ILIKE '%' || sqlc.narg('query') || '%' OR full_name ILIKE '%' || sqlc.narg('query') || '%' OR id::text = sqlc.narg('query'))
  AND (sqlc.narg('role')::text IS NULL OR role = sqlc.narg('role'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
ORDER BY created_at DESC, id
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountUsers :one
SELECT count(*) FROM users
WHERE (sqlc.narg('query')::text IS NULL OR email ILIKE '%' || sqlc.narg('query') || '%' OR full_name ILIKE '%' || sqlc.narg('query') || '%' OR id::text = sqlc.narg('query'))
  AND (sqlc.narg('role')::text IS NULL OR role = sqlc.narg('role'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'));

-- name: SetUserLocale :one
UPDATE users SET locale = $2 WHERE id = $1
RETURNING *;

-- name: GetUsersByIDs :many
SELECT * FROM users WHERE id = ANY(@ids::uuid[]);

-- name: UserStats :one
SELECT
  count(*)::int                                                          AS total,
  count(*) FILTER (WHERE created_at > now() - interval '7 days')::int    AS new_7d,
  count(*) FILTER (WHERE status = 'suspended')::int                      AS suspended,
  count(*) FILTER (WHERE status = 'blocked')::int                        AS blocked,
  count(*) FILTER (WHERE role IN ('moderator', 'admin'))::int            AS staff
FROM users;
