CREATE TYPE concept_level AS ENUM ('basic', 'intermediate', 'advanced');

CREATE TABLE programming_concepts (
    id          BIGINT        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code        TEXT          NOT NULL,
    name        TEXT          NOT NULL,
    slug        TEXT          NOT NULL,
    description TEXT          NOT NULL,
    level       concept_level NOT NULL,
    category    TEXT          NOT NULL,
    parent_id   BIGINT        REFERENCES programming_concepts (id) ON DELETE RESTRICT,
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT programming_concepts_code_format CHECK (code ~ '^prog(\.[a-z0-9]+(-[a-z0-9]+)*)+$'),
    CONSTRAINT programming_concepts_slug_format CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CONSTRAINT programming_concepts_category_format CHECK (category ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CONSTRAINT programming_concepts_code_ends_with_slug CHECK (right(code, length(slug) + 1) = '.' || slug),
    CONSTRAINT programming_concepts_name_not_blank CHECK (name ~ '\S'),
    CONSTRAINT programming_concepts_description_not_blank CHECK (description ~ '\S'),
    CONSTRAINT programming_concepts_no_self_parent CHECK (parent_id IS NULL OR parent_id <> id),
    CONSTRAINT programming_concepts_code_key UNIQUE (code),
    CONSTRAINT programming_concepts_level_slug_key UNIQUE (level, slug)
);

CREATE INDEX programming_concepts_parent_id_idx ON programming_concepts (parent_id);
CREATE INDEX programming_concepts_category_level_idx ON programming_concepts (category, level);

CREATE TRIGGER programming_concepts_set_updated_at
    BEFORE UPDATE ON programming_concepts
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
