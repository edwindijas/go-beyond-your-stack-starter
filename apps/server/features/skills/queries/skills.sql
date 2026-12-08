-- name: CreateSkill :one
INSERT INTO skills (name, parent_id) VALUES ($1, $2) RETURNING *;

-- name: GetSkill :one
SELECT * FROM skills WHERE id = $1;

-- name: ListRootSkills :many
SELECT * FROM skills WHERE parent_id IS NULL ORDER BY name;

-- name: ListAllSkills :many
SELECT * FROM skills ORDER BY name, id;

-- name: ListChildSkills :many
SELECT * FROM skills WHERE parent_id = $1 ORDER BY name;

-- name: UpdateSkill :one
UPDATE skills SET name = $2, parent_id = $3 WHERE id = $1 RETURNING *;

-- name: DeleteSkill :execrows
DELETE FROM skills WHERE id = $1;

-- name: GetSkillByName :one
SELECT * FROM skills WHERE name = $1;

-- name: CreateSkillIfNotExists :one
INSERT INTO skills (name, parent_id) VALUES ($1, $2)
ON CONFLICT (name) DO NOTHING
RETURNING *;

-- name: SeedSkillIfNotExists :one
INSERT INTO skills (name, parent_id, type, can_tutor, language_slug) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (name) DO NOTHING
RETURNING *;

-- name: UpdateSkillAttributesByName :one
UPDATE skills SET type = $2, can_tutor = $3, language_slug = $4 WHERE name = $1 RETURNING *;
