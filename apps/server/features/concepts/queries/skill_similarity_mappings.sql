-- name: CreateSimilarityMapping :one
INSERT INTO skill_similarity_mappings (
    skill_id, source_language, target_language,
    source_construct_id, target_construct_id,
    scores_purpose, scores_syntax, scores_semantics, scores_behaviour,
    scores_memory, scores_type_system, scores_runtime,
    overall_similarity, relationship, learning_action
) VALUES (
    @skill_id, @source_language, @target_language,
    sqlc.narg('source_construct_id'), sqlc.narg('target_construct_id'),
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
ORDER BY source_language, target_language, source_construct_id, target_construct_id;

-- name: ListSimilarityMappingsBySkillCode :many
SELECT m.*
FROM programming_concepts c
JOIN skill_similarity_mappings m ON m.skill_id = c.id
WHERE c.code = @code
ORDER BY m.source_language, m.target_language, m.source_construct_id, m.target_construct_id;

-- name: ListSimilarityMappingsBySource :many
SELECT m.*
FROM skill_similarity_mappings m
JOIN constructs sc ON sc.id = m.source_construct_id
WHERE sc.code = @source_code
ORDER BY m.skill_id, m.target_language, m.target_construct_id;

-- name: ListSimilarityMappingsByTarget :many
SELECT m.*
FROM skill_similarity_mappings m
JOIN constructs tc ON tc.id = m.target_construct_id
WHERE tc.code = @target_code
ORDER BY m.skill_id, m.source_language, m.source_construct_id;

-- name: ListSimilarityMappingsBetween :many
SELECT m.*
FROM skill_similarity_mappings m
JOIN constructs sc ON sc.id = m.source_construct_id
JOIN constructs tc ON tc.id = m.target_construct_id
WHERE sc.code = @source_code AND tc.code = @target_code
ORDER BY m.skill_id;

-- name: FilterSimilarityMappings :many
SELECT m.*, sc.code AS source_code, tc.code AS target_code
FROM skill_similarity_mappings m
LEFT JOIN constructs sc ON sc.id = m.source_construct_id
LEFT JOIN constructs tc ON tc.id = m.target_construct_id
WHERE (sqlc.narg('skill_id')::bigint IS NULL OR m.skill_id = sqlc.narg('skill_id'))
  AND (sqlc.narg('source_language')::text IS NULL OR m.source_language = sqlc.narg('source_language'))
  AND (sqlc.narg('target_language')::text IS NULL OR m.target_language = sqlc.narg('target_language'))
  AND (sqlc.narg('source_code')::text IS NULL OR sc.code = sqlc.narg('source_code'))
  AND (sqlc.narg('target_code')::text IS NULL OR tc.code = sqlc.narg('target_code'))
  AND (sqlc.narg('relationship')::similarity_relationship IS NULL OR m.relationship = sqlc.narg('relationship'))
  AND (sqlc.narg('min_overall')::numeric IS NULL OR m.overall_similarity >= sqlc.narg('min_overall'))
ORDER BY m.overall_similarity DESC, m.id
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
