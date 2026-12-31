-- name: CreateConversation :exec
INSERT INTO conversations (claim_id, listing_id, owner_id, finder_id)
VALUES ($1, $2, $3, $4)
ON CONFLICT (claim_id) DO UPDATE SET status = 'open';

-- name: GetConversation :one
SELECT * FROM conversations WHERE id = $1;

-- name: GetConversationByClaim :one
SELECT * FROM conversations WHERE claim_id = $1;

-- name: GetConversationForUpdate :one
SELECT * FROM conversations WHERE id = $1 FOR UPDATE;

-- name: SetConversationStatus :exec
UPDATE conversations SET status = $2 WHERE claim_id = $1;

-- name: TouchConversation :exec
UPDATE conversations SET last_message_at = now() WHERE id = $1;

-- name: ListConversationsForUser :many
SELECT * FROM conversations
WHERE owner_id = @user_id OR finder_id = @user_id
ORDER BY last_message_at DESC, id
LIMIT @lim OFFSET @off;

-- name: MarkConversationRead :one
-- Read markers only move forward and never past the last message.
UPDATE conversations c
SET owner_read_id  = CASE WHEN c.owner_id  = @user_id THEN GREATEST(c.owner_read_id,  LEAST(@message_id::bigint, m.max_id)) ELSE c.owner_read_id END,
    finder_read_id = CASE WHEN c.finder_id = @user_id THEN GREATEST(c.finder_read_id, LEAST(@message_id::bigint, m.max_id)) ELSE c.finder_read_id END
FROM (SELECT COALESCE(max(id), 0)::bigint AS max_id FROM messages WHERE conversation_id = @id) m
WHERE c.id = @id
RETURNING c.*;

-- name: InsertMessage :one
INSERT INTO messages (conversation_id, sender_id, kind, body, client_id, contact_flag)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (conversation_id, sender_id, client_id) WHERE client_id IS NOT NULL DO NOTHING
RETURNING *;

-- name: GetMessageByClientID :one
SELECT * FROM messages WHERE conversation_id = $1 AND sender_id = $2 AND client_id = $3;

-- name: GetMessage :one
SELECT * FROM messages WHERE id = $1;

-- name: ListMessagesBefore :many
-- Newest first; the service reverses the page.
SELECT * FROM messages
WHERE conversation_id = @conversation_id AND (@before::bigint = 0 OR id < @before::bigint)
ORDER BY id DESC
LIMIT @lim;

-- name: ListMessagesAfter :many
SELECT * FROM messages
WHERE conversation_id = @conversation_id AND id > @after::bigint
ORDER BY id
LIMIT @lim;

-- name: LastMessages :many
SELECT DISTINCT ON (conversation_id) * FROM messages
WHERE conversation_id = ANY(@ids::uuid[])
ORDER BY conversation_id, id DESC;

-- name: UnreadByConversation :many
-- Unread = the other party's text messages after the read marker.
SELECT c.id, count(m.id)::int AS unread
FROM conversations c
JOIN messages m ON m.conversation_id = c.id
 AND m.id > CASE WHEN c.owner_id = @user_id THEN c.owner_read_id ELSE c.finder_read_id END
 AND m.kind = 'text' AND m.sender_id IS DISTINCT FROM @user_id
WHERE c.id = ANY(@ids::uuid[])
GROUP BY c.id;

-- name: CountUnreadMessages :one
SELECT count(*)::int
FROM conversations c
JOIN messages m ON m.conversation_id = c.id
 AND m.id > CASE WHEN c.owner_id = @user_id THEN c.owner_read_id ELSE c.finder_read_id END
 AND m.kind = 'text' AND m.sender_id IS DISTINCT FROM @user_id
WHERE c.owner_id = @user_id OR c.finder_id = @user_id;

-- name: CountUnreadInConversation :one
SELECT count(*)::int
FROM conversations c
JOIN messages m ON m.conversation_id = c.id
 AND m.id > CASE WHEN c.owner_id = @user_id THEN c.owner_read_id ELSE c.finder_read_id END
 AND m.kind = 'text' AND m.sender_id IS DISTINCT FROM @user_id
WHERE c.id = @id;

-- name: FlagMessage :exec
-- An automatic flag (no reporter) for the moderation queue.
INSERT INTO message_reports (message_id, reporter_id, reason, note)
VALUES (@message_id, NULL, 'contact_detected', @note)
ON CONFLICT (message_id) WHERE reporter_id IS NULL DO NOTHING;

