-- name: CreateBrief :one
INSERT INTO briefs (
  source, buyer_id, contact_name, contact_email, org_name,
  title, flight_start, flight_end, budget_kes, notes
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: CreateBriefTarget :one
INSERT INTO brief_targets (brief_id, operator_id, status)
VALUES ($1, $2, 'sent')
RETURNING *;

-- name: ListOperatorBriefs :many
SELECT b.id, b.source, b.contact_name, b.org_name, b.title,
       b.flight_start, b.flight_end, b.budget_kes, b.status AS brief_status,
       bt.status AS target_status, bt.proposal_id, bt.created_at
FROM brief_targets bt
JOIN briefs b ON b.id = bt.brief_id
WHERE bt.operator_id = $1
ORDER BY bt.created_at DESC;

-- name: CloseExpiredBriefs :exec
UPDATE briefs
SET status = 'expired'
WHERE status = 'open' AND expires_at <= NOW();
