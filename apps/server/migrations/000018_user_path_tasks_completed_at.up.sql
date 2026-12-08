-- Records when a task was completed. NULL while the task is open.
ALTER TABLE user_path_tasks ADD COLUMN completed_at TIMESTAMPTZ;

-- Existing completed rows get their last update time. The trigger is paused so
-- the backfill does not overwrite updated_at with now().
ALTER TABLE user_path_tasks DISABLE TRIGGER user_path_tasks_set_updated_at;
UPDATE user_path_tasks SET completed_at = updated_at WHERE completed;
ALTER TABLE user_path_tasks ENABLE TRIGGER user_path_tasks_set_updated_at;

-- An open task never carries a completion time.
ALTER TABLE user_path_tasks
    ADD CONSTRAINT user_path_tasks_completed_at_consistent
    CHECK (completed OR completed_at IS NULL);
