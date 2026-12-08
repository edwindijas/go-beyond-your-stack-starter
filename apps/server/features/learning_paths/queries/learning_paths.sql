-- name: CreateUserPath :one
WITH inserted AS (
    INSERT INTO user_path (user_id, skill_id)
    VALUES ($1, $2)
    RETURNING *
)
SELECT inserted.*, s.name AS skill_name, s.type AS skill_type
FROM inserted JOIN skills s ON s.id = inserted.skill_id;

-- name: GetUserPath :one
SELECT p.*, s.name AS skill_name, s.type AS skill_type, s.language_slug AS skill_language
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
-- Task fields are read from concept_tasks, never copied. They are NULL for a
-- row with no task.
SELECT t.*, c.name AS concept_name, c.description AS concept_description,
       c.level AS concept_level, c.category AS concept_category,
       ct.title AS task_title, ct.task_type AS task_type,
       ct.difficulty AS task_difficulty, ct.estimated_minutes AS task_estimated_minutes
FROM user_path_tasks t
JOIN user_path p ON p.id = t.path_id
JOIN programming_concepts c ON c.id = t.concept_id
LEFT JOIN concept_tasks ct ON ct.id = t.task_id
WHERE t.path_id = $1 AND p.user_id = $2
ORDER BY t.sequence, t.id;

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
    SET completed = $3,
        completed_at = CASE WHEN $3 THEN COALESCE(t.completed_at, now()) ELSE NULL END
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
    SET completed = TRUE,
        completed_at = COALESCE(t.completed_at, now())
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
-- Only programming languages: a path needs a language slug to build its tasks.
SELECT id, name, type FROM skills
WHERE can_tutor = TRUE AND language_slug IS NOT NULL AND language_slug <> ''
ORDER BY name, id;
-- name: CreateUserPathWithTasks :one
-- Creates a path and assigns every seeded task of the given concepts in one
-- statement, so a failure leaves no half-built path. sequence follows the
-- concepts' learning order (level, learning_order, id), then the task position.
-- A concept without a seeded task adds no row. Only task_id, concept_id and the
-- order are stored on the user row.
WITH new_path AS (
    INSERT INTO user_path (user_id, skill_id)
    VALUES (sqlc.arg(user_id), sqlc.arg(skill_id))
    RETURNING *
), picked AS (
    SELECT ct.id AS task_id, ct.concept_id,
           (row_number() OVER (ORDER BY c.level, c.learning_order, c.id, ct.position))::int AS seq
    FROM concept_tasks ct
    JOIN programming_concepts c ON c.id = ct.concept_id
    WHERE ct.concept_id = ANY(sqlc.arg(concept_ids)::bigint[])
), assigned AS (
    INSERT INTO user_path_tasks (path_id, concept_id, task_id, sequence)
    SELECT np.id, p.concept_id, p.task_id, p.seq
    FROM new_path np CROSS JOIN picked p
    RETURNING id
)
SELECT np.*, s.name AS skill_name, s.type AS skill_type,
       (SELECT COUNT(*) FROM assigned)::bigint AS task_count
FROM new_path np JOIN skills s ON s.id = np.skill_id;

-- name: LockUserSkillPath :exec
-- Serialises concurrent starts for one user and skill until the transaction ends.
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(user_id)::text || ':' || sqlc.arg(skill_id)::text, 0));

-- name: GetUserPathBySkill :one
-- The oldest path wins when legacy duplicates exist.
SELECT p.*, s.name AS skill_name, s.type AS skill_type
FROM user_path p JOIN skills s ON s.id = p.skill_id
WHERE p.user_id = $1 AND p.skill_id = $2
ORDER BY p.started_at, p.id
LIMIT 1;

-- name: ListUserPathTasksDetailed :many
-- Same as GetUserPathTasks plus completion time, task outcome and description,
-- and the concept's parent. Returns no rows when the path is not the user's.
SELECT t.*, c.name AS concept_name, c.description AS concept_description,
       c.level AS concept_level, c.category AS concept_category,
       c.parent_id AS concept_parent_id,
       ct.title AS task_title, ct.task_type AS task_type,
       ct.difficulty AS task_difficulty, ct.estimated_minutes AS task_estimated_minutes,
       ct.expected_outcome AS task_expected_outcome, ct.description AS task_description,
       ct.question AS task_question, ct.hints AS task_hints,
       ct.tags AS task_tags,
       (ct.answer->'languages')::jsonb AS task_languages,
       COALESCE(ct.answer->>'reference_language', '')::text AS task_reference_language,
       COALESCE(jsonb_array_length(ct.multiple_choice) > 0, FALSE)::boolean AS has_choice_question
FROM user_path_tasks t
JOIN user_path p ON p.id = t.path_id
JOIN programming_concepts c ON c.id = t.concept_id
LEFT JOIN concept_tasks ct ON ct.id = t.task_id
WHERE t.path_id = $1 AND p.user_id = $2
ORDER BY t.sequence, t.id;

-- name: CompleteUserPathTaskInPath :execrows
-- Marks the task completed and keeps an existing completed_at. Never writes
-- FALSE. Affects no row when the task is not in that path or the path is not
-- the user's.
UPDATE user_path_tasks AS t
SET completed = TRUE,
    completed_at = COALESCE(t.completed_at, now())
