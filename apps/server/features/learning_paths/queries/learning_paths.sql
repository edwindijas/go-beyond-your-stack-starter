-- name: CreateUserPath :one
WITH inserted AS (
    INSERT INTO user_path (user_id, skill_id)
    VALUES ($1, $2)
    RETURNING *
)
SELECT inserted.*, s.name AS skill_name, s.type AS skill_type
FROM inserted JOIN skills s ON s.id = inserted.skill_id;

-- name: GetUserPath :one
SELECT p.*, s.name AS skill_name, s.type AS skill_type
FROM user_path p JOIN skills s ON s.id = p.skill_id
WHERE p.id = $1 AND p.user_id = $2;

-- name: GetUserPathsByUser :many
SELECT p.*, s.name AS skill_name, s.type AS skill_type
FROM user_path p JOIN skills s ON s.id = p.skill_id
WHERE p.user_id = $1
ORDER BY p.started_at DESC, p.id DESC;

-- name: UpdateUserPath :one
-- A path can only be marked completed while it has no incomplete task. The check and
-- the write are one statement, so a concurrent task change cannot slip between them.
WITH updated AS (
    UPDATE user_path AS p
    SET completed = $3
    WHERE p.id = $1 AND p.user_id = $2
      AND ($3 = FALSE OR NOT EXISTS (
          SELECT 1 FROM user_path_tasks t WHERE t.path_id = p.id AND NOT t.completed
      ))
    RETURNING *
)
SELECT updated.*, s.name AS skill_name, s.type AS skill_type
FROM updated JOIN skills s ON s.id = updated.skill_id;

-- name: DeleteUserPath :execrows
DELETE FROM user_path WHERE id = $1 AND user_id = $2;

-- name: CreateUserPathTask :one
-- Inserts only when the path belongs to the user, so a non-owner gets no row.
WITH inserted AS (
    INSERT INTO user_path_tasks (path_id, concept_id)
    SELECT p.id, sqlc.arg(concept_id)
    FROM user_path p
    WHERE p.id = sqlc.arg(path_id) AND p.user_id = sqlc.arg(user_id)
    RETURNING *
)
SELECT inserted.*, c.name AS concept_name, c.description AS concept_description,
       c.level AS concept_level, c.category AS concept_category
FROM inserted JOIN programming_concepts c ON c.id = inserted.concept_id;

-- name: GetUserPathTasks :many
SELECT t.*, c.name AS concept_name, c.description AS concept_description,
       c.level AS concept_level, c.category AS concept_category
FROM user_path_tasks t
JOIN user_path p ON p.id = t.path_id
JOIN programming_concepts c ON c.id = t.concept_id
WHERE t.path_id = $1 AND p.user_id = $2
ORDER BY t.id;

-- name: GetUserPathTask :one
SELECT t.*, c.name AS concept_name, c.description AS concept_description,
       c.level AS concept_level, c.category AS concept_category
FROM user_path_tasks t
JOIN user_path p ON p.id = t.path_id
JOIN programming_concepts c ON c.id = t.concept_id
WHERE t.id = $1 AND p.user_id = $2;

-- name: UpdateUserPathTask :one
WITH updated AS (
    UPDATE user_path_tasks AS t
    SET completed = $3
    FROM user_path p
    WHERE t.id = $1 AND p.id = t.path_id AND p.user_id = $2
    RETURNING t.*
)
SELECT updated.*, c.name AS concept_name, c.description AS concept_description,
       c.level AS concept_level, c.category AS concept_category
FROM updated JOIN programming_concepts c ON c.id = updated.concept_id;

-- name: CompleteUserPathTask :one
WITH updated AS (
    UPDATE user_path_tasks AS t
    SET completed = TRUE
    FROM user_path p
    WHERE t.id = $1 AND p.id = t.path_id AND p.user_id = $2
    RETURNING t.*
)
SELECT updated.*, c.name AS concept_name, c.description AS concept_description,
       c.level AS concept_level, c.category AS concept_category
FROM updated JOIN programming_concepts c ON c.id = updated.concept_id;

-- name: DeleteUserPathTask :execrows
DELETE FROM user_path_tasks t
USING user_path p
WHERE t.id = $1 AND p.id = t.path_id AND p.user_id = $2;

-- name: GetUserPathProgress :one
-- Returns no row when the path does not belong to the user.
SELECT
    COUNT(t.id)::bigint                                  AS total_tasks,
    COUNT(t.id) FILTER (WHERE t.completed)::bigint       AS completed_tasks,
    COUNT(t.id) FILTER (WHERE NOT t.completed)::bigint   AS remaining_tasks
FROM user_path p
LEFT JOIN user_path_tasks t ON t.path_id = p.id
WHERE p.id = $1 AND p.user_id = $2
GROUP BY p.id;

-- name: ListTutorableSkills :many
SELECT id, name, type FROM skills WHERE can_tutor = TRUE ORDER BY name, id;
