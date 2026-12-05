DROP INDEX IF EXISTS skills_name_parent_uidx;
DROP INDEX IF EXISTS skills_name_root_uidx;

ALTER TABLE skills ADD CONSTRAINT skills_name_key UNIQUE (name);
