ALTER TABLE skills DROP CONSTRAINT IF EXISTS skills_name_key;

CREATE UNIQUE INDEX skills_name_parent_uidx ON skills (parent_id, name) WHERE parent_id IS NOT NULL;
CREATE UNIQUE INDEX skills_name_root_uidx   ON skills (name)            WHERE parent_id IS NULL;
