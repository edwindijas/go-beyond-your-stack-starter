CREATE TYPE proficiency_level AS ENUM ('beginner', 'intermediate', 'advanced', 'expert');

CREATE TABLE user_skills (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    skill_id            BIGINT NOT NULL REFERENCES skills (id) ON DELETE RESTRICT,
    proficiency_level   proficiency_level NOT NULL,
    years_of_experience NUMERIC(4,1),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT user_skills_user_skill_uniq UNIQUE (user_id, skill_id),
    CONSTRAINT user_skills_years_range CHECK (years_of_experience IS NULL OR years_of_experience BETWEEN 0 AND 80)
);

CREATE INDEX user_skills_skill_id_idx ON user_skills (skill_id);

CREATE TRIGGER user_skills_set_updated_at
    BEFORE UPDATE ON user_skills
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
