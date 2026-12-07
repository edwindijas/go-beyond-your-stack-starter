CREATE TYPE similarity_relationship AS ENUM ('equivalent', 'similar', 'partial', 'different', 'none');
CREATE TYPE learning_action AS ENUM ('ignore', 'adapt', 'adapt_and_fill_gaps', 'review', 'new');

CREATE TABLE skill_similarity_mappings (
    id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    skill_id           BIGINT        NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    source             TEXT          NOT NULL,
    target             TEXT          NOT NULL,
    scores_purpose     NUMERIC(4, 3) NOT NULL,
    scores_syntax      NUMERIC(4, 3) NOT NULL,
    scores_semantics   NUMERIC(4, 3) NOT NULL,
    scores_behaviour   NUMERIC(4, 3) NOT NULL,
    scores_memory      NUMERIC(4, 3) NOT NULL,
    scores_type_system NUMERIC(4, 3) NOT NULL,
    scores_runtime     NUMERIC(4, 3) NOT NULL,
    overall_similarity NUMERIC(4, 3) NOT NULL,
    relationship       similarity_relationship NOT NULL,
    learning_action    learning_action         NOT NULL,
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT skill_similarity_mappings_source_format CHECK (source ~ '^[a-z0-9+#_-]+\.[a-z0-9._-]+$'),
    CONSTRAINT skill_similarity_mappings_target_format CHECK (target ~ '^[a-z0-9+#_-]+\.[a-z0-9._-]+$'),
    CONSTRAINT skill_similarity_mappings_source_ne_target CHECK (source <> target),
    CONSTRAINT skill_similarity_mappings_scores_purpose_range CHECK (scores_purpose BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_syntax_range CHECK (scores_syntax BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_semantics_range CHECK (scores_semantics BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_behaviour_range CHECK (scores_behaviour BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_memory_range CHECK (scores_memory BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_type_system_range CHECK (scores_type_system BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_runtime_range CHECK (scores_runtime BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_overall_range CHECK (overall_similarity BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_skill_source_target_key UNIQUE (skill_id, source, target)
);

CREATE INDEX skill_similarity_mappings_source_target_idx ON skill_similarity_mappings (source, target);
CREATE INDEX skill_similarity_mappings_target_idx ON skill_similarity_mappings (target);

CREATE TRIGGER skill_similarity_mappings_set_updated_at
    BEFORE UPDATE ON skill_similarity_mappings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
