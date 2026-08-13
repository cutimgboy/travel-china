-- name: CountActiveAdminsWithoutCredentials :one
SELECT count(*) FROM identity.admin_accounts a
LEFT JOIN identity.admin_password_credentials c ON c.admin_id = a.id
WHERE a.status = 'active' AND c.admin_id IS NULL;

-- name: CountOrphanAdminSessions :one
SELECT count(*) FROM identity.admin_sessions s
LEFT JOIN identity.admin_accounts a ON a.id = s.admin_id
WHERE a.id IS NULL;
