-- name: AddConceptPrerequisite :exec
INSERT INTO concept_prerequisites (concept_id, prerequisite_concept_id)
VALUES (@concept_id, @prerequisite_concept_id)
ON CONFLICT DO NOTHING;

-- name: RemoveConceptPrerequisite :execrows
DELETE FROM concept_prerequisites
WHERE concept_id = @concept_id AND prerequisite_concept_id = @prerequisite_concept_id;

-- name: ListConceptPrerequisites :many
SELECT c.*
FROM concept_prerequisites p
JOIN programming_concepts c ON c.id = p.prerequisite_concept_id
WHERE p.concept_id = @concept_id
ORDER BY c.id;

-- name: ListConceptDependents :many
SELECT c.*
FROM concept_prerequisites p
JOIN programming_concepts c ON c.id = p.concept_id
WHERE p.prerequisite_concept_id = @prerequisite_concept_id
ORDER BY c.id;
