DROP INDEX IF EXISTS skills_language_slug_uidx;

ALTER TABLE skills
    DROP CONSTRAINT IF EXISTS skills_language_slug_format,
    DROP COLUMN IF EXISTS language_slug;
