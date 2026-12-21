-- name: CreateProposal :one
INSERT INTO proposals (
  operator_id, created_by, client_name, client_email, title,
  hold_hours, flight_start, flight_end, notes
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;

-- name: GetProposalBySlug :one
SELECT * FROM proposals WHERE slug = $1;

-- name: UpdateProposalStatus :one
UPDATE proposals
SET status = $2,
    closed_at = CASE WHEN $2 IN ('won', 'lost', 'cancelled') THEN NOW() ELSE closed_at END,
    link_expires_at = CASE WHEN $2 = 'won' THEN (flight_end + INTERVAL '90 days')::timestamptz ELSE link_expires_at END
WHERE id = $1 AND operator_id = $3
RETURNING *;
