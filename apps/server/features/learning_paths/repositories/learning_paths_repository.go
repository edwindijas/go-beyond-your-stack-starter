// Package repositories is the data access layer of the learning_paths feature.
package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/db"
)

// SkillRef is a skill that can be tutored.
type SkillRef struct {
	ID   int64
	Name string
	Type string
}

// UserPath is a learning path the user has started.
type UserPath struct {
	ID        int64
	SkillID   int64
	SkillName string
	SkillType string
	Completed bool
	StartedAt time.Time
	UpdatedAt time.Time
}

// Repository reads learning path data.
type Repository interface {
	// ListTutorableSkills returns every skill with can_tutor set.
	ListTutorableSkills(ctx context.Context) ([]SkillRef, error)
	// ListUserPaths returns the user's paths, newest first.
	ListUserPaths(ctx context.Context, userID string) ([]UserPath, error)
}

type repository struct {
	q *db.Queries
}

// New returns a Repository backed by conn.
func New(conn db.DBTX) Repository {
	return &repository{q: db.New(conn)}
}

func (r *repository) ListTutorableSkills(ctx context.Context) ([]SkillRef, error) {
	rows, err := r.q.ListTutorableSkills(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tutorable skills: %w", err)
	}
	out := make([]SkillRef, 0, len(rows))
	for _, row := range rows {
		out = append(out, SkillRef{ID: row.ID, Name: row.Name, Type: string(row.Type)})
	}
	return out, nil
}

func (r *repository) ListUserPaths(ctx context.Context, userID string) ([]UserPath, error) {
	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return nil, fmt.Errorf("parse user id: %w", err)
	}
	rows, err := r.q.GetUserPathsByUser(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("list user paths: %w", err)
	}
	out := make([]UserPath, 0, len(rows))
	for _, row := range rows {
		out = append(out, UserPath{
			ID:        row.ID,
			SkillID:   row.SkillID,
			SkillName: row.SkillName,
			SkillType: string(row.SkillType),
			Completed: row.Completed,
			StartedAt: row.StartedAt,
			UpdatedAt: row.UpdatedAt,
		})
	}
	return out, nil
}
