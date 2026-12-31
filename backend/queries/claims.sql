-- name: ListListingQuestions :many
SELECT position, question FROM listing_questions WHERE listing_id = $1 ORDER BY position;

-- name: DeleteListingQuestions :exec
DELETE FROM listing_questions WHERE listing_id = $1;

-- name: InsertListingQuestion :exec
INSERT INTO listing_questions (listing_id, position, question) VALUES ($1, $2, $3);

-- name: CountListingQuestions :many
SELECT listing_id, count(*)::int AS n FROM listing_questions WHERE listing_id = ANY(@ids::uuid[]) GROUP BY listing_id;

-- name: CreateClaim :one
INSERT INTO claims (id, listing_id, claimant_id, finder_id, lost_listing_id, match_id, proof_enc, flags, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: InsertClaimAnswer :exec
INSERT INTO claim_answers (claim_id, position, round, question, answer_enc, answered_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetClaim :one
SELECT * FROM claims WHERE id = $1;

-- name: GetClaimForUpdate :one
SELECT * FROM claims WHERE id = $1 FOR UPDATE;

-- name: ListClaimAnswers :many
SELECT * FROM claim_answers WHERE claim_id = $1 ORDER BY position;

-- name: AnswerClaimQuestion :execrows
UPDATE claim_answers SET answer_enc = $3, answered_at = now()
WHERE claim_id = $1 AND position = $2 AND answer_enc IS NULL;

-- name: ListClaimsByListing :many
SELECT * FROM claims WHERE listing_id = $1 ORDER BY created_at DESC LIMIT 100;

-- name: ListClaimsByClaimant :many
SELECT * FROM claims WHERE claimant_id = $1 ORDER BY created_at DESC LIMIT 100;

-- name: ListClaimsByFinder :many
SELECT * FROM claims WHERE finder_id = $1 ORDER BY created_at DESC LIMIT 100;

-- name: ListFlaggedClaims :many
SELECT * FROM claims WHERE cardinality(flags) > 0 ORDER BY created_at DESC LIMIT 100;

-- name: SetClaimStatus :one
UPDATE claims
SET status = @status, decision_reason = sqlc.narg(decision_reason), decision_note = sqlc.narg(decision_note),
    decided_at = sqlc.narg(decided_at), expires_at = @expires_at, updated_at = now()
WHERE id = @id
RETURNING *;

-- name: OpenClaimsForListing :many
SELECT * FROM claims WHERE listing_id = $1 AND status IN ('pending', 'info_requested') FOR UPDATE;

-- name: DueClaims :many
SELECT * FROM claims WHERE status IN ('pending', 'info_requested') AND expires_at <= $1
ORDER BY expires_at LIMIT 200 FOR UPDATE SKIP LOCKED;

-- name: ClaimantHistory :one
-- Fraud signals for one claimant.
SELECT
    count(*) FILTER (WHERE created_at > @recent)::int                          AS recent_claims,
    count(*) FILTER (WHERE status = 'rejected' AND decided_at > @window)::int  AS recent_rejections,
    count(*) FILTER (WHERE listing_id = @listing_id)::int                      AS on_listing,
    count(*) FILTER (WHERE listing_id = @listing_id AND status = 'rejected')::int AS rejected_on_listing
FROM claims WHERE claimant_id = @claimant_id;

-- name: CountOpenClaimsOnListing :one
SELECT count(*)::int FROM claims WHERE listing_id = $1 AND status IN ('pending', 'info_requested');

-- name: HasApprovedClaim :one
SELECT EXISTS (SELECT 1 FROM claims WHERE listing_id = $1 AND status = 'approved');

-- name: ClaimCountsForListings :many
SELECT listing_id,
       count(*) FILTER (WHERE status IN ('pending', 'info_requested'))::int AS open,
       count(*)::int AS total
FROM claims WHERE listing_id = ANY(@ids::uuid[]) GROUP BY listing_id;

-- name: InsertClaimEvent :exec
INSERT INTO claim_events (claim_id, actor_id, actor_role, kind, data) VALUES ($1, $2, $3, $4, $5);

-- name: ListClaimEvents :many
SELECT * FROM claim_events WHERE claim_id = $1 ORDER BY id;

-- name: CreateDispute :one
INSERT INTO disputes (claim_id, opened_by, opener_role, reason, description)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetDispute :one
SELECT * FROM disputes WHERE id = $1;

-- name: GetDisputeForUpdate :one
SELECT * FROM disputes WHERE id = $1 FOR UPDATE;

-- name: ListDisputesForClaim :many
SELECT * FROM disputes WHERE claim_id = $1 ORDER BY created_at DESC;

-- name: ListDisputesForUser :many
SELECT d.* FROM disputes d JOIN claims c ON c.id = d.claim_id
WHERE c.claimant_id = $1 OR c.finder_id = $1
ORDER BY d.created_at DESC LIMIT 100;

-- name: ListDisputesByStatus :many
SELECT * FROM disputes
WHERE cardinality(@statuses::text[]) = 0 OR status = ANY(@statuses::text[])
ORDER BY created_at
LIMIT @lim OFFSET @off;

-- name: UpdateDispute :one
UPDATE disputes
SET status = @status, outcome = sqlc.narg(outcome), resolution = sqlc.narg(resolution),
    assignee_id = sqlc.narg(assignee_id), resolved_by = sqlc.narg(resolved_by),
    resolved_at = sqlc.narg(resolved_at), updated_at = now()
WHERE id = @id
RETURNING *;

-- name: ClaimStats :one
SELECT
  (SELECT count(*) FROM claims WHERE status IN ('pending', 'info_requested'))::int        AS open_claims,
  (SELECT count(*) FROM claims WHERE status = 'approved')::int                             AS approved,
  (SELECT count(*) FROM claims WHERE cardinality(flags) > 0 AND status IN ('pending', 'info_requested'))::int AS flagged,
  (SELECT count(*) FROM disputes WHERE status IN ('open', 'investigating'))::int           AS open_disputes;

-- name: ClaimHasDispute :one
SELECT EXISTS (SELECT 1 FROM disputes WHERE claim_id = $1)::bool;

-- name: CountOpenClaimsForUser :one
-- Account deletion is refused while the user takes part in an undecided
-- claim or an unresolved dispute.
SELECT (SELECT count(*) FROM claims c WHERE (c.claimant_id = @user_id OR c.finder_id = @user_id) AND c.status IN ('pending', 'info_requested'))
     + (SELECT count(*) FROM disputes d JOIN claims c ON c.id = d.claim_id
        WHERE (c.claimant_id = @user_id OR c.finder_id = @user_id) AND d.status IN ('open', 'investigating')) AS n;
