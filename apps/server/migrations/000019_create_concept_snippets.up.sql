-- Code snippets seeded from data/**/snippets.json, one row per concept and
-- language. Task questions resolve their options from these rows.
CREATE TABLE concept_snippets (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    concept_id  BIGINT      NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    language    TEXT        NOT NULL,
    code        TEXT        NOT NULL,
    description TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT concept_snippets_concept_language_key UNIQUE (concept_id, language),
    CONSTRAINT concept_snippets_code_not_blank CHECK (code ~ '\S'),
    CONSTRAINT concept_snippets_description_not_blank CHECK (description ~ '\S'),
    CONSTRAINT concept_snippets_language_format CHECK (language ~ '^[a-z0-9+#_-]+$')
);
CREATE TRIGGER concept_snippets_set_updated_at
    BEFORE UPDATE ON concept_snippets
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
