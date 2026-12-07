CREATE TABLE user_path_tasks (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    path_id    BIGINT      NOT NULL REFERENCES user_path (id) ON DELETE CASCADE,
    concept_id BIGINT      NOT NULL REFERENCES programming_concepts (id) ON DELETE RESTRICT,
    completed  BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT user_path_tasks_unique UNIQUE (path_id, concept_id)
);
CREATE INDEX user_path_tasks_path_id_idx    ON user_path_tasks (path_id);
CREATE INDEX user_path_tasks_concept_id_idx ON user_path_tasks (concept_id);
CREATE TRIGGER user_path_tasks_set_updated_at
    BEFORE UPDATE ON user_path_tasks
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
