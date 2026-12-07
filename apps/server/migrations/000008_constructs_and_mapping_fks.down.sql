-- The old schema needs a text source and target. Empty_Mappings and mappings
-- without a source construct cannot be represented, so delete them.
DELETE FROM skill_similarity_mappings
WHERE source_construct_id IS NULL OR target_construct_id IS NULL;

DROP INDEX skill_similarity_mappings_target_construct_idx;
DROP INDEX skill_similarity_mappings_source_construct_idx;
DROP INDEX skill_similarity_mappings_languages_idx;
DROP INDEX skill_similarity_mappings_key_uidx;

ALTER TABLE skill_similarity_mappings
    DROP CONSTRAINT skill_similarity_mappings_empty_iff_none,
    DROP CONSTRAINT skill_similarity_mappings_languages_differ,
    ADD COLUMN source TEXT,
    ADD COLUMN target TEXT;

UPDATE skill_similarity_mappings m
SET source = s.code,
    target = t.code
FROM constructs s, constructs t
WHERE s.id = m.source_construct_id
  AND t.id = m.target_construct_id;

ALTER TABLE skill_similarity_mappings
    DROP COLUMN source_construct_id,
    DROP COLUMN target_construct_id,
    DROP COLUMN source_language,
    DROP COLUMN target_language,
    ALTER COLUMN source SET NOT NULL,
    ALTER COLUMN target SET NOT NULL,
    ADD CONSTRAINT skill_similarity_mappings_source_format CHECK (source ~ '^[a-z0-9+#_-]+\.[a-z0-9._-]+$'),
    ADD CONSTRAINT skill_similarity_mappings_target_format CHECK (target ~ '^[a-z0-9+#_-]+\.[a-z0-9._-]+$'),
    ADD CONSTRAINT skill_similarity_mappings_source_ne_target CHECK (source <> target),
    ADD CONSTRAINT skill_similarity_mappings_skill_source_target_key UNIQUE (skill_id, source, target);

CREATE INDEX skill_similarity_mappings_source_target_idx ON skill_similarity_mappings (source, target);
CREATE INDEX skill_similarity_mappings_target_idx ON skill_similarity_mappings (target);

DROP TABLE constructs;
