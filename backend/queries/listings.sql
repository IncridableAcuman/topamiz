-- name: CreateListing :one
INSERT INTO listings (owner_id, kind, title, description, category_id, region_id, place, occurred_on, color, brand, private_details, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: GetListing :one
SELECT * FROM listings WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateListing :one
UPDATE listings
SET title = $2, description = $3, category_id = $4, region_id = $5, place = $6,
    occurred_on = $7, color = $8, brand = $9, private_details = $10
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: CloseListing :one
UPDATE listings SET status = 'closed', close_reason = $2, closed_at = now()
WHERE id = $1 AND status = 'active' AND deleted_at IS NULL
RETURNING *;

-- name: ReopenListing :one
-- Reopens a closed listing or renews an expired one.
UPDATE listings SET status = 'active', close_reason = NULL, closed_at = NULL, expires_at = $2
WHERE id = $1 AND status IN ('active', 'closed') AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteListing :execrows
UPDATE listings SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL;

-- name: ListPublicListings :many
-- Active, unexpired listings for the public feed. `pattern` is an already
-- escaped ILIKE pattern.
SELECT * FROM listings
WHERE status = 'active' AND deleted_at IS NULL AND expires_at > now()
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind'))
  AND (sqlc.narg('category_id')::smallint IS NULL OR category_id = sqlc.narg('category_id'))
  AND (sqlc.narg('region_id')::smallint IS NULL OR region_id = sqlc.narg('region_id'))
  AND (sqlc.narg('pattern')::text IS NULL OR title ILIKE sqlc.narg('pattern') OR description ILIKE sqlc.narg('pattern')
       OR brand ILIKE sqlc.narg('pattern'))
ORDER BY created_at DESC, id DESC
LIMIT @lim OFFSET @off;

-- name: ListOwnerListings :many
SELECT * FROM listings
WHERE owner_id = $1 AND deleted_at IS NULL
ORDER BY created_at DESC, id DESC
LIMIT @lim OFFSET @off;

-- name: ListImagesForListings :many
SELECT * FROM listing_images WHERE listing_id = ANY(@ids::uuid[]) ORDER BY listing_id, position, created_at;

-- name: GetListingImage :one
SELECT * FROM listing_images WHERE id = $1;

-- name: CountListingImages :one
SELECT count(*)::int FROM listing_images WHERE listing_id = $1;

-- name: AddListingImage :one
INSERT INTO listing_images (listing_id, key_full, key_thumb, width, height, position)
VALUES ($1, $2, $3, $4, $5, (SELECT coalesce(max(position), -1) + 1 FROM listing_images WHERE listing_id = $1))
RETURNING *;

-- name: DeleteListingImage :one
DELETE FROM listing_images WHERE id = $1 AND listing_id = $2
RETURNING *;
