-- name: CreateOperator :one
INSERT INTO operators (name, slug, brand_color, plan, structure_limit)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, slug, logo_path, brand_color, plan, structure_limit, active, created_at;

-- name: GetOperatorByID :one
SELECT id, name, slug, logo_path, brand_color, plan, structure_limit, active, created_at
FROM operators
WHERE id = $1;

-- name: UpdateOperator :one
UPDATE operators
SET name = COALESCE(sqlc.narg('name'), name),
    brand_color = COALESCE(sqlc.narg('brand_color'), brand_color),
    logo_path = COALESCE(sqlc.narg('logo_path'), logo_path)
WHERE id = $1
RETURNING id, name, slug, logo_path, brand_color, plan, structure_limit, active, created_at;

-- name: CreateUser :one
INSERT INTO users (operator_id, name, email, password_hash, activated)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, operator_id, name, email, activated, version, created_at;

-- name: GetUserByEmail :one
SELECT id, operator_id, name, email, password_hash, activated, version, created_at
FROM users
WHERE email = $1;

-- name: GetUserByID :one
SELECT id, operator_id, name, email, password_hash, activated, version, created_at
FROM users
WHERE id = $1;

-- name: ActivateUser :one
UPDATE users
SET activated = true, version = version + 1
WHERE id = $1 AND version = $2
RETURNING id, operator_id, name, email, activated, version, created_at;

-- name: ListOperatorUsers :many
SELECT id, operator_id, name, email, activated, version, created_at
FROM users
WHERE operator_id = $1
ORDER BY created_at ASC;
