-- Task definitions seeded from data/**/task.json. User rows reference them by id
-- and never copy their content.
CREATE TABLE concept_tasks (
    id                BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code              TEXT        NOT NULL,
    concept_id        BIGINT      NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    position          INTEGER     NOT NULL DEFAULT 0,
    title             TEXT        NOT NULL,
    task_type         TEXT        NOT NULL,
    optional          BOOLEAN     NOT NULL DEFAULT TRUE,
    difficulty        TEXT        NOT NULL,
    estimated_minutes INTEGER     NOT NULL,
    description       TEXT        NOT NULL,
    question          TEXT        NOT NULL,
    expected_outcome  TEXT        NOT NULL,
    hints             JSONB       NOT NULL DEFAULT '[]',
    tags              JSONB       NOT NULL DEFAULT '[]',
    answer            JSONB       NOT NULL DEFAULT '{}',
    multiple_choice   JSONB       NOT NULL DEFAULT '[]',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT concept_tasks_code_key UNIQUE (code),
    CONSTRAINT concept_tasks_concept_position_key UNIQUE (concept_id, position),
    -- Target of the composite foreign key from user_path_tasks.
    CONSTRAINT concept_tasks_id_concept_key UNIQUE (id, concept_id),
    CONSTRAINT concept_tasks_code_not_blank CHECK (code ~ '\S'),
    CONSTRAINT concept_tasks_type_valid CHECK (task_type IN ('code-writing', 'multiple-choice')),
    CONSTRAINT concept_tasks_difficulty_valid CHECK (difficulty IN ('beginner', 'intermediate', 'advanced')),
    CONSTRAINT concept_tasks_minutes_positive CHECK (estimated_minutes > 0),
    CONSTRAINT concept_tasks_position_nonneg CHECK (position >= 0)
);
CREATE TRIGGER concept_tasks_set_updated_at
    BEFORE UPDATE ON concept_tasks
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- task_id is nullable: rows created before tasks existed keep working, and a
-- task removed from the catalogue leaves the assignment (and its completed
-- flag) in place with task_id cleared. concept_id stays, and the composite key
-- guarantees the task belongs to that concept. MATCH SIMPLE skips the check
-- while task_id is NULL.
ALTER TABLE user_path_tasks
    ADD COLUMN task_id  BIGINT,
    ADD COLUMN sequence INTEGER NOT NULL DEFAULT 0,
    ADD CONSTRAINT user_path_tasks_sequence_nonneg CHECK (sequence >= 0),
    ADD CONSTRAINT user_path_tasks_task_fk FOREIGN KEY (task_id, concept_id)
        REFERENCES concept_tasks (id, concept_id) ON DELETE SET NULL (task_id);
-- Existing rows keep their creation order.
UPDATE user_path_tasks t
SET sequence = o.rn
FROM (SELECT id, (row_number() OVER (PARTITION BY path_id ORDER BY id))::int AS rn FROM user_path_tasks) o
WHERE o.id = t.id;
-- A path holds each task once, and a concept may now have several tasks. Rows
-- without a task keep the old rule of one row per concept.
ALTER TABLE user_path_tasks DROP CONSTRAINT user_path_tasks_unique;
ALTER TABLE user_path_tasks ADD CONSTRAINT user_path_tasks_path_task_key UNIQUE (path_id, task_id);
CREATE UNIQUE INDEX user_path_tasks_path_concept_untasked_key
    ON user_path_tasks (path_id, concept_id) WHERE task_id IS NULL;
CREATE INDEX user_path_tasks_task_id_idx ON user_path_tasks (task_id);
CREATE INDEX user_path_tasks_path_sequence_idx ON user_path_tasks (path_id, sequence);
