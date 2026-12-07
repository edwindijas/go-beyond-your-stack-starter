-- name: UpsertTag :one
INSERT INTO tags (name) VALUES (@name)
ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
RETURNING *;

-- name: AddTagToConcept :exec
INSERT INTO concept_tags (concept_id, tag_id)
VALUES (@concept_id, @tag_id)
ON CONFLICT DO NOTHING;

-- name: AddTagsToConceptByName :exec
WITH upserted AS (
    INSERT INTO tags (name)
    SELECT DISTINCT n FROM unnest(@names::text[]) AS n
    ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
    RETURNING id
)
INSERT INTO concept_tags (concept_id, tag_id)
SELECT @concept_id::bigint, id FROM upserted
ON CONFLICT DO NOTHING;

-- name: RemoveTagFromConcept :execrows
DELETE FROM concept_tags WHERE concept_id = @concept_id AND tag_id = @tag_id;

-- name: ListConceptTags :many
SELECT t.*
FROM concept_tags ct
JOIN tags t ON t.id = ct.tag_id
WHERE ct.concept_id = @concept_id
ORDER BY t.name;

-- name: ListConceptsByTag :many
SELECT c.*
FROM tags t
JOIN concept_tags ct ON ct.tag_id = t.id
JOIN programming_concepts c ON c.id = ct.concept_id
WHERE t.name = @name
ORDER BY c.id;
