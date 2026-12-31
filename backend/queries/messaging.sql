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
INSERT INTO messages (conversation_id, sender_id, kind, body, client_id)
VALUES ($1, $2, $3, $4, $5)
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
