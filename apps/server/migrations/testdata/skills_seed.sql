INSERT INTO skills (name, parent_id, type, can_tutor) VALUES ('Go', NULL, 'language', true);
INSERT INTO skills (name, parent_id, type, can_tutor) VALUES ('Concurrency', (SELECT id FROM skills WHERE name = 'Go'), 'concept', false);
INSERT INTO skills (name, parent_id, type, can_tutor) VALUES ('PostgreSQL', NULL, 'database', true);