FROM user_path p
WHERE t.id = sqlc.arg(task_id) AND t.path_id = sqlc.arg(path_id)
  AND p.id = t.path_id AND p.user_id = sqlc.arg(user_id);

-- name: GetTaskQuizSource :one
-- The stored question data of one task of the user's path, with the path
-- skill's language. No row when the task, path or owner does not match.
-- multiple_choice and answer are NULL when the task has no definition.
SELECT ct.multiple_choice, ct.answer, t.completed, s.language_slug
FROM user_path_tasks t
JOIN user_path p ON p.id = t.path_id
JOIN skills s ON s.id = p.skill_id
LEFT JOIN concept_tasks ct ON ct.id = t.task_id
WHERE t.id = sqlc.arg(task_id) AND t.path_id = sqlc.arg(path_id)
  AND p.user_id = sqlc.arg(user_id);

-- name: ListSnippetsByPointers :many
-- Snippets for parallel arrays of (concept code, language) pointers.
SELECT c.code AS concept_code, c.name AS concept_name,
       sn.language, sn.code, sn.description
FROM (
    SELECT (sqlc.arg(concept_codes)::text[])[g.i] AS concept_code,
           (sqlc.arg(languages)::text[])[g.i]     AS language
    FROM generate_series(1, cardinality(sqlc.arg(concept_codes)::text[])) AS g(i)
) AS ptr
JOIN programming_concepts c ON c.code = ptr.concept_code
JOIN concept_snippets sn ON sn.concept_id = c.id AND sn.language = ptr.language;

-- name: SyncUserPathCompleted :exec
-- A path is completed when none of its tasks is incomplete.
UPDATE user_path AS p
SET completed = NOT EXISTS (
    SELECT 1 FROM user_path_tasks t WHERE t.path_id = p.id AND NOT t.completed
)
WHERE p.id = $1 AND p.user_id = $2;

-- name: ListUserPathStats :many
-- One row per path of the user, with task counts, the latest completion time and
-- the Next_Task (first incomplete task by sequence, then id). Paths without
-- tasks are included with zero counts and NULL times and ids.
WITH mine AS (
    SELECT id FROM user_path WHERE user_id = $1
), next_task AS (
    SELECT DISTINCT ON (t.path_id) t.path_id, t.id AS task_id
    FROM user_path_tasks t JOIN mine m ON m.id = t.path_id
    WHERE NOT t.completed
    ORDER BY t.path_id, t.sequence, t.id
), last_done AS (
    SELECT DISTINCT ON (t.path_id) t.path_id, t.completed_at
    FROM user_path_tasks t JOIN mine m ON m.id = t.path_id
    WHERE t.completed AND t.completed_at IS NOT NULL
    ORDER BY t.path_id, t.completed_at DESC
)
SELECT p.id, p.skill_id, p.started_at,
       s.name AS skill_name, s.type AS skill_type,
       COUNT(t.id)::bigint                            AS total_tasks,
       COUNT(t.id) FILTER (WHERE t.completed)::bigint AS completed_tasks,
       ld.completed_at                                AS last_completed_at,
       nt.task_id                                     AS next_task_id
FROM user_path p
JOIN skills s ON s.id = p.skill_id
LEFT JOIN user_path_tasks t ON t.path_id = p.id
LEFT JOIN next_task nt ON nt.path_id = p.id
LEFT JOIN last_done ld ON ld.path_id = p.id
WHERE p.user_id = $1
GROUP BY p.id, s.id, nt.task_id, ld.completed_at
ORDER BY p.started_at DESC, p.id DESC;

-- name: ListUserLearningDays :many
-- Distinct calendar days, in the given IANA time zone, on which the user
-- completed a task. Only completed_at counts, so creating or reopening a task
-- is never learning activity. Newest day first.
SELECT DISTINCT (t.completed_at AT TIME ZONE sqlc.arg(tz)::text)::date AS day
FROM user_path_tasks t
JOIN user_path p ON p.id = t.path_id
WHERE p.user_id = sqlc.arg(user_id) AND t.completed AND t.completed_at IS NOT NULL
ORDER BY day DESC;

-- name: CreateTaskSubmission :one
-- Stores a pending submission only when the task is in the path, belongs to
-- the concept and the path is the user's, so a non-owner gets no row. There is
-- no update or delete query: submissions are append-only.
INSERT INTO task_submissions (user_id, path_id, task_id, concept_id, language, code)
SELECT p.user_id, t.path_id, t.id, t.concept_id, sqlc.arg(language), sqlc.arg(code)
FROM user_path_tasks t
JOIN user_path p ON p.id = t.path_id
WHERE t.id = sqlc.arg(task_id) AND t.path_id = sqlc.arg(path_id)
  AND t.concept_id = sqlc.arg(concept_id) AND p.user_id = sqlc.arg(user_id)
RETURNING id, language, code, status, created_at;

-- name: GetLatestTaskSubmission :one
-- The newest submission of the user for the task. No row when there is none.
SELECT id, language, code, status, created_at
FROM task_submissions
WHERE task_id = sqlc.arg(task_id) AND path_id = sqlc.arg(path_id) AND user_id = sqlc.arg(user_id)
ORDER BY created_at DESC, id DESC
LIMIT 1;
