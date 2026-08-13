-- name: FindAdminLogin :one
SELECT a.id, a.display_name, a.status, a.auth_version, a.locked_until, c.password_hash
FROM identity.admin_accounts a
LEFT JOIN identity.admin_password_credentials c ON c.admin_id=a.id
WHERE a.email_normalized=$1;

-- name: FindAdminCredential :one
SELECT a.id, a.email_normalized, c.password_hash
FROM identity.admin_accounts a
JOIN identity.admin_password_credentials c ON c.admin_id=a.id
WHERE a.id=$1;
