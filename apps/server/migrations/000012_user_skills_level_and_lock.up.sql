ALTER TABLE user_skills
    ADD COLUMN skill_level VARCHAR(20) NOT NULL DEFAULT 'basic',
    ADD COLUMN locked      BOOLEAN     NOT NULL DEFAULT FALSE;

UPDATE user_skills SET skill_level = CASE proficiency_level::text
    WHEN 'beginner'     THEN 'basic'
    WHEN 'intermediate' THEN 'intermediate'
    ELSE 'advanced'
END;

ALTER TABLE user_skills
    ADD CONSTRAINT user_skills_level_check
        CHECK (skill_level IN ('basic', 'intermediate', 'advanced')),
    DROP CONSTRAINT user_skills_years_range,
    DROP COLUMN proficiency_level,
    DROP COLUMN years_of_experience;

DROP TYPE proficiency_level;
