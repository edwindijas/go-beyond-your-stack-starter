ALTER TABLE programming_concepts
    ADD COLUMN catalogue      TEXT    NOT NULL DEFAULT 'programming',
    ADD COLUMN supported      TEXT[]  NOT NULL DEFAULT ARRAY['*'],
    ADD COLUMN learning_order INTEGER NOT NULL DEFAULT 0,
    ADD CONSTRAINT programming_concepts_supported_not_empty CHECK (cardinality(supported) > 0),
    ADD CONSTRAINT programming_concepts_learning_order_nonneg CHECK (learning_order >= 0);

ALTER TABLE programming_concepts
    DROP CONSTRAINT programming_concepts_code_format,
    DROP CONSTRAINT programming_concepts_level_slug_key,
    ADD CONSTRAINT programming_concepts_code_format
        CHECK (code ~ '^[a-z0-9+#_-]+(\.[a-z0-9]+(-[a-z0-9]+)*)+$'),
    ADD CONSTRAINT programming_concepts_catalogue_level_slug_key UNIQUE (catalogue, level, slug);

CREATE INDEX programming_concepts_catalogue_idx ON programming_concepts (catalogue);
