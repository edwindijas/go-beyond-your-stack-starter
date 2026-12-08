package app

import (
	"context"
	"errors"

	laservices "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant/services"
	lpservices "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/services"
)

// taskReader is the part of the learning_paths service the adapter uses.
type taskReader interface {
	GetTaskOverview(ctx context.Context, pathID, taskID int64) (lpservices.TaskOverview, error)
	GetOverview(ctx context.Context, pathID int64) (lpservices.Overview, error)
}

// assistantTaskSource feeds the learning_assistant feature from the
// learning_paths service, so the two features do not import each other. It
// reuses GetTaskOverview, which checks that the path is the caller's and that
// the task is not locked, instead of repeating that logic.
type assistantTaskSource struct {
	tasks taskReader
}

// LearningContext returns the task, concept and path of a task the caller may
// open. Errors are mapped to the learning_assistant sentinels.
func (s assistantTaskSource) LearningContext(ctx context.Context, pathID, taskID int64) (laservices.LearningContext, error) {
	t, err := s.tasks.GetTaskOverview(ctx, pathID, taskID)
	if err != nil {
		return laservices.LearningContext{}, mapTaskError(err)
	}
	lc := laservices.LearningContext{
		PathID:             pathID,
		TaskID:             taskID,
		ConceptName:        t.Task.Concept.Name,
		ConceptDescription: t.Task.Concept.Description,
		ConceptLevel:       t.Task.Concept.Level,
		SkillName:          t.Path.Name,
		PathLanguage:       t.Path.Language,
	}
	if d := t.Task.Definition; d != nil {
		lc.TaskTitle = d.Title
		lc.TaskType = d.Type
		lc.TaskDifficulty = d.Difficulty
		lc.TaskDescription = d.Description
		lc.Instructions = d.Question
		lc.ExpectedOutcome = d.ExpectedOutcome
		lc.Hints = d.Hints
		lc.Languages = d.Languages
		lc.ReferenceLanguage = d.ReferenceLanguage
	}
	// The learner's level comes from the skill gap analysis. It is nice to
	// have, so a failure leaves it empty instead of failing the chat.
	if ov, err := s.tasks.GetOverview(ctx, pathID); err == nil {
		lc.SkillLevel = ov.Gap.CurrentLevel
	}
	return lc, nil
}

// mapTaskError converts learning_paths errors to the learning_assistant ones.
// A path that is not the caller's gives the same error as a missing task.
func mapTaskError(err error) error {
	var locked *lpservices.TaskLockedError
	switch {
	case errors.As(err, &locked):
		return &laservices.TaskLockedError{CurrentTaskID: locked.CurrentTaskID}
	case errors.Is(err, lpservices.ErrUnauthorized):
		return laservices.ErrUnauthorized
	case errors.Is(err, lpservices.ErrInvalidID):
		return laservices.ErrInvalidID
	case errors.Is(err, lpservices.ErrTaskNotFound), errors.Is(err, lpservices.ErrPathNotFound):
		return laservices.ErrTaskNotFound
	}
	return err
}
