-- Set-based queries used by the catalogue seeder (features/concepts/seeds).
--
-- Conventions:
--   * Every query takes parallel arrays and is parameterized.
--   * Upserts guard their UPDATE with IS DISTINCT FROM, so an unchanged row is
--     not written and its updated_at trigger does not fire.
--   * Upserts that feed code-to-ID translation return one row per input key,
--     with inserted and changed flags (changed = inserted or updated): the CTE rows from the write are combined with the
--     unchanged rows read from the table.
--   * ID arrays use 0 for "no value" (identity IDs start at 1), because sqlc
--     maps bigint[] to []int64, which cannot hold NULL.

-- name: UpsertConstructs :many
WITH input AS (
    SELECT DISTINCT ON (code) code, language, name, description
    FROM (SELECT (@codes::text[])[g.i] AS code, (@languages::text[])[g.i] AS language, (@names::text[])[g.i] AS name, (@descriptions::text[])[g.i] AS description FROM generate_series(1, cardinality(@codes::text[])) AS g(i)) AS t
    ORDER BY code
),
written AS (
    INSERT INTO constructs (code, language, name, description)
    SELECT code, language, name, description FROM input
    ON CONFLICT (code) DO UPDATE
    SET language    = EXCLUDED.language,
        name        = EXCLUDED.name,
        description = EXCLUDED.description
    WHERE (constructs.language, constructs.name, constructs.description)
        IS DISTINCT FROM (EXCLUDED.language, EXCLUDED.name, EXCLUDED.description)
    RETURNING id, code, (xmax = 0) AS inserted
)
SELECT w.code::text AS code, w.id::bigint AS id, w.inserted::boolean AS inserted, true AS changed
FROM written w
UNION ALL
SELECT c.code, c.id, false, false
FROM constructs c
JOIN input i ON i.code = c.code
WHERE NOT EXISTS (SELECT 1 FROM written w WHERE w.id = c.id);

-- name: UpsertConceptsBase :many
-- Does not touch parent_id; SetConceptParents runs after every concept exists.
-- supported_lists holds each concept's supported slugs joined with commas.
WITH input AS (
    SELECT DISTINCT ON (code) code, name, slug, description, level, category,
           catalogue, string_to_array(supported_list, ',')::text[] AS supported, learning_order
    FROM (SELECT (@codes::text[])[g.i] AS code, (@names::text[])[g.i] AS name, (@slugs::text[])[g.i] AS slug, (@descriptions::text[])[g.i] AS description, (@levels::text[])[g.i] AS level, (@categories::text[])[g.i] AS category, (@catalogues::text[])[g.i] AS catalogue, (@supported_lists::text[])[g.i] AS supported_list, (@learning_orders::int[])[g.i] AS learning_order FROM generate_series(1, cardinality(@codes::text[])) AS g(i)) AS t
    ORDER BY code
),
written AS (
    INSERT INTO programming_concepts (code, name, slug, description, level, category, catalogue, supported, learning_order)
    SELECT code, name, slug, description, level::concept_level, category, catalogue, supported, learning_order FROM input
    ON CONFLICT (code) DO UPDATE
    SET name           = EXCLUDED.name,
        slug           = EXCLUDED.slug,
        description    = EXCLUDED.description,
        level          = EXCLUDED.level,
        category       = EXCLUDED.category,
        catalogue      = EXCLUDED.catalogue,
        supported      = EXCLUDED.supported,
        learning_order = EXCLUDED.learning_order
    WHERE (programming_concepts.name, programming_concepts.slug, programming_concepts.description,
           programming_concepts.level, programming_concepts.category, programming_concepts.catalogue,
           programming_concepts.supported, programming_concepts.learning_order)
        IS DISTINCT FROM (EXCLUDED.name, EXCLUDED.slug, EXCLUDED.description,
                          EXCLUDED.level, EXCLUDED.category, EXCLUDED.catalogue,
                          EXCLUDED.supported, EXCLUDED.learning_order)
    RETURNING id, code, (xmax = 0) AS inserted
)
SELECT w.code::text AS code, w.id::bigint AS id, w.inserted::boolean AS inserted, true AS changed
FROM written w
UNION ALL
SELECT c.code, c.id, false, false
FROM programming_concepts c
JOIN input i ON i.code = c.code
WHERE NOT EXISTS (SELECT 1 FROM written w WHERE w.id = c.id);
-- name: SetConceptParents :execrows
-- A parent_ids entry of 0 means "no parent".
UPDATE programming_concepts AS c
SET parent_id = NULLIF(t.parent_id, 0)
FROM (SELECT (@ids::bigint[])[g.i] AS id, (@parent_ids::bigint[])[g.i] AS parent_id FROM generate_series(1, cardinality(@ids::bigint[])) AS g(i)) AS t
WHERE c.id = t.id
  AND c.parent_id IS DISTINCT FROM NULLIF(t.parent_id, 0);

