-- name: CreateNotification :exec
INSERT INTO notifications (user_id, kind, data) VALUES ($1, $2, $3);

-- name: ListNotifications :many
SELECT * FROM notifications WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT @lim OFFSET @off;

-- name: CountUnreadNotifications :one
SELECT count(*)::int FROM notifications WHERE user_id = $1 AND read_at IS NULL;

-- name: MarkNotificationsRead :execrows
UPDATE notifications SET read_at = now()
WHERE user_id = @user_id AND read_at IS NULL AND (cardinality(@ids::uuid[]) = 0 OR id = ANY(@ids::uuid[]));

-- name: NotifyEvent :exec
-- Delivered to LISTENers only when the surrounding transaction commits.
SELECT pg_notify(@channel::text, @payload::text);
