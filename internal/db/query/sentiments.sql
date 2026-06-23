-- name: CreateSentiment :one
INSERT INTO sentiments (mention_id, score, emotions, is_sarcastic, confidence)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetSentimentByMention :one
SELECT * FROM sentiments WHERE mention_id = $1 LIMIT 1;

-- name: GetBrandSentiments :many
SELECT s.* FROM sentiments s
JOIN mentions m ON s.mention_id = m.id
WHERE m.brand_id = $1
  AND s.analyzed_at >= $2
  AND s.analyzed_at <= $3
ORDER BY s.analyzed_at DESC
LIMIT $4 OFFSET $5;

-- name: GetAverageSentiment :one
SELECT 
    AVG(s.score) as avg_score,
    COUNT(*) as total_count,
    COUNT(*) FILTER (WHERE s.score >= 60) as positive_count,
    COUNT(*) FILTER (WHERE s.score >= 40 AND s.score < 60) as neutral_count,
    COUNT(*) FILTER (WHERE s.score < 40) as negative_count
FROM sentiments s
JOIN mentions m ON s.mention_id = m.id
WHERE m.brand_id = $1
  AND s.analyzed_at >= $2
  AND s.analyzed_at <= $3;

-- name: CreateSentimentsMany :copyfrom
INSERT INTO sentiments (id, mention_id, score, emotions, is_sarcastic, confidence)
VALUES ($1, $2, $3, $4, $5, $6);