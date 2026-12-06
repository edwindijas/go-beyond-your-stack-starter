CREATE TYPE skill_type AS ENUM (
    'language',
    'framework',
    'library',
    'database',
    'runtime',
    'platform',
    'cloud',
    'tool',
    'technology',
    'methodology',
    'concept',
    'specialization'
);
ALTER TABLE skills
    ADD COLUMN type      skill_type NOT NULL DEFAULT 'language',
    ADD COLUMN can_tutor BOOLEAN    NOT NULL DEFAULT false;
