-- name: CreateProductKeyword :one
INSERT INTO product_keywords (user_id, keyword, location)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUserProductKeywords :many
SELECT * FROM product_keywords
WHERE user_id = $1 AND is_active = true
ORDER BY created_at DESC;

-- name: DeactivateProductKeyword :exec
UPDATE product_keywords SET is_active = false WHERE id = $1;

-- name: GetActiveProductKeywords :many
SELECT * FROM product_keywords WHERE is_active = true;

-- name: CreateProductMatch :one
INSERT INTO product_matches (product_keyword_id, mention_id)
VALUES ($1, $2)
RETURNING *;

-- name: GetProductMatches :many
SELECT 
    pm.*,
    m.content,
    m.source,
    m.url,
    m.posted_at,
    pk.keyword
FROM product_matches pm
JOIN mentions m ON pm.mention_id = m.id
JOIN product_keywords pk ON pm.product_keyword_id = pk.id
WHERE pk.user_id = $1
  AND pm.matched_at >= $2
ORDER BY pm.matched_at DESC
LIMIT $3 OFFSET $4;

-- name: MarkProductMatchRead :exec
UPDATE product_matches SET is_read = true WHERE id = $1;