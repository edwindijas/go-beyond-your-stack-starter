package repositories

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/db"
)

// Repository reads the data the gap analysis needs. It never writes.
type Repository interface {
	// GetSkill returns the skill, or ErrSkillNotFound.
	GetSkill(ctx context.Context, id int64) (SkillRef, error)
	// ListSourceSkills returns the user's skills and their ancestors that have
	// a language slug, each with the user's level. The locked flag is ignored.
	ListSourceSkills(ctx context.Context, userID string) ([]SourceSkill, error)
	// ListConceptCandidates returns one row per concept with its best candidate.
	ListConceptCandidates(ctx context.Context, in CandidateInput) ([]ConceptRow, error)
	// ListPrerequisitePairs returns every prerequisite edge between concepts.
	ListPrerequisitePairs(ctx context.Context) ([]Pair, error)
	// ListSkillChain returns the language slugs of the skill and its ancestors.
	ListSkillChain(ctx context.Context, skillID int64) ([]string, error)
	// ListUserSkillCount returns how many skills the user has, slug or not.
	ListUserSkillCount(ctx context.Context, userID string) (int, error)
}

type repository struct {
	q *db.Queries
}

// New returns a Repository backed by conn.
func New(conn db.DBTX) Repository {
	return &repository{q: db.New(conn)}
}

func (r *repository) GetSkill(ctx context.Context, id int64) (SkillRef, error) {
	row, err := r.q.GetTargetSkill(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SkillRef{}, ErrSkillNotFound
		}
		return SkillRef{}, fmt.Errorf("get skill %d: %w", id, err)
	}
	ref := SkillRef{ID: row.ID, Name: row.Name}
	if row.LanguageSlug.Valid {
		slug := row.LanguageSlug.String
		ref.LanguageSlug = &slug
	}
	return ref, nil
}

func (r *repository) ListSourceSkills(ctx context.Context, userID string) ([]SourceSkill, error) {
	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return nil, fmt.Errorf("parse user id: %w", err)
	}
	rows, err := r.q.ListSourceSkills(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("list source skills: %w", err)
	}
	out := make([]SourceSkill, 0, len(rows))
	for _, row := range rows {
		if !row.LanguageSlug.Valid {
			continue
		}
		out = append(out, SourceSkill{
			SkillID:      row.SkillID,
			SkillName:    row.SkillName,
			LanguageSlug: row.LanguageSlug.String,
			Level:        Level(row.SkillLevel),
		})
	}
	return out, nil
}

func (r *repository) ListConceptCandidates(ctx context.Context, in CandidateInput) ([]ConceptRow, error) {
	// user_skills.skill_level is text; the query casts these text values to
	// concept_level.
	params := db.ListConceptCandidatesParams{
		TargetLanguage:  in.TargetLanguage,
		SourceLanguages: make([]string, 0, len(in.Sources)),
		SourceLevels:    make([]string, 0, len(in.Sources)),
		SourceSkillIds:  make([]int64, 0, len(in.Sources)),
		IncludeAll:      in.IncludeAll,
		ApplicableSlugs: in.ApplicableSlugs,
	}
	if params.ApplicableSlugs == nil {
		params.ApplicableSlugs = []string{}
	}
	for _, s := range in.Sources {
		params.SourceLanguages = append(params.SourceLanguages, s.Slug)
		params.SourceLevels = append(params.SourceLevels, string(s.Level))
		params.SourceSkillIds = append(params.SourceSkillIds, s.SkillID)
	}
	rows, err := r.q.ListConceptCandidates(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list concept candidates: %w", err)
	}
	out := make([]ConceptRow, 0, len(rows))
	for _, row := range rows {
		c := ConceptRow{
			ID:          row.ID,
			Name:        row.Name,
			Description: row.Description,
			Level:       Level(row.Level),
			Category:    row.Category,

			Catalogue:     row.Catalogue,
			Supported:     row.Supported,
			LearningOrder: int(row.LearningOrder),
		}
		if row.ParentID.Valid {
			p := row.ParentID.Int64
			c.ParentID = &p
		}
		if row.SourceSkillID.Valid && row.SourceLevel.Valid && row.OverallSimilarity != nil &&
			row.LearningAction.Valid && row.TargetConstructCode.Valid {
			cand := &Candidate{
				SourceSkillID:   row.SourceSkillID.Int64,
				SourceLevel:     Level(row.SourceLevel.ConceptLevel),
				Similarity:      *row.OverallSimilarity,
				Action:          LearningAction(row.LearningAction.LearningAction),
				TargetConstruct: row.TargetConstructCode.String,
			}
			if row.SourceConstructCode.Valid {
				code := row.SourceConstructCode.String
				cand.SourceConstruct = &code
			}
			c.Candidate = cand
		}
		out = append(out, c)
	}
	// The query is unordered. Keep the previous order until the service orders
	// the rows itself.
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
	return out, nil
}

func (r *repository) ListPrerequisitePairs(ctx context.Context) ([]Pair, error) {
	rows, err := r.q.ListConceptPrerequisites(ctx)
	if err != nil {
		return nil, fmt.Errorf("list concept prerequisites: %w", err)
	}
	out := make([]Pair, 0, len(rows))
	for _, row := range rows {
		out = append(out, Pair{ConceptID: row.ConceptID, PrerequisiteID: row.PrerequisiteID})
	}
	return out, nil
}

func (r *repository) ListSkillChain(ctx context.Context, skillID int64) ([]string, error) {
	slugs, err := r.q.ListSkillChain(ctx, skillID)
	if err != nil {
		return nil, fmt.Errorf("list skill chain %d: %w", skillID, err)
	}
	return slugs, nil
}

func (r *repository) ListUserSkillCount(ctx context.Context, userID string) (int, error) {
	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return 0, fmt.Errorf("parse user id: %w", err)
	}
	n, err := r.q.CountUserSkills(ctx, uid)
	if err != nil {
		return 0, fmt.Errorf("count user skills: %w", err)
	}
	return int(n), nil
}
