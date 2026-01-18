-- name: CreateUser :one
INSERT INTO users (email, password_hash, full_name, company_name, phone, plan)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1 LIMIT 1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1 LIMIT 1;

-- name: UpdateUser :one
UPDATE users 
SET full_name = $2, company_name = $3, phone = $4, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateUserPlan :one
UPDATE users 
SET plan = $2, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeactivateUser :exec
UPDATE users SET is_active = false, updated_at = NOW() WHERE id = $1;