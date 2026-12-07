-- name: AddRelatedConcept :exec
INSERT INTO concept_related_concepts (concept_id, related_concept_id)
SELECT v.a, v.b
FROM (VALUES (@concept_id::bigint, @related_concept_id::bigint),
             (@related_concept_id::bigint, @concept_id::bigint)) AS v(a, b)
ON CONFLICT DO NOTHING;

-- name: RemoveRelatedConcept :execrows
DELETE FROM concept_related_concepts
WHERE (concept_id = @concept_id AND related_concept_id = @related_concept_id)
   OR (concept_id = @related_concept_id AND related_concept_id = @concept_id);

-- name: ListRelatedConcepts :many
SELECT c.*
FROM concept_related_concepts r
JOIN programming_concepts c ON c.id = r.related_concept_id
WHERE r.concept_id = @concept_id
ORDER BY c.id;
