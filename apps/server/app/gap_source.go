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
	a, err := g.analyze(ctx, targetSkillID)
	if err != nil {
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

// analyze runs the skill gap analysis and maps its errors to the
// learning_paths sentinels. Unknown errors pass through.
func (g gapSource) analyze(ctx context.Context, targetSkillID int64) (sgservices.Analysis, error) {
	a, err := g.analyzer.Analyze(ctx, targetSkillID)
	switch {
	case errors.Is(err, sgrepositories.ErrSkillNotFound):
		return sgservices.Analysis{}, lpservices.ErrSkillNotFound
	case errors.Is(err, sgservices.ErrTargetNoLanguage):
		return sgservices.Analysis{}, lpservices.ErrTargetNoLanguage
	case errors.Is(err, sgservices.ErrUnauthorized):
		return sgservices.Analysis{}, lpservices.ErrUnauthorized
	case err != nil:
		return sgservices.Analysis{}, err
	}
	return a, nil
}

// Analyze returns the feature-local view of the skill gap analysis.
//
// TargetLevel is the highest level among concepts that are not ignored.
// CurrentLevel is the highest level of the user's own target skill, which the
// analysis reports as a source without similarity. Sources lists each skill the
// analysis used once, at the highest level seen, in order of first use.
// LearningAction carries the learning status, because the analysis has no
// separate action per concept. TargetSkill.Type is not known to skill_gap and
// stays empty.
func (g gapSource) Analyze(ctx context.Context, targetSkillID int64) (lpservices.GapAnalysis, error) {
	a, err := g.analyze(ctx, targetSkillID)
	if err != nil {
		return lpservices.GapAnalysis{}, err
	}
	out := lpservices.GapAnalysis{
		TargetSkill: lpservices.GapSkill{ID: a.TargetSkill.ID, Name: a.TargetSkill.Name, Language: a.TargetSkill.Language},
		Concepts:    make([]lpservices.GapConcept, 0, len(a.Concepts)),
	}
	var target, current sgrepositories.Level
	sourceIdx := map[int64]int{}
	for _, c := range a.Concepts {
		gc := lpservices.GapConcept{
			ID:             c.ID,
			Name:           c.Name,
			Description:    c.Description,
			Level:          string(c.Level),
			Category:       c.Category,
			LearningStatus: string(c.LearningStatus),
			LearningAction: string(c.LearningStatus),
			Explanation:    c.Explanation,
		}
		if c.Source != nil {
			gc.Source = &lpservices.GapConceptSource{
				SkillName:  c.Source.Skill.Name,
				SkillLevel: string(c.Source.Skill.Level),
				Similarity: c.Source.Similarity,
			}
		}
		out.Concepts = append(out.Concepts, gc)
		if c.LearningStatus != sgrepositories.StatusIgnore && c.Level.Rank() > target.Rank() {
			target = c.Level
		}
		s := c.Source
		if s == nil {
			continue
		}
		if s.Similarity == nil && s.Skill.Level.Rank() > current.Rank() {
			current = s.Skill.Level
		}
		if i, ok := sourceIdx[s.Skill.ID]; ok {
			if s.Skill.Level.Rank() > sgrepositories.Level(out.Sources[i].Level).Rank() {
				out.Sources[i].Level = string(s.Skill.Level)
			}
			continue
		}
		sourceIdx[s.Skill.ID] = len(out.Sources)
		out.Sources = append(out.Sources, lpservices.GapSourceSkill{Name: s.Skill.Name, Level: string(s.Skill.Level)})
	}
	out.TargetLevel = string(target)
	out.CurrentLevel = string(current)
	return out, nil
}
