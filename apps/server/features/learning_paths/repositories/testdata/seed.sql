-- Fixture for the repository database tests: one skill, five concepts (the
-- last has no seeded task) and one task per concept except the last.
-- Learning order: basic-early, basic-late, intermediate-one, advanced-one.
INSERT INTO skills (name) VALUES ('Go');

INSERT INTO programming_concepts (code, name, slug, description, level, category, learning_order) VALUES
    ('prog.core.basic-late',       'basic-late',       'basic-late',       'desc', 'basic',        'core', 20),
    ('prog.core.basic-early',      'basic-early',      'basic-early',      'desc', 'basic',        'core', 5),
    ('prog.core.intermediate-one', 'intermediate-one', 'intermediate-one', 'desc', 'intermediate', 'core', 1),
    ('prog.core.advanced-one',     'advanced-one',     'advanced-one',     'desc', 'advanced',     'core', 1),
    ('prog.core.no-task',          'no-task',          'no-task',          'desc', 'basic',        'core', 1);

INSERT INTO concept_tasks (code, concept_id, title, task_type, difficulty, estimated_minutes, description, question, expected_outcome)
SELECT c.code || '.task', c.id, 'Practise ' || c.name, 'code-writing', 'beginner', 10, 'd', 'q', 'o'
FROM programming_concepts c
WHERE c.slug <> 'no-task';
