-- name: CreateUser :one
INSERT INTO users (first_name, last_name, username, email, password_hash)
VALUES ($1, $2, $3, lower(sqlc.arg(email)::text), $4) RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE lower(email) = lower(sqlc.arg(email)::text);

-- name: GetUserByUsername :one
SELECT * FROM users WHERE lower(username) = lower(sqlc.arg(username)::text);

-- name: UpdateUser :one
UPDATE users SET first_name = $2, last_name = $3, username = $4
WHERE id = $1 RETURNING *;

-- name: UpdateUserPassword :execrows
UPDATE users SET password_hash = $2 WHERE id = $1;

-- name: UpdateLastLogin :execrows
UPDATE users SET last_login_at = $2 WHERE id = $1;

-- name: DeactivateUser :execrows
UPDATE users SET is_active = false WHERE id = $1;
