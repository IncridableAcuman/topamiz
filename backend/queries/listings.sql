-- name: CreateListing :one
-- The ID comes from the application: it is bound into the private details' ciphertext.
INSERT INTO listings (id, owner_id, kind, title, description, category_id, region_id, place, occurred_on, color, brand, private_details_enc, expires_at, search_text)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: GetListing :one
SELECT * FROM listings WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateListing :one
UPDATE listings
SET title = $2, description = $3, category_id = $4, region_id = $5, place = $6,
    occurred_on = $7, color = $8, brand = $9, private_details = '', private_details_enc = $10, search_text = $11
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
-- Active, unexpired listings for the public feed. `patterns` are escaped
-- ILIKE patterns over the folded search_text (every one must match);
-- `colors` are word regexes (any may match).
SELECT * FROM listings
WHERE status = 'active' AND deleted_at IS NULL AND expires_at > now()
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind'))
  AND (sqlc.narg('category_id')::smallint IS NULL OR category_id = sqlc.narg('category_id'))
  AND (sqlc.narg('region_id')::smallint IS NULL OR region_id = sqlc.narg('region_id'))
  AND (sqlc.narg('date_from')::date IS NULL OR occurred_on >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::date IS NULL OR occurred_on <= sqlc.narg('date_to'))
  AND search_text ILIKE ALL(@patterns::text[])
  AND (cardinality(@colors::text[]) = 0 OR search_text ~ ANY(@colors::text[]))
ORDER BY
  CASE WHEN @sort::text = 'relevance' THEN similarity(search_text, @query::text) END DESC NULLS LAST,
  CASE WHEN @sort::text = 'oldest' THEN created_at END ASC,
  CASE WHEN @sort::text = 'occurred' THEN occurred_on END DESC,
  created_at DESC, id DESC
LIMIT @lim OFFSET @off;

-- name: CountPublicListingsByRegion :many
-- Same filters as ListPublicListings, grouped for the map view.
SELECT region_id, count(*)::int AS n FROM listings
WHERE status = 'active' AND deleted_at IS NULL AND expires_at > now()
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind'))
  AND (sqlc.narg('category_id')::smallint IS NULL OR category_id = sqlc.narg('category_id'))
  AND (sqlc.narg('date_from')::date IS NULL OR occurred_on >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::date IS NULL OR occurred_on <= sqlc.narg('date_to'))
  AND search_text ILIKE ALL(@patterns::text[])
  AND (cardinality(@colors::text[]) = 0 OR search_text ~ ANY(@colors::text[]))
GROUP BY region_id;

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

-- name: ListListingsByIDs :many
SELECT * FROM listings WHERE id = ANY(@ids::uuid[]) AND deleted_at IS NULL;

-- name: ListOwnerListingIDs :many
SELECT id FROM listings WHERE owner_id = $1 AND deleted_at IS NULL;

-- name: GetListingForMatch :one
-- Public attributes only: private_details never reaches the matcher.
SELECT id, owner_id, kind, status, title, description, place, category_id, region_id, occurred_on, color, brand,
       expires_at, (deleted_at IS NULL)::boolean AS live
FROM listings WHERE id = $1;

-- name: ListMatchCandidates :many
-- Active listings of @kind in the given categories and date window.
SELECT id, owner_id, kind, status, title, description, place, category_id, region_id, occurred_on, color, brand,
       expires_at, true::boolean AS live
FROM listings
WHERE kind = @kind AND status = 'active' AND deleted_at IS NULL AND expires_at > now()
  AND id <> @exclude_id AND owner_id <> @exclude_owner
  AND category_id = ANY(@categories::smallint[])
  AND occurred_on BETWEEN @date_from AND @date_to
ORDER BY created_at DESC
LIMIT @lim;

-- name: ListListingsByIDsForStaff :many
-- Investigations: deleted listings included.
SELECT * FROM listings WHERE id = ANY(@ids::uuid[]);

-- name: FlagListing :exec
-- An automatic flag (no reporter), e.g. prohibited-item words.
INSERT INTO listing_reports (listing_id, reporter_id, reason, note)
VALUES (@listing_id, NULL, 'prohibited', @note)
ON CONFLICT (listing_id) WHERE reporter_id IS NULL DO NOTHING;

