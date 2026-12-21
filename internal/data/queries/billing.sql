-- name: GetSubscriptionByOperator :one
SELECT * FROM subscriptions WHERE operator_id = $1;

-- name: CreatePayment :one
INSERT INTO payments (
  operator_id, plan, amount_kes, phone, status, provider,
  reference, period_start, period_end
) VALUES (
  $1, $2, $3, $4, 'pending', $5, $6, $7, $8
)
RETURNING *;

-- name: RecordAuditLog :exec
INSERT INTO audit_log (operator_id, user_id, action, entity, entity_id, meta)
VALUES ($1, $2, $3, $4, $5, $6);
