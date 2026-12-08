package app

import (
	"context"
	"errors"

	lpservices "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/services"
	sgrepositories "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
	sgservices "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/services"
)

// gapAnalyzer is the part of the skill gap service the adapter uses.
type gapAnalyzer interface {
	Analyze(ctx context.Context, targetSkillID int64) (sgservices.Analysis, error)
}

// gapSource feeds the learning_paths feature from the skill gap analysis. It
// keeps the two features from importing each other.
type gapSource struct {
	analyzer gapAnalyzer
}

// MissingConceptIDs returns the ids of the concepts the user still has to
// learn for the target skill: every concept the analysis does not mark as
// ignore. The learning_paths repository orders them by learning order.
func (g gapSource) MissingConceptIDs(ctx context.Context, targetSkillID int64) ([]int64, error) {
	a, err := g.analyzer.Analyze(ctx, targetSkillID)
	switch {
	case errors.Is(err, sgrepositories.ErrSkillNotFound):
		return nil, lpservices.ErrSkillNotFound
	case errors.Is(err, sgservices.ErrTargetNoLanguage):
		return nil, lpservices.ErrTargetNoLanguage
	case errors.Is(err, sgservices.ErrUnauthorized):
		return nil, lpservices.ErrUnauthorized
	case err != nil:
		return nil, err
	}
	ids := make([]int64, 0, len(a.Concepts))
	for _, c := range a.Concepts {
		if c.LearningStatus != sgrepositories.StatusIgnore {
			ids = append(ids, c.ID)
		}
	}
	return ids, nil
}
