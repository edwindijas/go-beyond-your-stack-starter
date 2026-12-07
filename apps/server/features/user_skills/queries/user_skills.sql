-- name: CreateUserSkill :one
WITH inserted AS (
    INSERT INTO user_skills (user_id, skill_id, skill_level)
    VALUES ($1, $2, $3)
    RETURNING *
)
SELECT inserted.*, s.name AS skill_name, s.type AS skill_type
FROM inserted JOIN skills s ON s.id = inserted.skill_id;

-- name: GetUserSkills :many
SELECT us.*, s.name AS skill_name, s.type AS skill_type
FROM user_skills us JOIN skills s ON s.id = us.skill_id
WHERE us.user_id = $1
ORDER BY s.name, us.id;

-- name: GetUserSkillByID :one
SELECT us.*, s.name AS skill_name, s.type AS skill_type
FROM user_skills us JOIN skills s ON s.id = us.skill_id
WHERE us.id = $1 AND us.user_id = $2;

-- name: UpdateUserSkillLevel :one
-- The lock check and the write are one statement, so a concurrent lock cannot be overwritten.
WITH updated AS (
    UPDATE user_skills AS u
    SET skill_level = $3
    WHERE u.id = $1 AND u.user_id = $2 AND NOT u.locked
    RETURNING *
)
SELECT updated.*, s.name AS skill_name, s.type AS skill_type
FROM updated JOIN skills s ON s.id = updated.skill_id;

-- name: DeleteUnlockedUserSkill :execrows
DELETE FROM user_skills WHERE id = $1 AND user_id = $2 AND NOT locked;

-- name: DeleteAllUserSkills :execrows
DELETE FROM user_skills WHERE user_id = $1;

-- name: CheckUserSkillExists :one
SELECT EXISTS (
    SELECT 1 FROM user_skills WHERE user_id = $1 AND skill_id = $2
);

-- name: ListAvailableSkills :many
SELECT s.id, s.name, s.type
FROM skills s
WHERE NOT EXISTS (
    SELECT 1 FROM user_skills us WHERE us.skill_id = s.id AND us.user_id = $1
)
ORDER BY s.name, s.id;
