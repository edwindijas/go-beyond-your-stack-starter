DROP INDEX IF EXISTS programming_concepts_catalogue_idx;

-- Skill catalogue rows cannot exist under the old schema. Path tasks that point
-- at them are removed first, because user_path_tasks.concept_id is ON DELETE RESTRICT.
DELETE FROM user_path_tasks
WHERE concept_id IN (SELECT id FROM programming_concepts WHERE catalogue <> 'programming');

-- parent_id is ON DELETE RESTRICT, which is checked per row. Detach first so
-- the delete order inside the statement does not matter.
UPDATE programming_concepts SET parent_id = NULL WHERE catalogue <> 'programming';

DELETE FROM programming_concepts WHERE catalogue <> 'programming';

ALTER TABLE programming_concepts
    DROP CONSTRAINT programming_concepts_code_format,
    DROP CONSTRAINT programming_concepts_catalogue_level_slug_key,
    ADD CONSTRAINT programming_concepts_code_format
        CHECK (code ~ '^prog(\.[a-z0-9]+(-[a-z0-9]+)*)+$'),
    ADD CONSTRAINT programming_concepts_level_slug_key UNIQUE (level, slug);

ALTER TABLE programming_concepts
    DROP CONSTRAINT programming_concepts_supported_not_empty,
    DROP CONSTRAINT programming_concepts_learning_order_nonneg,
    DROP COLUMN catalogue,
    DROP COLUMN supported,
    DROP COLUMN learning_order;
