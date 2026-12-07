CREATE TABLE constructs (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code        TEXT        NOT NULL,
    language    TEXT        NOT NULL,
    name        TEXT        NOT NULL,
    description TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT constructs_code_key UNIQUE (code),
    CONSTRAINT constructs_language_format CHECK (language ~ '^[a-z0-9+#_-]+$'),
    CONSTRAINT constructs_code_format CHECK (code ~ '^[a-z0-9+#_-]+\.[a-z0-9._-]+$'),
    CONSTRAINT constructs_code_prefix CHECK (split_part(code, '.', 1) = language),
    CONSTRAINT constructs_name_not_blank CHECK (name ~ '\S')
);

CREATE INDEX constructs_language_idx ON constructs (language);

CREATE TRIGGER constructs_set_updated_at
    BEFORE UPDATE ON constructs
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Existing rows hold construct codes only as text and no constructs exist to
-- link them to. The table is filled by `make seed`, so clear it.
DELETE FROM skill_similarity_mappings;

ALTER TABLE skill_similarity_mappings
    DROP CONSTRAINT skill_similarity_mappings_skill_source_target_key,
    DROP CONSTRAINT skill_similarity_mappings_source_ne_target,
    DROP CONSTRAINT skill_similarity_mappings_source_format,
    DROP CONSTRAINT skill_similarity_mappings_target_format;

DROP INDEX skill_similarity_mappings_source_target_idx;
DROP INDEX skill_similarity_mappings_target_idx;

ALTER TABLE skill_similarity_mappings
    DROP COLUMN source,
    DROP COLUMN target,
    ADD COLUMN source_language     TEXT   NOT NULL,
    ADD COLUMN target_language     TEXT   NOT NULL,
    ADD COLUMN source_construct_id BIGINT REFERENCES constructs (id) ON DELETE RESTRICT,
    ADD COLUMN target_construct_id BIGINT REFERENCES constructs (id) ON DELETE RESTRICT,
    ADD CONSTRAINT skill_similarity_mappings_languages_differ CHECK (source_language <> target_language),
    ADD CONSTRAINT skill_similarity_mappings_empty_iff_none
        CHECK ((target_construct_id IS NULL) = (relationship = 'none'));

CREATE UNIQUE INDEX skill_similarity_mappings_key_uidx ON skill_similarity_mappings (
    skill_id,
    source_language,
    target_language,
    COALESCE(source_construct_id, 0),
    COALESCE(target_construct_id, 0)
);

CREATE INDEX skill_similarity_mappings_languages_idx ON skill_similarity_mappings (source_language, target_language);
CREATE INDEX skill_similarity_mappings_source_construct_idx ON skill_similarity_mappings (source_construct_id);
CREATE INDEX skill_similarity_mappings_target_construct_idx ON skill_similarity_mappings (target_construct_id);
