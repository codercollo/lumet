-- name: CreateToken :exec
INSERT INTO tokens (hash, user_id, expiry, scope)
VALUES ($1, $2, $3, $4);

-- name: GetUserForToken :one
SELECT u.id, u.operator_id, u.name, u.email, u.password_hash, u.activated, u.version, u.created_at
FROM users u
INNER JOIN tokens t ON u.id = t.user_id
WHERE t.hash = $1
  AND t.scope = $2
  AND t.expiry > now();

-- name: DeleteAllTokensForUser :exec
DELETE FROM tokens
WHERE scope = $1 AND user_id = $2;
