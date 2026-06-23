-- name: CreateBrand :one
INSERT INTO brands (user_id, name, keywords)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetBrandByID :one
SELECT * FROM brands WHERE id = $1 LIMIT 1;

-- name: GetUserBrands :many
SELECT * FROM brands 
WHERE user_id = $1 AND is_active = true
ORDER BY created_at DESC;

-- name: UpdateBrandKeywords :one
UPDATE brands 
SET keywords = $2, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeactivateBrand :exec
UPDATE brands SET is_active = false, updated_at = NOW() WHERE id = $1;
