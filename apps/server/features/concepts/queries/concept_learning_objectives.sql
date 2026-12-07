-- name: AddConceptLearningObjective :one
INSERT INTO concept_learning_objectives (concept_id, objective, position)
VALUES (
    @concept_id,
    @objective,
    (SELECT COALESCE(MAX(position) + 1, 0) FROM concept_learning_objectives WHERE concept_id = @concept_id)
)
RETURNING *;

-- name: AddConceptLearningObjectives :exec
INSERT INTO concept_learning_objectives (concept_id, objective, position)
SELECT @concept_id::bigint, o.objective, (o.ordinality - 1)::int
FROM unnest(@objectives::text[]) WITH ORDINALITY AS o(objective, ordinality);

-- name: UpdateConceptLearningObjective :one
UPDATE concept_learning_objectives
SET objective = @objective, position = @position
WHERE id = @id
RETURNING *;

-- name: DeleteConceptLearningObjective :execrows
DELETE FROM concept_learning_objectives WHERE id = @id;

-- name: DeleteConceptLearningObjectives :execrows
DELETE FROM concept_learning_objectives WHERE concept_id = @concept_id;

-- name: ListConceptLearningObjectives :many
SELECT * FROM concept_learning_objectives
WHERE concept_id = @concept_id
ORDER BY position;