-- name: CreateMessageReport :execrows
INSERT INTO message_reports (message_id, reporter_id, reason, note)
VALUES ($1, $2, $3, $4)
ON CONFLICT (message_id, reporter_id) DO NOTHING;

-- name: GetHandoverByClaim :one
SELECT * FROM handovers WHERE claim_id = $1;

-- name: GetHandoverByClaimForUpdate :one
SELECT * FROM handovers WHERE claim_id = $1 FOR UPDATE;

-- name: CreateHandover :one
INSERT INTO handovers (claim_id, owner_id, finder_id)
VALUES ($1, $2, $3)
ON CONFLICT (claim_id) DO NOTHING
RETURNING *;

-- name: SetHandoverCode :one
UPDATE handovers
SET status = 'pending', code_enc = $2, code_expires_at = $3, failed_attempts = 0, cancelled_at = NULL
WHERE id = $1
RETURNING *;

-- name: HandoverFailedAttempt :one
UPDATE handovers SET failed_attempts = failed_attempts + 1 WHERE id = $1 RETURNING *;

-- name: SetHandoverHandedOver :one
UPDATE handovers SET status = 'handed_over', handed_over_at = now(), code_enc = NULL WHERE id = $1 RETURNING *;

-- name: SetHandoverCompleted :one
UPDATE handovers SET status = 'completed', completed_at = now() WHERE id = $1 RETURNING *;

-- name: SetHandoverCancelled :one
UPDATE handovers SET status = 'cancelled', cancelled_at = now(), code_enc = NULL WHERE id = $1 RETURNING *;

-- name: ListMessageReports :many
SELECT r.*, m.conversation_id, m.sender_id, m.body, m.kind AS message_kind, m.created_at AS message_at
FROM message_reports r JOIN messages m ON m.id = r.message_id
WHERE r.status = @status
ORDER BY r.created_at
LIMIT @lim OFFSET @off;

-- name: GetMessageReport :one
SELECT * FROM message_reports WHERE id = $1;

-- name: ReviewMessageReports :execrows
-- Reviews every open report on the same message at once.
UPDATE message_reports SET status = @status, reviewed_by = @reviewed_by, reviewed_at = now()
WHERE message_id = @message_id AND status = 'open';

-- name: MessagesAround :many
-- Ten messages before the reported one, the message itself and five after.
SELECT * FROM (
  (SELECT * FROM messages m1 WHERE m1.conversation_id = @conversation_id AND m1.id <= @message_id ORDER BY m1.id DESC LIMIT 11)
  UNION ALL
  (SELECT * FROM messages m2 WHERE m2.conversation_id = @conversation_id AND m2.id > @message_id ORDER BY m2.id LIMIT 5)
) w ORDER BY id;

-- name: ListAllMessages :many
SELECT * FROM messages WHERE conversation_id = $1 ORDER BY id LIMIT 500;

-- name: ListStalledHandovers :many
SELECT * FROM handovers WHERE status = 'handed_over' AND handed_over_at < @before::timestamptz ORDER BY handed_over_at LIMIT 100;

-- name: HandoversToRemind :many
SELECT * FROM handovers
WHERE status = 'handed_over' AND reminded_at IS NULL AND handed_over_at < @before::timestamptz
ORDER BY handed_over_at LIMIT 200
FOR UPDATE SKIP LOCKED;

-- name: SetHandoverReminded :exec
UPDATE handovers SET reminded_at = now() WHERE id = $1;

-- name: MessagingStats :one
SELECT
  (SELECT count(*) FROM conversations)::int                                                     AS conversations,
  (SELECT count(*) FROM messages WHERE kind = 'text' AND created_at > now() - interval '7 days')::int AS messages_7d,
  (SELECT count(DISTINCT message_id) FROM message_reports WHERE status = 'open')::int           AS open_reports,
  (SELECT count(*) FROM handovers WHERE status = 'completed')::int                              AS handovers_completed,
  (SELECT count(*) FROM handovers WHERE status = 'handed_over' AND handed_over_at < now() - interval '48 hours')::int AS handovers_stalled;

-- name: CountActiveHandoversForUser :one
SELECT count(*) FROM handovers WHERE (owner_id = $1 OR finder_id = $1) AND status IN ('pending', 'handed_over');
