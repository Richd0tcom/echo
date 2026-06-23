-- name: CreateMention :one
INSERT INTO mentions (brand_id, source, source_id, author, content, url, engagement_score, posted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (source, source_id) DO NOTHING
RETURNING *;

-- name: GetMentionsByBrand :many
SELECT * FROM mentions
WHERE brand_id = $1 
  AND collected_at >= $2 
  AND collected_at <= $3
ORDER BY collected_at DESC
LIMIT $4 OFFSET $5;

-- name: GetMentionByID :one
SELECT * FROM mentions WHERE id = $1 LIMIT 1;

-- name: CountMentionsByBrand :one
SELECT COUNT(*) FROM mentions
WHERE brand_id = $1 
  AND collected_at >= $2 
  AND collected_at <= $3;

-- name: CreateMentionsMany :copyfrom
INSERT INTO mentions (id, brand_id, source, source_id, author, content, url, engagement_score, posted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);