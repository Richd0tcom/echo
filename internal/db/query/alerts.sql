-- name: CreateAlertConfig :one
INSERT INTO alert_configs (brand_id, threshold_drop, time_window_minutes, notification_channels)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetAlertConfig :one
SELECT * FROM alert_configs 
WHERE brand_id = $1 AND is_active = true
LIMIT 1;

-- name: UpdateAlertConfig :one
UPDATE alert_configs
SET threshold_drop = $2, 
    time_window_minutes = $3, 
    notification_channels = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: CreateAlert :one
INSERT INTO alerts (brand_id, alert_type, severity, message, score_before, score_after, mention_ids)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetBrandAlerts :many
SELECT * FROM alerts
WHERE brand_id = $1
  AND triggered_at >= $2
ORDER BY triggered_at DESC
LIMIT $3 OFFSET $4;

-- name: GetUnreadAlerts :many
SELECT * FROM alerts
WHERE brand_id = $1 AND is_read = false
ORDER BY triggered_at DESC;

-- name: MarkAlertRead :exec
UPDATE alerts SET is_read = true WHERE id = $1;