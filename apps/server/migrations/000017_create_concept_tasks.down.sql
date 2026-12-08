-- Restoring one row per (path, concept) drops the extra task rows of a concept.
DELETE FROM user_path_tasks t
USING user_path_tasks keep
WHERE keep.path_id = t.path_id AND keep.concept_id = t.concept_id
  AND (keep.sequence, keep.id) < (t.sequence, t.id);
DROP INDEX IF EXISTS user_path_tasks_path_concept_untasked_key;
ALTER TABLE user_path_tasks DROP CONSTRAINT IF EXISTS user_path_tasks_path_task_key;
ALTER TABLE user_path_tasks ADD CONSTRAINT user_path_tasks_unique UNIQUE (path_id, concept_id);
DROP INDEX IF EXISTS user_path_tasks_path_sequence_idx;
DROP INDEX IF EXISTS user_path_tasks_task_id_idx;
ALTER TABLE user_path_tasks
    DROP CONSTRAINT IF EXISTS user_path_tasks_task_fk,
    DROP CONSTRAINT IF EXISTS user_path_tasks_sequence_nonneg,
    DROP COLUMN IF EXISTS sequence,
    DROP COLUMN IF EXISTS task_id;
DROP TABLE IF EXISTS concept_tasks;