-- name: CreateListingReport :execrows
INSERT INTO listing_reports (listing_id, reporter_id, reason, note)
VALUES ($1, $2, $3, $4)
ON CONFLICT (listing_id, reporter_id) DO NOTHING;

-- name: ListReportedListings :many
-- Moderation queue: one row per listing with reports in the given status.
-- Priority weighs what the reports allege (scam and prohibited items first);
-- it orders the queue only: no number of reports hides a listing by itself.
SELECT listing_id, count(*)::int AS reports, array_agg(DISTINCT reason)::text[] AS reasons,
       min(created_at)::timestamptz AS first_at, max(created_at)::timestamptz AS last_at,
       sum(CASE WHEN reporter_id IS NULL THEN 1
                WHEN reason IN ('scam', 'prohibited') THEN 3
                WHEN reason IN ('fake', 'offensive') THEN 2
                ELSE 1 END)::int AS priority,
       bool_or(reporter_id IS NULL) AS auto_flagged
FROM listing_reports
WHERE status = @status
GROUP BY listing_id
ORDER BY priority DESC, min(created_at)
LIMIT @lim OFFSET @off;

-- name: ListReportsForListing :many
SELECT * FROM listing_reports WHERE listing_id = $1 ORDER BY created_at DESC;

-- name: ReviewListingReports :execrows
UPDATE listing_reports SET status = @status, reviewed_by = @reviewed_by, reviewed_at = now()
WHERE listing_id = @listing_id AND status = 'open';

-- name: RemoveListing :one
UPDATE listings
SET status = 'removed', close_reason = NULL, removed_reason = $2, removed_note = $3, removed_at = now(), removed_by = @removed_by
WHERE id = $1 AND status <> 'removed' AND deleted_at IS NULL
RETURNING *;

-- name: RestoreListing :one
UPDATE listings
SET status = 'active', removed_reason = NULL, removed_note = NULL, removed_at = NULL, removed_by = NULL, closed_at = NULL
WHERE id = $1 AND status = 'removed' AND deleted_at IS NULL
RETURNING *;

-- name: ListingStats :one
SELECT
  count(*) FILTER (WHERE status = 'active' AND kind = 'lost' AND expires_at > now())::int  AS active_lost,
  count(*) FILTER (WHERE status = 'active' AND kind = 'found' AND expires_at > now())::int AS active_found,
  count(*) FILTER (WHERE status = 'closed' AND close_reason = 'returned')::int             AS returned,
  count(*) FILTER (WHERE status = 'removed')::int                                          AS removed,
  count(*) FILTER (WHERE created_at > now() - interval '7 days')::int                      AS new_7d,
  (SELECT count(DISTINCT listing_id) FROM listing_reports WHERE listing_reports.status = 'open')::int AS reported
FROM listings WHERE deleted_at IS NULL;

-- name: ListingsWithPlainPrivate :many
-- Backfill: rows still holding plaintext private details.
SELECT id, private_details FROM listings WHERE private_details <> '' ORDER BY id LIMIT 200;

-- name: EncryptListingPrivate :execrows
-- Writes the ciphertext and empties the plaintext only if it did not change meanwhile.
UPDATE listings SET private_details_enc = @enc, private_details = ''
WHERE id = @id AND private_details = @plain;

-- name: ListingsSealedPrivate :many
-- Key rotation: encrypted private details after the given ID (keyset).
SELECT id, private_details_enc FROM listings
WHERE private_details_enc IS NOT NULL AND id > @after ORDER BY id LIMIT 500;

-- name: ResealListingPrivate :execrows
UPDATE listings SET private_details_enc = @new_enc WHERE id = @id AND private_details_enc = @old_enc;

-- name: DeleteListingsOfUser :execrows
-- Account deletion: the owner's listings disappear and their private
-- verification details are erased (claims keep their own copies of answers).
UPDATE listings SET deleted_at = now(), private_details = '', private_details_enc = NULL
WHERE owner_id = $1 AND deleted_at IS NULL;