-- name: UpsertTags :many
WITH input AS (
    SELECT DISTINCT n AS name FROM unnest(@names::text[]) AS n
),
written AS (
    INSERT INTO tags (name)
    SELECT name FROM input
    ON CONFLICT (name) DO NOTHING
    RETURNING id, name
)
SELECT w.name::text AS name, w.id::bigint AS id, true AS inserted, true AS changed
FROM written w
UNION ALL
SELECT t.name, t.id, false, false
FROM tags t
JOIN input i ON i.name = t.name
WHERE NOT EXISTS (SELECT 1 FROM written w WHERE w.id = t.id);

-- name: UpdateObjectives :execrows
-- (concept_id, position) is a DEFERRABLE unique constraint, which ON CONFLICT
-- cannot use as an arbiter, so objectives are written as an update of changed
-- rows followed by an insert of missing rows.
UPDATE concept_learning_objectives AS o
SET objective = t.objective
FROM (SELECT (@concept_ids::bigint[])[g.i] AS concept_id, (@positions::int[])[g.i] AS position, (@objectives::text[])[g.i] AS objective FROM generate_series(1, cardinality(@concept_ids::bigint[])) AS g(i)) AS t
WHERE o.concept_id = t.concept_id
  AND o.position = t.position
  AND o.objective IS DISTINCT FROM t.objective;

-- name: InsertObjectives :execrows
INSERT INTO concept_learning_objectives (concept_id, position, objective)
SELECT concept_id, position, objective
FROM (SELECT (@concept_ids::bigint[])[g.i] AS concept_id, (@positions::int[])[g.i] AS position, (@objectives::text[])[g.i] AS objective FROM generate_series(1, cardinality(@concept_ids::bigint[])) AS g(i)) AS t
WHERE NOT EXISTS (
    SELECT 1 FROM concept_learning_objectives o
    WHERE o.concept_id = t.concept_id AND o.position = t.position
);

-- name: DeleteStaleObjectives :execrows
-- scope_concept_ids lists every kept concept; keep_* is the set of
-- (concept_id, position) pairs that must remain.
DELETE FROM concept_learning_objectives o
WHERE o.concept_id = ANY(@scope_concept_ids::bigint[])
  AND NOT EXISTS (
      SELECT 1
      FROM (SELECT (@keep_concept_ids::bigint[])[g.i] AS concept_id, (@keep_positions::int[])[g.i] AS position FROM generate_series(1, cardinality(@keep_concept_ids::bigint[])) AS g(i)) AS k
      WHERE k.concept_id = o.concept_id AND k.position = o.position
  );

-- name: InsertPrerequisites :execrows
INSERT INTO concept_prerequisites (concept_id, prerequisite_concept_id)
SELECT concept_id, prerequisite_concept_id
FROM (SELECT (@concept_ids::bigint[])[g.i] AS concept_id, (@prerequisite_ids::bigint[])[g.i] AS prerequisite_concept_id FROM generate_series(1, cardinality(@concept_ids::bigint[])) AS g(i)) AS t
ON CONFLICT DO NOTHING;

-- name: DeleteStalePrerequisites :execrows
DELETE FROM concept_prerequisites p
WHERE p.concept_id = ANY(@scope_concept_ids::bigint[])
  AND NOT EXISTS (
      SELECT 1
      FROM (SELECT (@keep_concept_ids::bigint[])[g.i] AS concept_id, (@keep_prerequisite_ids::bigint[])[g.i] AS prerequisite_concept_id FROM generate_series(1, cardinality(@keep_concept_ids::bigint[])) AS g(i)) AS k
      WHERE k.concept_id = p.concept_id AND k.prerequisite_concept_id = p.prerequisite_concept_id
  );

-- name: InsertRelated :execrows
INSERT INTO concept_related_concepts (concept_id, related_concept_id)
SELECT concept_id, related_concept_id
FROM (SELECT (@concept_ids::bigint[])[g.i] AS concept_id, (@related_ids::bigint[])[g.i] AS related_concept_id FROM generate_series(1, cardinality(@concept_ids::bigint[])) AS g(i)) AS t
ON CONFLICT DO NOTHING;

-- name: DeleteStaleRelated :execrows
DELETE FROM concept_related_concepts r
WHERE r.concept_id = ANY(@scope_concept_ids::bigint[])
  AND NOT EXISTS (
      SELECT 1
      FROM (SELECT (@keep_concept_ids::bigint[])[g.i] AS concept_id, (@keep_related_ids::bigint[])[g.i] AS related_concept_id FROM generate_series(1, cardinality(@keep_concept_ids::bigint[])) AS g(i)) AS k
      WHERE k.concept_id = r.concept_id AND k.related_concept_id = r.related_concept_id
  );

