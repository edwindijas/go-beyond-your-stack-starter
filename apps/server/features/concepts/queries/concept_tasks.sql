-- Set-based queries used by the catalogue seeder for task.json files
-- (features/concepts/seeds). Same conventions as seed.sql.

-- name: UpsertConceptTasks :many
-- One row per task, keyed by code. Only inserted or changed rows are returned
-- (inserted = false means updated). The id of an existing task never changes,
-- so user_path_tasks.task_id stays valid across repeated seeding. JSON columns
-- arrive as text and are cast to jsonb.
WITH input AS (
    SELECT (@codes::text[])[g.i] AS code, (@concept_ids::bigint[])[g.i] AS concept_id,
           (@positions::int[])[g.i] AS position, (@titles::text[])[g.i] AS title,
           (@task_types::text[])[g.i] AS task_type, (@optionals::boolean[])[g.i] AS optional,
           (@difficulties::text[])[g.i] AS difficulty, (@estimated_minutes::int[])[g.i] AS estimated_minutes,
           (@descriptions::text[])[g.i] AS description, (@questions::text[])[g.i] AS question,
           (@expected_outcomes::text[])[g.i] AS expected_outcome, ((@hints::text[])[g.i])::jsonb AS hints,
           ((@tags::text[])[g.i])::jsonb AS tags, ((@answers::text[])[g.i])::jsonb AS answer,
           ((@multiple_choices::text[])[g.i])::jsonb AS multiple_choice
    FROM generate_series(1, cardinality(@codes::text[])) AS g(i)
)
INSERT INTO concept_tasks (code, concept_id, position, title, task_type, optional, difficulty,
                           estimated_minutes, description, question, expected_outcome,
                           hints, tags, answer, multiple_choice)
SELECT code, concept_id, position, title, task_type, optional, difficulty, estimated_minutes,
       description, question, expected_outcome, hints, tags, answer, multiple_choice
FROM input
ON CONFLICT (code) DO UPDATE
SET concept_id        = EXCLUDED.concept_id,
    position          = EXCLUDED.position,
    title             = EXCLUDED.title,
    task_type         = EXCLUDED.task_type,
    optional          = EXCLUDED.optional,
    difficulty        = EXCLUDED.difficulty,
    estimated_minutes = EXCLUDED.estimated_minutes,
    description       = EXCLUDED.description,
    question          = EXCLUDED.question,
    expected_outcome  = EXCLUDED.expected_outcome,
    hints             = EXCLUDED.hints,
    tags              = EXCLUDED.tags,
    answer            = EXCLUDED.answer,
    multiple_choice   = EXCLUDED.multiple_choice
WHERE (concept_tasks.concept_id, concept_tasks.position, concept_tasks.title, concept_tasks.task_type,
       concept_tasks.optional, concept_tasks.difficulty, concept_tasks.estimated_minutes,
       concept_tasks.description, concept_tasks.question, concept_tasks.expected_outcome,
       concept_tasks.hints, concept_tasks.tags, concept_tasks.answer, concept_tasks.multiple_choice)
    IS DISTINCT FROM
      (EXCLUDED.concept_id, EXCLUDED.position, EXCLUDED.title, EXCLUDED.task_type,
       EXCLUDED.optional, EXCLUDED.difficulty, EXCLUDED.estimated_minutes,
       EXCLUDED.description, EXCLUDED.question, EXCLUDED.expected_outcome,
       EXCLUDED.hints, EXCLUDED.tags, EXCLUDED.answer, EXCLUDED.multiple_choice)
RETURNING code, (xmax = 0)::boolean AS inserted;

-- name: DeleteRemovedConceptTasks :execrows
-- Assigned rows in user_path_tasks keep their completed flag and lose task_id.
DELETE FROM concept_tasks
WHERE code <> ALL(@codes::text[]);
