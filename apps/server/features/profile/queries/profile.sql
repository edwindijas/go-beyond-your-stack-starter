-- name: GetProfileUser :one
SELECT id, first_name, last_name, username, email
FROM users
WHERE id = $1 AND is_active;

-- name: UpdateProfileUser :one
UPDATE users
SET first_name = $2, last_name = $3, username = $4
WHERE id = $1
RETURNING id, first_name, last_name, username, email;

-- name: ListProfileSkills :many
SELECT us.id, us.skill_id, us.skill_level, us.locked, us.created_at, us.updated_at,
       s.name AS skill_name, s.type AS skill_type
FROM user_skills us
JOIN skills s ON s.id = us.skill_id
WHERE us.user_id = $1
ORDER BY s.name, us.id;