-- name: InsertConceptTags :execrows
INSERT INTO concept_tags (concept_id, tag_id)
SELECT concept_id, tag_id
FROM (SELECT (@concept_ids::bigint[])[g.i] AS concept_id, (@tag_ids::bigint[])[g.i] AS tag_id FROM generate_series(1, cardinality(@concept_ids::bigint[])) AS g(i)) AS t
ON CONFLICT DO NOTHING;

-- name: DeleteStaleConceptTags :execrows
DELETE FROM concept_tags ct
WHERE ct.concept_id = ANY(@scope_concept_ids::bigint[])
  AND NOT EXISTS (
      SELECT 1
      FROM (SELECT (@keep_concept_ids::bigint[])[g.i] AS concept_id, (@keep_tag_ids::bigint[])[g.i] AS tag_id FROM generate_series(1, cardinality(@keep_concept_ids::bigint[])) AS g(i)) AS k
      WHERE k.concept_id = ct.concept_id AND k.tag_id = ct.tag_id
  );

-- name: UpsertMappings :many
-- source_construct_ids and target_construct_ids use 0 for "no construct"
-- (Empty_Mapping or null source). Scores are float8 and rounded to
-- numeric(4,3) on insert. Returns the ID of every input row, changed or not.
WITH input AS (
    SELECT DISTINCT ON (skill_id, source_language, target_language, source_construct_id, target_construct_id)
        skill_id,
        source_language,
        target_language,
        NULLIF(source_construct_id, 0)::bigint AS source_construct_id,
        NULLIF(target_construct_id, 0)::bigint AS target_construct_id,
        round(scores_purpose::numeric, 3)::numeric(4, 3)     AS scores_purpose,
        round(scores_syntax::numeric, 3)::numeric(4, 3)      AS scores_syntax,
        round(scores_semantics::numeric, 3)::numeric(4, 3)   AS scores_semantics,
        round(scores_behaviour::numeric, 3)::numeric(4, 3)   AS scores_behaviour,
        round(scores_memory::numeric, 3)::numeric(4, 3)      AS scores_memory,
        round(scores_type_system::numeric, 3)::numeric(4, 3) AS scores_type_system,
        round(scores_runtime::numeric, 3)::numeric(4, 3)     AS scores_runtime,
        round(overall_similarity::numeric, 3)::numeric(4, 3) AS overall_similarity,
        relationship::similarity_relationship AS relationship,
        learning_action::learning_action      AS learning_action
    FROM (SELECT (@skill_ids::bigint[])[g.i] AS skill_id, (@source_languages::text[])[g.i] AS source_language, (@target_languages::text[])[g.i] AS target_language, (@source_construct_ids::bigint[])[g.i] AS source_construct_id, (@target_construct_ids::bigint[])[g.i] AS target_construct_id, (@scores_purpose::float8[])[g.i] AS scores_purpose, (@scores_syntax::float8[])[g.i] AS scores_syntax, (@scores_semantics::float8[])[g.i] AS scores_semantics, (@scores_behaviour::float8[])[g.i] AS scores_behaviour, (@scores_memory::float8[])[g.i] AS scores_memory, (@scores_type_system::float8[])[g.i] AS scores_type_system, (@scores_runtime::float8[])[g.i] AS scores_runtime, (@overall_similarities::float8[])[g.i] AS overall_similarity, (@relationships::text[])[g.i] AS relationship, (@learning_actions::text[])[g.i] AS learning_action FROM generate_series(1, cardinality(@skill_ids::bigint[])) AS g(i)) AS t
    ORDER BY skill_id, source_language, target_language, source_construct_id, target_construct_id
),
written AS (
    INSERT INTO skill_similarity_mappings (
        skill_id, source_language, target_language, source_construct_id, target_construct_id,
        scores_purpose, scores_syntax, scores_semantics, scores_behaviour, scores_memory,
        scores_type_system, scores_runtime, overall_similarity, relationship, learning_action
    )
    SELECT
        skill_id, source_language, target_language, source_construct_id, target_construct_id,
        scores_purpose, scores_syntax, scores_semantics, scores_behaviour, scores_memory,
        scores_type_system, scores_runtime, overall_similarity, relationship, learning_action
    FROM input
    ON CONFLICT (
        skill_id, source_language, target_language,
        COALESCE(source_construct_id, 0), COALESCE(target_construct_id, 0)
    ) DO UPDATE
    SET scores_purpose     = EXCLUDED.scores_purpose,
        scores_syntax      = EXCLUDED.scores_syntax,
        scores_semantics   = EXCLUDED.scores_semantics,
        scores_behaviour   = EXCLUDED.scores_behaviour,
        scores_memory      = EXCLUDED.scores_memory,
        scores_type_system = EXCLUDED.scores_type_system,
        scores_runtime     = EXCLUDED.scores_runtime,
        overall_similarity = EXCLUDED.overall_similarity,
        relationship       = EXCLUDED.relationship,
        learning_action    = EXCLUDED.learning_action
    WHERE (
        skill_similarity_mappings.scores_purpose, skill_similarity_mappings.scores_syntax,
        skill_similarity_mappings.scores_semantics, skill_similarity_mappings.scores_behaviour,
        skill_similarity_mappings.scores_memory, skill_similarity_mappings.scores_type_system,
        skill_similarity_mappings.scores_runtime, skill_similarity_mappings.overall_similarity,
        skill_similarity_mappings.relationship, skill_similarity_mappings.learning_action
    ) IS DISTINCT FROM (
        EXCLUDED.scores_purpose, EXCLUDED.scores_syntax, EXCLUDED.scores_semantics,
        EXCLUDED.scores_behaviour, EXCLUDED.scores_memory, EXCLUDED.scores_type_system,
        EXCLUDED.scores_runtime, EXCLUDED.overall_similarity,
        EXCLUDED.relationship, EXCLUDED.learning_action
    )
    RETURNING id, (xmax = 0) AS inserted
)
SELECT w.id::bigint AS id, w.inserted::boolean AS inserted, true AS changed
FROM written w
UNION ALL
SELECT m.id, false, false
FROM skill_similarity_mappings m
JOIN input i
  ON  i.skill_id = m.skill_id
  AND i.source_language = m.source_language
  AND i.target_language = m.target_language
  AND COALESCE(i.source_construct_id, 0) = COALESCE(m.source_construct_id, 0)
  AND COALESCE(i.target_construct_id, 0) = COALESCE(m.target_construct_id, 0)
