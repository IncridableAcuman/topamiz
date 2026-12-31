-- name: GetPlatformSetting :one
SELECT key, value, description, created_at, updated_at
FROM platform_settings
WHERE key = $1;

-- name: ListPlatformSettings :many
SELECT key, value, description, created_at, updated_at
FROM platform_settings
ORDER BY key;
