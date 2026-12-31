
-- name: AnonymizeUser :one
-- Account deletion: the row stays (other people's records reference it),
-- its personal data does not. The password hash is not a valid PHC string,
-- so no password ever matches.
UPDATE users SET email = 'deleted-' || id::text || '@deleted.invalid', full_name = 'O''chirilgan foydalanuvchi',
    phone = NULL, phone_verified_at = NULL, avatar_key = NULL, password_hash = '!deleted', role = 'user',
    status = 'deleted', deleted_at = now()
WHERE id = $1 AND status <> 'deleted'
RETURNING *;
