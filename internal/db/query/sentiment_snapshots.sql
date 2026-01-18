-- name: CreateSentimentSnapshot :one
INSERT INTO sentiment_snapshots 
    (brand_id, avg_score, mention_count, positive_count, neutral_count, negative_count, top_keywords, snapshot_time)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetLatestSnapshot :one
SELECT * FROM sentiment_snapshots
WHERE brand_id = $1
ORDER BY snapshot_time DESC
LIMIT 1;

-- name: GetSnapshotsTimeline :many
SELECT * FROM sentiment_snapshots
WHERE brand_id = $1
  AND snapshot_time >= $2
  AND snapshot_time <= $3
ORDER BY snapshot_time ASC;