CREATE TABLE user_path (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    skill_id   BIGINT      NOT NULL REFERENCES skills (id) ON DELETE RESTRICT,
    completed  BOOLEAN     NOT NULL DEFAULT FALSE,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX user_path_user_id_idx  ON user_path (user_id);
CREATE INDEX user_path_skill_id_idx ON user_path (skill_id);
CREATE TRIGGER user_path_set_updated_at
    BEFORE UPDATE ON user_path
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
