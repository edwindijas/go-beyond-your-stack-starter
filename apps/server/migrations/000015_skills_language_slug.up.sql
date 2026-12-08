ALTER TABLE skills
    ADD COLUMN language_slug TEXT,
    ADD CONSTRAINT skills_language_slug_format
        CHECK (language_slug IS NULL OR language_slug ~ '^[a-z0-9+#_-]+$');

CREATE UNIQUE INDEX skills_language_slug_uidx
    ON skills (language_slug)
    WHERE language_slug IS NOT NULL;
