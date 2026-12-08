// Package fakerepo is an in-memory skill_gap Repository for service tests. It
// also holds a Go reference implementation of the candidate selection, which
// the database tests compare the SQL against.
package fakerepo

import (
	"context"
	"sort"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

// Skill is a row of the skills table.
type Skill struct {
	ID           int64
	Name         string
	ParentID     *int64
	LanguageSlug *string
}

// UserSkill is a row of user_skills. Locked is carried but never used.
type UserSkill struct {
	UserID  string
	SkillID int64
	Level   repositories.Level
	Locked  bool
}

// Mapping is a skill_similarity_mappings row. A nil TargetConstruct models a
// row with no target construct.
type Mapping struct {
	ConceptID       int64
	SourceLanguage  string
	TargetLanguage  string
	Similarity      float64
	Action          repositories.LearningAction
	SourceConstruct *string
	TargetConstruct *string
}

// Repo implements repositories.Repository in memory. Concepts holds the
// concept rows with a nil Candidate.
type Repo struct {
	Skills     []Skill
	UserSkills []UserSkill
	Concepts   []repositories.ConceptRow
	Mappings   []Mapping
	// Prerequisites are the prerequisite edges between concepts.
	Prerequisites []repositories.Pair
	// Err, when set, is returned by every method.
	Err error
}

var _ repositories.Repository = (*Repo)(nil)

// GetSkill implements repositories.Repository.
func (r *Repo) GetSkill(_ context.Context, id int64) (repositories.SkillRef, error) {
	if r.Err != nil {
		return repositories.SkillRef{}, r.Err
	}
	for _, s := range r.Skills {
		if s.ID == id {
			return repositories.SkillRef{ID: s.ID, Name: s.Name, LanguageSlug: s.LanguageSlug}, nil
		}
	}
	return repositories.SkillRef{}, repositories.ErrSkillNotFound
}

// ListSourceSkills implements repositories.Repository. It returns the user's
// skills and their ancestors with a slug, one row per (skill, level).
func (r *Repo) ListSourceSkills(_ context.Context, userID string) ([]repositories.SourceSkill, error) {
	if r.Err != nil {
		return nil, r.Err
	}
	byID := make(map[int64]Skill, len(r.Skills))
	for _, s := range r.Skills {
		byID[s.ID] = s
	}
	type key struct {
		id    int64
		level repositories.Level
	}
	seen := map[key]bool{}
	var out []repositories.SourceSkill
	for _, us := range r.UserSkills {
		if us.UserID != userID {
			continue
		}
		visited := map[int64]bool{}
		for id := &us.SkillID; id != nil && !visited[*id]; {
			visited[*id] = true
			s, ok := byID[*id]
			if !ok {
				break
			}
			k := key{s.ID, us.Level}
			if s.LanguageSlug != nil && !seen[k] {
				seen[k] = true
				out = append(out, repositories.SourceSkill{
					SkillID: s.ID, SkillName: s.Name, LanguageSlug: *s.LanguageSlug, Level: us.Level,
				})
			}
			id = s.ParentID
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SkillID != out[j].SkillID {
			return out[i].SkillID < out[j].SkillID
		}
		return out[i].Level < out[j].Level
	})
	return out, nil
}

// ListConceptCandidates implements repositories.Repository.
func (r *Repo) ListConceptCandidates(_ context.Context, in repositories.CandidateInput) ([]repositories.ConceptRow, error) {
	if r.Err != nil {
		return nil, r.Err
	}
	return SelectCandidates(r.Concepts, r.Mappings, in), nil
}

// ListPrerequisitePairs implements repositories.Repository.
func (r *Repo) ListPrerequisitePairs(_ context.Context) ([]repositories.Pair, error) {
	if r.Err != nil {
		return nil, r.Err
	}
	return append([]repositories.Pair(nil), r.Prerequisites...), nil
}

// ListSkillChain implements repositories.Repository. It returns the slugs of
// the skill and its ancestors, sorted.
func (r *Repo) ListSkillChain(_ context.Context, skillID int64) ([]string, error) {
	if r.Err != nil {
		return nil, r.Err
	}
	byID := make(map[int64]Skill, len(r.Skills))
	for _, s := range r.Skills {
		byID[s.ID] = s
	}
	seen := map[string]bool{}
	var out []string
	visited := map[int64]bool{}
	for id := &skillID; id != nil && !visited[*id]; {
		visited[*id] = true
		s, ok := byID[*id]
		if !ok {
			break
		}
		if s.LanguageSlug != nil && !seen[*s.LanguageSlug] {
			seen[*s.LanguageSlug] = true
			out = append(out, *s.LanguageSlug)
		}
		id = s.ParentID
	}
	sort.Strings(out)
	return out, nil
}

// ListUserSkillCount implements repositories.Repository.
func (r *Repo) ListUserSkillCount(_ context.Context, userID string) (int, error) {
	if r.Err != nil {
		return 0, r.Err
	}
	n := 0
	for _, us := range r.UserSkills {
		if us.UserID == userID {
			n++
		}
	}
	return n, nil
}

// SelectCandidates is the reference implementation of the candidate selection.
// For each concept it keeps the mapping rows whose source language is one of
// in.Sources with a level at or above the concept level, whose target language
// is in.TargetLanguage and whose target construct is set. It picks the highest
// similarity, then the highest source level, then the lowest source skill id.
// Concepts whose Supported list does not overlap in.ApplicableSlugs are
// dropped unless in.IncludeAll is set. The result has one row per concept, ordered by level, category, name, id.
func SelectCandidates(concepts []repositories.ConceptRow, mappings []Mapping, in repositories.CandidateInput) []repositories.ConceptRow {
	srcByLang := make(map[string]repositories.SourceLanguage, len(in.Sources))
	for _, s := range in.Sources {
		srcByLang[s.Slug] = s
	}
	out := make([]repositories.ConceptRow, 0, len(concepts))
	for _, c := range concepts {
		if !in.IncludeAll && !overlaps(c.Supported, in.ApplicableSlugs) {
			continue
		}
		c.Candidate = nil
		var best *repositories.Candidate
		for _, m := range mappings {
			if m.ConceptID != c.ID || m.TargetLanguage != in.TargetLanguage || m.TargetConstruct == nil {
				continue
			}
			src, ok := srcByLang[m.SourceLanguage]
			if !ok || src.Level.Rank() < c.Level.Rank() {
				continue
			}
			cand := &repositories.Candidate{
				SourceSkillID:   src.SkillID,
				SourceLevel:     src.Level,
				Similarity:      m.Similarity,
				Action:          m.Action,
				SourceConstruct: m.SourceConstruct,
				TargetConstruct: *m.TargetConstruct,
			}
			if best == nil || better(cand, best) {
				best = cand
			}
		}
		c.Candidate = best
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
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
	return out
}

// overlaps reports whether a and b share an element (the SQL && operator).
func overlaps(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}

func better(a, b *repositories.Candidate) bool {
	if a.Similarity != b.Similarity {
		return a.Similarity > b.Similarity
	}
	if a.SourceLevel.Rank() != b.SourceLevel.Rank() {
		return a.SourceLevel.Rank() > b.SourceLevel.Rank()
	}
	return a.SourceSkillID < b.SourceSkillID
}
