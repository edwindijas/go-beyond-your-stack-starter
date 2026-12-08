-- name: GetTargetSkill :one
SELECT id, name, language_slug FROM skills WHERE id = $1;

-- name: ListSourceSkills :many
-- The user's skills and all their ancestors, each with the user's level.
WITH RECURSIVE chain AS (
    SELECT s.id, s.parent_id, us.skill_level
    FROM user_skills us JOIN skills s ON s.id = us.skill_id
    WHERE us.user_id = $1
    UNION
    SELECT p.id, p.parent_id, c.skill_level
    FROM chain c JOIN skills p ON p.id = c.parent_id
)
SELECT DISTINCT s.id AS skill_id, s.name AS skill_name,
       s.language_slug, chain.skill_level
FROM chain JOIN skills s ON s.id = chain.id
WHERE s.language_slug IS NOT NULL;

-- name: ListConceptCandidates :many
-- The rows are unordered; the service orders them.
-- One row per concept. The best candidate columns are null when none exists.
-- The best row is picked with DISTINCT ON and joined with a plain LEFT JOIN so
-- sqlc types the candidate columns as nullable.
WITH src AS (
    SELECT u.language, u.level::concept_level AS level, u.skill_id::bigint AS skill_id
    FROM (
        SELECT unnest(@source_languages::text[]) AS language,
               unnest(@source_levels::text[]) AS level,
               unnest(@source_skill_ids::bigint[]) AS skill_id
    ) u
),
best AS (
    SELECT DISTINCT ON (m.skill_id)
           m.skill_id AS concept_id,
           src.skill_id AS source_skill_id, src.level AS source_level,
           m.overall_similarity, m.learning_action,
           sc.code AS source_construct_code, tc.code AS target_construct_code
    FROM skill_similarity_mappings m
    JOIN programming_concepts pc ON pc.id = m.skill_id
    JOIN src ON src.language = m.source_language AND src.level >= pc.level
    JOIN constructs tc ON tc.id = m.target_construct_id
    LEFT JOIN constructs sc ON sc.id = m.source_construct_id
    WHERE m.target_language = @target_language
    ORDER BY m.skill_id, m.overall_similarity DESC, src.level DESC, src.skill_id ASC
)
SELECT c.id, c.name, c.description, c.level, c.category, c.parent_id,
       c.catalogue, c.supported, c.learning_order,
       best.source_skill_id, best.source_level, best.overall_similarity,
       best.learning_action, best.source_construct_code, best.target_construct_code
FROM programming_concepts c
LEFT JOIN best ON best.concept_id = c.id
WHERE (@include_all::boolean OR c.supported && @applicable_slugs::text[]);


-- name: ListConceptPrerequisites :many
-- Every prerequisite edge. The service keeps the edges inside its result.
SELECT concept_id, prerequisite_concept_id AS prerequisite_id
FROM concept_prerequisites;

-- name: ListSkillChain :many
-- The language slugs of a skill and all its ancestors.
WITH RECURSIVE chain AS (
    SELECT s.id, s.parent_id, s.language_slug FROM skills s WHERE s.id = $1
    UNION
    SELECT p.id, p.parent_id, p.language_slug
    FROM chain c JOIN skills p ON p.id = c.parent_id
)
SELECT DISTINCT language_slug::text AS language_slug
FROM chain
WHERE language_slug IS NOT NULL;

-- name: CountUserSkills :one
SELECT count(*) FROM user_skills WHERE user_id = $1;
