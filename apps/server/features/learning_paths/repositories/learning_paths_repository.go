// Package repositories is the data access layer of the learning_paths feature.
package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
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

// GeneratedPath is a newly created path with the number of tasks assigned.
type GeneratedPath struct {
	UserPath
	TaskCount int64
}

// ErrSkillNotFound means the target skill does not exist.
var ErrSkillNotFound = errors.New("skill not found")

// Repository reads and writes learning path data.
type Repository interface {
	// ListTutorableSkills returns every skill with can_tutor set.
	ListTutorableSkills(ctx context.Context) ([]SkillRef, error)
	// ListUserPaths returns the user's paths, newest first.
	ListUserPaths(ctx context.Context, userID string) ([]UserPath, error)
	// CreatePathWithTasks creates a path for the user and assigns the seeded
	// tasks of the given concepts, ordered by the concepts' learning order and
	// the task position. It is atomic. Concepts without a seeded task add
	// nothing. The assignments reference tasks by id and copy no task content.
	CreatePathWithTasks(ctx context.Context, userID string, skillID int64, conceptIDs []int64) (GeneratedPath, error)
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

// pgForeignKeyViolation is the SQLSTATE of a foreign key violation.
const pgForeignKeyViolation = "23503"

func (r *repository) CreatePathWithTasks(ctx context.Context, userID string, skillID int64, conceptIDs []int64) (GeneratedPath, error) {
	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return GeneratedPath{}, fmt.Errorf("parse user id: %w", err)
	}
	if conceptIDs == nil {
		conceptIDs = []int64{}
	}
	row, err := r.q.CreateUserPathWithTasks(ctx, db.CreateUserPathWithTasksParams{
		UserID: uid, SkillID: skillID, ConceptIds: conceptIDs,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation {
			return GeneratedPath{}, ErrSkillNotFound
		}
		return GeneratedPath{}, fmt.Errorf("create path with tasks: %w", err)
	}
	return GeneratedPath{
		UserPath: UserPath{
			ID: row.ID, SkillID: row.SkillID, SkillName: row.SkillName, SkillType: string(row.SkillType),
			Completed: row.Completed, StartedAt: row.StartedAt, UpdatedAt: row.UpdatedAt,
		},
		TaskCount: row.TaskCount,
	}, nil
}
