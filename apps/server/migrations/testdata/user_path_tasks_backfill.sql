-- Fixture for migration 000018: one path with two completed tasks (fixed
-- updated_at values) and one open task. Applies on the schema at version 17.
INSERT INTO users (id, first_name, last_name, email, password_hash)
VALUES ('00000000-0000-0000-0000-000000000001', 'A', 'B', 'backfill@example.com', 'h');

INSERT INTO skills (name, type, can_tutor) VALUES ('Backfill Go', 'language', true);

INSERT INTO programming_concepts (code, name, slug, description, level, category) VALUES
    ('prog.basic.alpha', 'Alpha', 'alpha', 'D', 'basic', 'cat'),
    ('prog.basic.beta',  'Beta',  'beta',  'D', 'basic', 'cat'),
    ('prog.basic.gamma', 'Gamma', 'gamma', 'D', 'basic', 'cat');

INSERT INTO user_path (id, user_id, skill_id)
OVERRIDING SYSTEM VALUE
SELECT 1, '00000000-0000-0000-0000-000000000001', id FROM skills WHERE name = 'Backfill Go';

INSERT INTO user_path_tasks (path_id, concept_id, completed, updated_at)
SELECT 1, id, v.completed, v.updated_at::timestamptz
FROM (VALUES
    ('prog.basic.alpha', true,  '2024-01-02 03:04:05+00'),
    ('prog.basic.beta',  false, '2024-01-03 03:04:05+00'),
    ('prog.basic.gamma', true,  '2024-02-03 04:05:06+00')
) AS v (code, completed, updated_at)
JOIN programming_concepts pc ON pc.code = v.code;
