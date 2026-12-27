-- name: CreateUser :one
INSERT INTO users (email, password_hash, full_name)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1;

-- name: UpdateUserProfile :one
UPDATE users
SET full_name  = $2,
    avatar_url = $3
WHERE id = $1
RETURNING *;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2
WHERE id = $1;

-- name: MarkEmailVerified :exec
UPDATE users
SET email_verified_at = now()
WHERE id = $1 AND email_verified_at IS NULL;
