-- name: ListExpiringHolds :many
SELECT * FROM reservations
WHERE operator_id = $1 AND kind = 'hold' AND status = 'active'
  AND expires_at IS NOT NULL AND expires_at <= NOW() + INTERVAL '24 hours'
ORDER BY expires_at ASC;

-- name: ListRenewalsDue :many
SELECT * FROM reservations
WHERE operator_id = $1 AND kind = 'booked' AND status = 'active'
  AND ends_on BETWEEN CURRENT_DATE AND (CURRENT_DATE + ($2 || ' days')::interval)::date
ORDER BY ends_on ASC;
