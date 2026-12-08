-- Code submissions for a learner's task. Rows start as 'pending'; a later
-- verifier sets 'verified' or 'rejected'. Deleting the user_path_tasks row
-- (directly or through its path or user) deletes its submissions.
CREATE TABLE task_submissions (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    path_id    BIGINT      NOT NULL REFERENCES user_path (id) ON DELETE CASCADE,
    task_id    BIGINT      NOT NULL REFERENCES user_path_tasks (id) ON DELETE CASCADE,
    concept_id BIGINT      NOT NULL REFERENCES programming_concepts (id) ON DELETE RESTRICT,
    language   TEXT        NOT NULL CONSTRAINT task_submissions_language_not_blank CHECK (language ~ '\S'),
    code       TEXT        NOT NULL CONSTRAINT task_submissions_code_not_blank CHECK (code ~ '\S'),
    status     TEXT        NOT NULL DEFAULT 'pending'
               CONSTRAINT task_submissions_status_valid CHECK (status IN ('pending', 'verified', 'rejected')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX task_submissions_task_idx
    ON task_submissions (task_id, user_id, created_at DESC, id DESC);
