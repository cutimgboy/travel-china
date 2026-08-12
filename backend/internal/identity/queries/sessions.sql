-- name: ListActiveAdminSessions :many
SELECT s.id, s.created_at, s.last_seen_at, s.idle_expires_at, s.absolute_expires_at
FROM identity.admin_sessions s
JOIN identity.admin_accounts a ON a.id=s.admin_id
WHERE s.admin_id=$1 AND a.status='active' AND s.issued_auth_version=a.auth_version
  AND s.revoked_at IS NULL AND s.idle_expires_at>$2 AND s.absolute_expires_at>$2
ORDER BY s.last_seen_at DESC, s.id;
