-- name: CreateUserSkill :one
WITH inserted AS (
    INSERT INTO user_skills (user_id, skill_id, proficiency_level, years_of_experience)
    VALUES ($1, $2, $3, $4)
    RETURNING *
)
SELECT inserted.*, s.name AS skill_name
FROM inserted JOIN skills s ON s.id = inserted.skill_id;

-- name: GetUserSkills :many
SELECT us.*, s.name AS skill_name
FROM user_skills us JOIN skills s ON s.id = us.skill_id
WHERE us.user_id = $1
ORDER BY s.name, us.id;

-- name: GetUserSkillByID :one
SELECT us.*, s.name AS skill_name
FROM user_skills us JOIN skills s ON s.id = us.skill_id
WHERE us.id = $1 AND us.user_id = $2;

-- name: UpdateUserSkill :one
WITH updated AS (
    UPDATE user_skills AS u
    SET proficiency_level = $3, years_of_experience = $4
    WHERE u.id = $1 AND u.user_id = $2
    RETURNING *
)
SELECT updated.*, s.name AS skill_name
FROM updated JOIN skills s ON s.id = updated.skill_id;

-- name: DeleteUserSkill :execrows
DELETE FROM user_skills WHERE id = $1 AND user_id = $2;

-- name: DeleteAllUserSkills :execrows
DELETE FROM user_skills WHERE user_id = $1;

-- name: CheckUserSkillExists :one
SELECT EXISTS (
    SELECT 1 FROM user_skills WHERE user_id = $1 AND skill_id = $2
);
