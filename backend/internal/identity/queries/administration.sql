-- name: ListManagementAdmins :many
SELECT id, email, display_name, status, version
FROM identity.admin_accounts
WHERE status <> 'anonymized' AND (sqlc.narg(after_id)::uuid IS NULL OR id > sqlc.narg(after_id))
ORDER BY id
LIMIT sqlc.arg(row_limit);

-- name: ListManagementPermissions :many
SELECT code, module, description, delegation_policy, status
FROM identity.permissions
WHERE sqlc.narg(after_code)::text IS NULL OR code > sqlc.narg(after_code)
ORDER BY code
LIMIT sqlc.arg(row_limit);
