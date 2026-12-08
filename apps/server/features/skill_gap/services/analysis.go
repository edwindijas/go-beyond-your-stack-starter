package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

// Errors returned by Analyze.
var (
	// ErrUnauthorized means the context carries no user id.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrTargetNoLanguage means the target skill has no language slug.
	ErrTargetNoLanguage = errors.New("target skill has no language")
)

// Service computes skill gap analyses.
type Service struct {
	repo repositories.Repository
}

// New returns a Service backed by repo.
func New(repo repositories.Repository) *Service {
	return &Service{repo: repo}
}

// TargetSkill identifies the analysed skill.
type TargetSkill struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"`
}

// Counts is a tally of concepts per status.
type Counts struct {
	Total            int `json:"total"`
	New              int `json:"new"`
	AdaptAndFillGaps int `json:"adapt_and_fill_gaps"`
	Ignore           int `json:"ignore"`
}

// Levels holds the counts per concept level.
type Levels struct {
	Basic        Counts `json:"basic"`
	Intermediate Counts `json:"intermediate"`
	Advanced     Counts `json:"advanced"`
}

// SourceSkillInfo is the skill a concept's status is based on.
type SourceSkillInfo struct {
	ID    int64              `json:"id"`
	Name  string             `json:"name"`
	Level repositories.Level `json:"level"`
}

// Source describes where a concept's status comes from. Similarity and the
// constructs are nil when the concept is covered by the user's own target skill.
type Source struct {
	Skill           SourceSkillInfo `json:"skill"`
	Similarity      *float64        `json:"similarity"`
	SourceConstruct *string         `json:"source_construct"`
	TargetConstruct *string         `json:"target_construct"`
}

// ConceptResult is one classified concept.
type ConceptResult struct {
	ID             int64               `json:"id"`
	Name           string              `json:"name"`
	Description    string              `json:"description"`
	Level          repositories.Level  `json:"level"`
	Category       string              `json:"category"`
	ParentID       *int64              `json:"parent_id"`
	LearningStatus repositories.Status `json:"learning_status"`
	Explanation    string              `json:"explanation"`
	// Source is nil when no source skill applies.
	Source *Source `json:"source"`
}

// Analysis is the result of Analyze.
type Analysis struct {
	TargetSkill TargetSkill     `json:"target_skill"`
	Summary     Counts          `json:"summary"`
	Levels      Levels          `json:"levels"`
	Concepts    []ConceptResult `json:"concepts"`
}

// Analyze classifies every programming concept for the signed-in user and the
// given target skill.
func (s *Service) Analyze(ctx context.Context, targetSkillID int64) (Analysis, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return Analysis{}, ErrUnauthorized
	}
	target, err := s.repo.GetSkill(ctx, targetSkillID)
	if err != nil {
		return Analysis{}, fmt.Errorf("load target skill: %w", err)
	}
	if target.LanguageSlug == nil || *target.LanguageSlug == "" {
		return Analysis{}, ErrTargetNoLanguage
	}
	language := *target.LanguageSlug

	skills, err := s.repo.ListSourceSkills(ctx, userID)
	if err != nil {
		return Analysis{}, fmt.Errorf("load source skills: %w", err)
	}
	var own *repositories.SourceLanguage
	var others []repositories.SourceLanguage
	for _, src := range resolveSources(skills) {
		if src.Slug == language {
			src := src
			own = &src
			continue
		}
		others = append(others, src)
	}

	rows, err := s.repo.ListConceptCandidates(ctx, repositories.CandidateInput{
		TargetLanguage: language,
		Sources:        others,
		// The concept filter arrives with the optional target.
		IncludeAll: true,
	})
	if err != nil {
		return Analysis{}, fmt.Errorf("load concept candidates: %w", err)
	}

	byID := make(map[int64]repositories.SourceLanguage, len(others))
	for _, src := range others {
		byID[src.SkillID] = src
	}
	maxOther := 0
	for _, src := range others {
		if r := src.Level.Rank(); r > maxOther {
			maxOther = r
		}
	}

	concepts := make([]ConceptResult, 0, len(rows))
	for _, row := range rows {
		concepts = append(concepts, classify(row, own, byID, maxOther, target.Name))
	}
	sort.SliceStable(concepts, func(i, j int) bool {
		a, b := concepts[i], concepts[j]
		if a.Level.Rank() != b.Level.Rank() {
			return a.Level.Rank() < b.Level.Rank()
		}
		if a.Category != b.Category {
			return a.Category < b.Category
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})

	summary, levels := summarise(concepts)
	return Analysis{
		TargetSkill: TargetSkill{ID: target.ID, Name: target.Name, Language: language},
		Summary:     summary,
		Levels:      levels,
		Concepts:    concepts,
	}, nil
}

