-- name: CreateAppeal :one
INSERT INTO listing_appeals (listing_id, owner_id, removed_at, reason, evidence)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (listing_id, removed_at) DO NOTHING
RETURNING *;

-- name: GetAppeal :one
SELECT * FROM listing_appeals WHERE id = $1;

-- name: GetAppealForUpdate :one
SELECT * FROM listing_appeals WHERE id = $1 FOR UPDATE;

-- name: LatestAppealForListing :one
SELECT * FROM listing_appeals WHERE listing_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: ListAppeals :many
SELECT * FROM listing_appeals WHERE status = @status
ORDER BY created_at LIMIT @lim OFFSET @off;

-- name: ResolveAppeal :one
UPDATE listing_appeals SET status = @status, resolution = @resolution, reviewed_by = @reviewed_by, reviewed_at = now()
WHERE id = @id AND status = 'open'
RETURNING *;

-- name: CountOpenAppeals :one
SELECT count(*)::int FROM listing_appeals WHERE status = 'open';
