-- name: EnqueueMatch :exec
INSERT INTO match_queue (listing_id) VALUES ($1)
ON CONFLICT (listing_id) DO UPDATE SET enqueued_at = now(), attempts = 0;

-- name: ClaimMatchQueue :many
-- Takes due jobs; concurrent workers skip each other's rows.
DELETE FROM match_queue WHERE listing_id IN (
    SELECT q.listing_id FROM match_queue q WHERE q.enqueued_at <= now()
    ORDER BY q.enqueued_at LIMIT @lim FOR UPDATE SKIP LOCKED
) RETURNING listing_id, attempts;

-- name: RetryMatch :exec
INSERT INTO match_queue (listing_id, enqueued_at, attempts) VALUES ($1, $2, $3)
ON CONFLICT (listing_id) DO NOTHING;

-- name: UpsertMatch :one
INSERT INTO matches (lost_id, found_id, score, breakdown, algorithm)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (lost_id, found_id) DO UPDATE
SET score = EXCLUDED.score, breakdown = EXCLUDED.breakdown, algorithm = EXCLUDED.algorithm, outdated = false
RETURNING id, (xmax = 0) AS inserted;

-- name: DeleteStaleMatches :exec
-- Suggestions that no longer pass the threshold and nobody has acted on.
DELETE FROM matches
WHERE (lost_id = @listing_id OR found_id = @listing_id)
  AND status = 'suggested' AND lost_feedback IS NULL AND found_feedback IS NULL
  AND NOT (id = ANY(@keep::uuid[]));

-- name: MarkOutdatedMatches :exec
-- Pairs that no longer pass but were acted on: kept for history only.
UPDATE matches SET outdated = true
WHERE (lost_id = @listing_id OR found_id = @listing_id) AND NOT outdated
  AND NOT (id = ANY(@keep::uuid[]));

-- name: GetMatch :one
SELECT * FROM matches WHERE id = $1;

-- name: ListMatchesForListings :many
SELECT * FROM matches
WHERE lost_id = ANY(@ids::uuid[]) OR found_id = ANY(@ids::uuid[])
ORDER BY score DESC, created_at DESC
LIMIT @lim;

-- name: SetLostFeedback :one
UPDATE matches SET lost_feedback = $2 WHERE id = $1 RETURNING *;

-- name: SetFoundFeedback :one
UPDATE matches SET found_feedback = $2 WHERE id = $1 RETURNING *;

-- name: CreateMatchReport :execrows
INSERT INTO match_reports (match_id, reporter_id, reason, comment, score)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (match_id, reporter_id) DO NOTHING;

-- name: GetMatchByPair :one
SELECT * FROM matches WHERE lost_id = $1 AND found_id = $2;

-- name: SetMatchStatus :execrows
-- Claims set confirmed (ownership verified) or rejected (claim rejected).
UPDATE matches SET status = $3, updated_at = now() WHERE lost_id = $1 AND found_id = $2;

-- name: MatchScoreBuckets :many
-- Precision per score band for tuning MATCH_WEIGHTS: how many suggestions
-- were confirmed by an approved claim and how many were reported as wrong.
SELECT (LEAST(score, 99) / 10 * 10)::int AS bucket,
       count(*)::int AS suggestions,
       count(*) FILTER (WHERE status = 'confirmed')::int AS confirmed,
       count(*) FILTER (WHERE lost_feedback = 'reported' OR found_feedback = 'reported')::int AS reported
FROM matches
GROUP BY 1 ORDER BY 1;

-- name: MatchReportReasons :many
SELECT reason, count(*)::int AS reports, COALESCE(avg(score), 0)::int AS avg_score
FROM match_reports GROUP BY reason ORDER BY count(*) DESC;

-- name: MatchQueueBacklog :one
-- Operator view: how far behind the matching worker is.
SELECT count(*)::int AS pending,
       count(*) FILTER (WHERE attempts > 0)::int AS retrying,
       coalesce(extract(epoch FROM now() - min(enqueued_at)), 0)::bigint AS oldest_seconds
FROM match_queue;
