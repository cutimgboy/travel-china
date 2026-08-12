-- name: ListActivePermissions :many
SELECT code, module, description, delegation_policy, status
FROM identity.permissions WHERE status='active' ORDER BY code;

-- name: ListAdminRoleGrants :many
SELECT r.id, r.code, r.kind, r.status, COALESCE(array_agg(rp.permission_code ORDER BY rp.permission_code) FILTER (WHERE rp.permission_code IS NOT NULL), '{}'::text[]) permissions
FROM identity.admin_role_assignments a
JOIN identity.roles r ON r.id=a.role_id
LEFT JOIN identity.role_permissions rp ON rp.role_id=r.id
WHERE a.admin_id=$1 GROUP BY r.id, r.code, r.kind, r.status ORDER BY r.code;
