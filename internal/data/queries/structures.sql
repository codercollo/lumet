-- name: CreateStructure :one
INSERT INTO structures (
    operator_id, code, name, corridor_id, lat, lng, facing_deg,
    format, width_m, height_m, illuminated, list_rate_kes, state, notes
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
RETURNING id, operator_id, code, name, corridor_id, lat, lng, facing_deg,
          format, width_m, height_m, illuminated, list_rate_kes, state, notes,
          version, created_at, updated_at;

-- name: GetStructureByID :one
SELECT id, operator_id, code, name, corridor_id, lat, lng, facing_deg,
       format, width_m, height_m, illuminated, list_rate_kes, state, notes,
       version, created_at, updated_at
FROM structures
WHERE id = $1 AND operator_id = $2;

-- name: DeleteStructure :execrows
DELETE FROM structures
WHERE id = $1 AND operator_id = $2;

-- name: CountStructuresForOperator :one
SELECT COUNT(*) FROM structures WHERE operator_id = $1;

-- name: ListCorridors :many
SELECT id, name, city, slug FROM corridors ORDER BY name ASC;

-- name: CreateStructurePhoto :one
INSERT INTO structure_photos (structure_id, path, sort_order)
VALUES ($1, $2, $3)
RETURNING id, structure_id, path, sort_order, created_at;

-- name: ListStructurePhotos :many
SELECT id, structure_id, path, sort_order, created_at
FROM structure_photos
WHERE structure_id = $1
ORDER BY sort_order ASC, id ASC;

-- name: DeleteStructurePhoto :execrows
DELETE FROM structure_photos sp
USING structures s
WHERE sp.id = $1 AND sp.structure_id = $2 AND s.id = sp.structure_id AND s.operator_id = $3;
