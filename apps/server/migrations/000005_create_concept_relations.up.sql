CREATE TABLE concept_prerequisites (
    concept_id              BIGINT NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    prerequisite_concept_id BIGINT NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    PRIMARY KEY (concept_id, prerequisite_concept_id),
    CONSTRAINT concept_prerequisites_no_self CHECK (concept_id <> prerequisite_concept_id)
);

CREATE INDEX concept_prerequisites_prerequisite_idx ON concept_prerequisites (prerequisite_concept_id);

CREATE TABLE concept_related_concepts (
    concept_id         BIGINT NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    related_concept_id BIGINT NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    PRIMARY KEY (concept_id, related_concept_id),
    CONSTRAINT concept_related_concepts_no_self CHECK (concept_id <> related_concept_id)
);

CREATE INDEX concept_related_concepts_related_idx ON concept_related_concepts (related_concept_id);

CREATE TABLE concept_learning_objectives (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    concept_id BIGINT  NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    objective  TEXT    NOT NULL,
    position   INTEGER NOT NULL,
    CONSTRAINT concept_learning_objectives_objective_not_blank CHECK (objective ~ '\S'),
    CONSTRAINT concept_learning_objectives_position_non_negative CHECK (position >= 0),
    CONSTRAINT concept_learning_objectives_concept_position_key
        UNIQUE (concept_id, position) DEFERRABLE INITIALLY DEFERRED
);
