-- name: CreateSimilarityMapping :one
INSERT INTO skill_similarity_mappings (
    skill_id, source, target,
    scores_purpose, scores_syntax, scores_semantics, scores_behaviour,
    scores_memory, scores_type_system, scores_runtime,
    overall_similarity, relationship, learning_action
) VALUES (
    @skill_id, @source, @target,
    @scores_purpose, @scores_syntax, @scores_semantics, @scores_behaviour,
    @scores_memory, @scores_type_system, @scores_runtime,
    @overall_similarity, @relationship, @learning_action
)
RETURNING *;

-- name: GetSimilarityMapping :one
SELECT * FROM skill_similarity_mappings WHERE id = @id;

-- name: ListSimilarityMappingsBySkill :many
SELECT * FROM skill_similarity_mappings
WHERE skill_id = @skill_id
ORDER BY source, target;

-- name: ListSimilarityMappingsBySkillCode :many
SELECT m.*
FROM programming_concepts c
JOIN skill_similarity_mappings m ON m.skill_id = c.id
WHERE c.code = @code
ORDER BY m.source, m.target;

-- name: ListSimilarityMappingsBySource :many
SELECT * FROM skill_similarity_mappings
WHERE source = @source
ORDER BY skill_id, target;

-- name: ListSimilarityMappingsByTarget :many
SELECT * FROM skill_similarity_mappings
WHERE target = @target
ORDER BY skill_id, source;

-- name: ListSimilarityMappingsBetween :many
SELECT * FROM skill_similarity_mappings
WHERE source = @source AND target = @target
ORDER BY skill_id;

-- name: FilterSimilarityMappings :many
SELECT * FROM skill_similarity_mappings
WHERE (sqlc.narg('skill_id')::bigint IS NULL OR skill_id = sqlc.narg('skill_id'))
  AND (sqlc.narg('relationship')::similarity_relationship IS NULL OR relationship = sqlc.narg('relationship'))
  AND (sqlc.narg('min_overall')::numeric IS NULL OR overall_similarity >= sqlc.narg('min_overall'))
ORDER BY overall_similarity DESC, id
LIMIT @page_size OFFSET @page_offset;

-- name: UpdateSimilarityMapping :one
UPDATE skill_similarity_mappings
SET scores_purpose     = @scores_purpose,
    scores_syntax      = @scores_syntax,
    scores_semantics   = @scores_semantics,
    scores_behaviour   = @scores_behaviour,
    scores_memory      = @scores_memory,
    scores_type_system = @scores_type_system,
    scores_runtime     = @scores_runtime,
    overall_similarity = @overall_similarity,
    relationship       = @relationship,
    learning_action    = @learning_action
WHERE id = @id
RETURNING *;

-- name: DeleteSimilarityMapping :execrows
DELETE FROM skill_similarity_mappings WHERE id = @id;
