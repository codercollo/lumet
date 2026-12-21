-- name: CreateBuyer :one
INSERT INTO buyers (name)
VALUES ($1)
RETURNING *;

-- name: ListBuyerQuotes :many
SELECT p.id, p.title, p.status, p.flight_start, p.flight_end, p.slug, p.sent_at
FROM proposals p
WHERE p.buyer_id = $1
ORDER BY p.sent_at DESC NULLS LAST, p.created_at DESC;

-- name: GetBuyerQuoteByID :one
SELECT p.id, p.title, p.status, p.flight_start, p.flight_end, p.slug, p.sent_at
FROM proposals p
WHERE p.id = $1 AND p.buyer_id = $2;
