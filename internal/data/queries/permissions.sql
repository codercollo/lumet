-- name: GetPermissionsForUser :many
SELECT p.code
FROM permissions p
INNER JOIN users_permissions up ON p.id = up.permission_id
WHERE up.user_id = $1;

-- name: AddPermissionsForUser :exec
INSERT INTO users_permissions (user_id, permission_id)
SELECT $1, id FROM permissions WHERE code = ANY($2::text[])
ON CONFLICT DO NOTHING;
