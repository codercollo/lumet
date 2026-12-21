-- name: CountMatchingNetworkAvailability :one
SELECT
  COUNT(DISTINCT s.id)::int AS boards_count,
  COUNT(DISTINCT o.id)::int AS operators_count
FROM structures s
JOIN operators o ON o.id = s.operator_id
WHERE o.network_opt_in = TRUE
  AND o.active = TRUE
  AND s.discoverable = TRUE
  AND s.corridor_id = ANY($1::bigint[])
  AND NOT EXISTS (
    SELECT 1 FROM reservations r
    WHERE r.structure_id = s.id
      AND r.status = 'active'
      AND daterange(r.starts_on, r.ends_on, '[]') && daterange($2::date, $3::date, '[]')
  );

-- name: CreateCampaign :one
INSERT INTO campaigns (buyer_id, name)
VALUES ($1, $2)
RETURNING *;

-- name: ListBuyerCampaigns :many
SELECT * FROM campaigns
WHERE buyer_id = $1
ORDER BY created_at DESC;

-- name: AddQuoteToCampaign :exec
INSERT INTO campaign_quotes (campaign_id, proposal_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;
