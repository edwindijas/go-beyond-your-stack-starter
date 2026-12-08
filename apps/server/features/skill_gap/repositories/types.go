// Package repositories is the data access layer of the skill_gap feature.
package repositories

import "errors"

// ErrSkillNotFound is returned when a skill id does not exist.
var ErrSkillNotFound = errors.New("skill not found")

// Level is a concept level or a user's skill level. The ordering matches the
// concept_level enum in the database.
type Level string

// Level values.
const (
	LevelBasic        Level = "basic"
	LevelIntermediate Level = "intermediate"
	LevelAdvanced     Level = "advanced"
)

// Rank returns 1 (basic), 2 (intermediate) or 3 (advanced). Any other value
// ranks 0, which covers nothing.
func (l Level) Rank() int {
	switch l {
	case LevelBasic:
		return 1
	case LevelIntermediate:
		return 2
	case LevelAdvanced:
		return 3
	default:
		return 0
	}
}

// Status is the learning status of a concept for the user.
type Status string

// Status values.
const (
	StatusNew              Status = "new"
	StatusAdaptAndFillGaps Status = "adapt_and_fill_gaps"
	StatusIgnore           Status = "ignore"
)

// LearningAction is the action stored on a similarity mapping row.
type LearningAction string

// LearningAction values.
const (
	ActionIgnore           LearningAction = "ignore"
	ActionAdapt            LearningAction = "adapt"
	ActionAdaptAndFillGaps LearningAction = "adapt_and_fill_gaps"
	ActionReview           LearningAction = "review"
	ActionNew              LearningAction = "new"
)

// SkillRef is a skill with its optional language slug.
type SkillRef struct {
	ID           int64
	Name         string
	LanguageSlug *string
}

// SourceSkill is a skill (owned or inherited) that has a language slug, with
// the level the user holds it at.
type SourceSkill struct {
	SkillID      int64
	SkillName    string
	LanguageSlug string
	Level        Level
}

// SourceLanguage is one language the user knows: the resolved entry for a slug.
type SourceLanguage struct {
	Slug      string
	Level     Level
	SkillID   int64
	SkillName string
}

// CandidateInput is the input of ListConceptCandidates.
type CandidateInput struct {
	TargetLanguage string
	// Sources has one entry per language; the target language is excluded.
	Sources []SourceLanguage
}

// ConceptRow is one concept with its best candidate, if any.
type ConceptRow struct {
	ID          int64
	Name        string
	Description string
	Level       Level
	Category    string
	ParentID    *int64
	// Candidate is nil when no mapping row qualified.
	Candidate *Candidate
}

// Candidate is the best mapping row for a concept.
type Candidate struct {
	SourceSkillID   int64
	SourceLevel     Level
	Similarity      float64
	Action          LearningAction
	SourceConstruct *string
	TargetConstruct string
}
