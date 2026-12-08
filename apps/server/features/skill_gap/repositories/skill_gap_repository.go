package repositories

import (
	"context"
	"errors"
	"fmt"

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
	return out, nil
}
