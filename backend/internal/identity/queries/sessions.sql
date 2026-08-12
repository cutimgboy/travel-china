-- name: ListActiveAdminSessions :many
SELECT id, created_at, last_seen_at, idle_expires_at, absolute_expires_at
FROM identity.admin_sessions
WHERE admin_id=$1 AND revoked_at IS NULL AND idle_expires_at>$2 AND absolute_expires_at>$2
ORDER BY last_seen_at DESC, id;
