-- name: CreateReservation :one
INSERT INTO reservations (
  operator_id, structure_id, proposal_id, kind, status,
  starts_on, ends_on, expires_at, client_name, price_kes, created_by
) VALUES (
  $1, $2, $3, $4, 'active', $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: ReleaseReservation :exec
UPDATE reservations
SET status = 'released'
WHERE id = $1 AND operator_id = $2;

-- name: ReleaseExpiredHolds :exec
UPDATE reservations
SET status = 'released'
WHERE kind = 'hold' AND status = 'active' AND expires_at IS NOT NULL AND expires_at <= NOW();
