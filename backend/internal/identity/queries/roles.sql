-- name: ListManagementRoles :many
SELECT id, code, display_name, description, kind, status, protected, version
FROM identity.roles
WHERE sqlc.narg(after_id)::uuid IS NULL OR id > sqlc.narg(after_id)
ORDER BY id
LIMIT sqlc.arg(row_limit);

-- name: ListManagementRolePermissions :many
SELECT role_id, permission_code FROM identity.role_permissions ORDER BY role_id, permission_code;
