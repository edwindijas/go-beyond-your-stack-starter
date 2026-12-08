// Package services holds the business rules of the skill_gap feature.
package services

import (
	"sort"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

// resolveSources returns one entry per language slug. For each slug it keeps
// the skill with the highest level, and on a tie the lowest skill id. The
// result is sorted by slug, so the input order does not matter.
func resolveSources(skills []repositories.SourceSkill) []repositories.SourceLanguage {
	best := make(map[string]repositories.SourceSkill, len(skills))
	for _, s := range skills {
		cur, ok := best[s.LanguageSlug]
		if !ok || s.Level.Rank() > cur.Level.Rank() ||
			(s.Level.Rank() == cur.Level.Rank() && s.SkillID < cur.SkillID) {
			best[s.LanguageSlug] = s
		}
	}

	out := make([]repositories.SourceLanguage, 0, len(best))
	for slug, s := range best {
		out = append(out, repositories.SourceLanguage{
			Slug:      slug,
			Level:     s.Level,
			SkillID:   s.SkillID,
			SkillName: s.SkillName,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slug < out[j].Slug })
	return out
}

// statusFor folds a mapping learning action into a learning status.
// Unknown actions are treated as new.
func statusFor(action repositories.LearningAction) repositories.Status {
	switch action {
	case repositories.ActionIgnore:
		return repositories.StatusIgnore
	case repositories.ActionAdapt, repositories.ActionAdaptAndFillGaps:
		return repositories.StatusAdaptAndFillGaps
	default:
		return repositories.StatusNew
	}
}
