ALTER TABLE user_path_tasks DROP CONSTRAINT IF EXISTS user_path_tasks_completed_at_consistent;
ALTER TABLE user_path_tasks DROP COLUMN IF EXISTS completed_at;