// classify decides the status of one concept. The user's own target skill
// takes precedence when its level covers the concept. Otherwise the selected
// candidate decides, and a concept without candidate is new. sources maps a
// skill id to its resolved entry, and maxSourceRank is the highest level rank
// among the mapping sources (0 when there are none).
func classify(
	row repositories.ConceptRow,
	own *repositories.SourceLanguage,
	sources map[int64]repositories.SourceLanguage,
	maxSourceRank int,
	targetName string,
) ConceptResult {
	res := ConceptResult{
		ID:          row.ID,
		Name:        row.Name,
		Description: row.Description,
		Level:       row.Level,
		Category:    row.Category,
		ParentID:    row.ParentID,
	}

	if own != nil && own.Level.Rank() >= row.Level.Rank() && row.Level.Rank() > 0 {
		res.LearningStatus = repositories.StatusIgnore
		res.Explanation = explainOwn(targetName, own.Level)
		res.Source = &Source{Skill: SourceSkillInfo{ID: own.SkillID, Name: own.SkillName, Level: own.Level}}
		return res
	}

	if row.Candidate == nil {
		res.LearningStatus = repositories.StatusNew
		res.Explanation = explainNone(row.Level, len(sources) > 0 && maxSourceRank < row.Level.Rank())
		return res
	}

	c := row.Candidate
	res.LearningStatus = statusFor(c.Action)
	srcName := sources[c.SourceSkillID].SkillName
	res.Explanation = explainCandidate(c, srcName, targetName)
	target := c.TargetConstruct
	sim := c.Similarity
	res.Source = &Source{
		Skill:           SourceSkillInfo{ID: c.SourceSkillID, Name: srcName, Level: c.SourceLevel},
		Similarity:      &sim,
		SourceConstruct: c.SourceConstruct,
		TargetConstruct: &target,
	}
	return res
}

// percent rounds a 0..1 similarity to a whole percentage.
func percent(sim float64) int {
	return int(math.Round(sim * 100))
}

// explainCandidate writes the explanation for a concept with a selected candidate.
func explainCandidate(c *repositories.Candidate, source, target string) string {
	pct := percent(c.Similarity)
	switch c.Action {
	case repositories.ActionIgnore:
		return fmt.Sprintf("You know %s at %s level. It is %d%% similar to %s for this concept, so you can skip it.",
			source, c.SourceLevel, pct, target)
	case repositories.ActionAdapt, repositories.ActionAdaptAndFillGaps:
		return fmt.Sprintf("You know %s at %s level, which is %d%% similar to %s for this concept. You still need to learn how %s does it.",
			source, c.SourceLevel, pct, target, target)
	case repositories.ActionReview:
		return fmt.Sprintf("You know %s at %s level, which looks similar (%d%%), but the concept differs enough in %s that you should learn it again.",
			source, c.SourceLevel, pct, target)
	default:
		return fmt.Sprintf("You know %s at %s level, but it is only %d%% similar to %s for this concept, so treat it as new.",
			source, c.SourceLevel, pct, target)
	}
}

// explainOwn writes the explanation for a concept covered by the user's own target skill.
func explainOwn(target string, level repositories.Level) string {
	return fmt.Sprintf("You already know %s at %s level, which covers this concept.", target, level)
}

// explainNone writes the explanation for a concept without candidate.
// capExcluded is true when every mapping source is below the concept level.
func explainNone(level repositories.Level, capExcluded bool) string {
	if capExcluded {
		return fmt.Sprintf("Your skills do not cover %s concepts yet, so this is new.", level)
	}
	return "No applicable knowledge was found, so this is new."
}

// summarise tallies the concepts overall and per concept level.
func summarise(concepts []ConceptResult) (Counts, Levels) {
	var total Counts
	var levels Levels
	for _, c := range concepts {
		var bucket *Counts
		switch c.Level {
		case repositories.LevelBasic:
			bucket = &levels.Basic
		case repositories.LevelIntermediate:
			bucket = &levels.Intermediate
		case repositories.LevelAdvanced:
			bucket = &levels.Advanced
		}
		add(&total, c.LearningStatus)
		if bucket != nil {
			add(bucket, c.LearningStatus)
		}
	}
	return total, levels
}

func add(c *Counts, st repositories.Status) {
	c.Total++
	switch st {
	case repositories.StatusIgnore:
		c.Ignore++
	case repositories.StatusAdaptAndFillGaps:
		c.AdaptAndFillGaps++
	default:
		c.New++
	}
}
