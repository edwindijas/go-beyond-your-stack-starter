CREATE TYPE proficiency_level AS ENUM ('beginner', 'intermediate', 'advanced', 'expert');

ALTER TABLE user_skills
    ADD COLUMN proficiency_level   proficiency_level,
    ADD COLUMN years_of_experience NUMERIC(4,1);

UPDATE user_skills SET proficiency_level = CASE skill_level
    WHEN 'basic'        THEN 'beginner'::proficiency_level
    WHEN 'intermediate' THEN 'intermediate'::proficiency_level
    ELSE 'advanced'::proficiency_level
END;

ALTER TABLE user_skills
    ALTER COLUMN proficiency_level SET NOT NULL,
    ADD CONSTRAINT user_skills_years_range
        CHECK (years_of_experience IS NULL OR years_of_experience BETWEEN 0 AND 80),
    DROP CONSTRAINT user_skills_level_check,
    DROP COLUMN skill_level,
    DROP COLUMN locked;