WHERE NOT EXISTS (SELECT 1 FROM written w WHERE w.id = m.id);

-- name: DeleteStaleMappings :execrows
DELETE FROM skill_similarity_mappings
WHERE id <> ALL(@kept_ids::bigint[]);

-- name: DetachRemovedConcepts :execrows
-- Clears parent_id of concepts that are about to be deleted, so the RESTRICT
-- self-reference cannot block the delete.
UPDATE programming_concepts
SET parent_id = NULL
WHERE code <> ALL(@codes::text[])
  AND parent_id IS NOT NULL;

-- name: DeleteRemovedConcepts :execrows
DELETE FROM programming_concepts
WHERE code <> ALL(@codes::text[]);

-- name: DeleteUnusedTags :execrows
DELETE FROM tags t
WHERE NOT EXISTS (SELECT 1 FROM concept_tags ct WHERE ct.tag_id = t.id);

-- name: DeleteRemovedConstructs :execrows
DELETE FROM constructs
WHERE code <> ALL(@codes::text[]);
-- name: UpsertConceptSnippets :many
-- One row per (concept, language). Only inserted or changed rows are returned
-- (inserted = false means updated), so an unchanged re-run writes nothing.
WITH input AS (
    SELECT (@concept_ids::bigint[])[g.i] AS concept_id, (@languages::text[])[g.i] AS language,
           (@codes::text[])[g.i] AS code, (@descriptions::text[])[g.i] AS description
    FROM generate_series(1, cardinality(@concept_ids::bigint[])) AS g(i)
)
INSERT INTO concept_snippets (concept_id, language, code, description)
SELECT concept_id, language, code, description FROM input
ON CONFLICT (concept_id, language) DO UPDATE
SET code = EXCLUDED.code, description = EXCLUDED.description
WHERE (concept_snippets.code, concept_snippets.description) IS DISTINCT FROM (EXCLUDED.code, EXCLUDED.description)
RETURNING concept_id, language, (xmax = 0) AS inserted;
-- name: DeleteStaleConceptSnippets :execrows
-- Deletes the snippets of the scoped concepts that are not in the kept
-- (concept, language) pairs, for example a language removed from snippets.json.
DELETE FROM concept_snippets s
WHERE s.concept_id = ANY(@scope_concept_ids::bigint[])
  AND NOT EXISTS (
      SELECT 1
      FROM generate_series(1, cardinality(@keep_concept_ids::bigint[])) AS g(i)
      WHERE (@keep_concept_ids::bigint[])[g.i] = s.concept_id
        AND (@keep_languages::text[])[g.i] = s.language
  );
