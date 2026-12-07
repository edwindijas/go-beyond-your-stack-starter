-- name: CreateConcept :one
INSERT INTO programming_concepts (code, name, slug, description, level, category, parent_id)
VALUES (@code, @name, @slug, @description, @level, @category, sqlc.narg('parent_id'))
RETURNING *;

-- name: GetConcept :one
SELECT * FROM programming_concepts WHERE id = @id;

-- name: GetConceptByCode :one
SELECT * FROM programming_concepts WHERE code = @code;

-- name: ListConcepts :many
SELECT * FROM programming_concepts
ORDER BY id
LIMIT @page_size OFFSET @page_offset;

-- name: ListConceptsByCategoryAndLevel :many
SELECT * FROM programming_concepts
WHERE category = @category AND level = @level
ORDER BY id
LIMIT @page_size OFFSET @page_offset;

-- name: UpdateConcept :one
UPDATE programming_concepts
SET name        = @name,
    description = @description,
    level       = @level,
    category    = @category,
    parent_id   = sqlc.narg('parent_id')
WHERE id = @id
RETURNING *;

-- name: DeleteConcept :execrows
DELETE FROM programming_concepts WHERE id = @id;

-- name: ListChildConcepts :many
SELECT * FROM programming_concepts
WHERE parent_id = @parent_id::bigint
ORDER BY id;

-- name: GetConceptHierarchy :many
WITH RECURSIVE tree AS (
    SELECT c.id, c.code, c.name, c.parent_id, 0::int AS depth, ARRAY[c.id]::bigint[] AS path
    FROM programming_concepts c
    WHERE c.id = @root_id
    UNION ALL
    SELECT c.id, c.code, c.name, c.parent_id, t.depth + 1, t.path || c.id
    FROM programming_concepts c
    JOIN tree t ON c.parent_id = t.id
    WHERE t.depth < @max_depth::int AND NOT c.id = ANY (t.path)
)
SELECT id, code, name, parent_id, depth, path FROM tree ORDER BY path;

-- name: GetConceptDetailByCode :one
SELECT
    c.id, c.code, c.name, c.slug, c.description, c.level, c.category,
    parent.code AS parent_code,
    COALESCE((SELECT array_agg(pc.code ORDER BY pc.code)
              FROM concept_prerequisites p
              JOIN programming_concepts pc ON pc.id = p.prerequisite_concept_id
              WHERE p.concept_id = c.id), '{}')::text[] AS prerequisites,
    COALESCE((SELECT array_agg(o.objective ORDER BY o.position)
              FROM concept_learning_objectives o WHERE o.concept_id = c.id), '{}')::text[] AS learning_objectives,
    COALESCE((SELECT array_agg(s.code ORDER BY s.code)
              FROM programming_concepts s WHERE s.parent_id = c.id), '{}')::text[] AS sub_concepts,
    COALESCE((SELECT array_agg(rc.code ORDER BY rc.code)
              FROM concept_related_concepts r
              JOIN programming_concepts rc ON rc.id = r.related_concept_id
              WHERE r.concept_id = c.id), '{}')::text[] AS related_concepts,
    COALESCE((SELECT array_agg(t.name ORDER BY t.name)
              FROM concept_tags ct JOIN tags t ON t.id = ct.tag_id WHERE ct.concept_id = c.id), '{}')::text[] AS tags
FROM programming_concepts c
LEFT JOIN programming_concepts parent ON parent.id = c.parent_id
WHERE c.code = @code;
