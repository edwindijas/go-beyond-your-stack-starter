// Package repositories is the data access layer of the learning_paths feature.
package repositories

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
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

// ErrPathNotFound means the path does not exist or belongs to another user.
// Both causes are indistinguishable on purpose.
var ErrPathNotFound = errors.New("learning path not found")

// ErrTaskNotFound means the task does not exist, is not in the given path, or
// the path belongs to another user.
var ErrTaskNotFound = errors.New("task not found")

// ErrNoTasks means StartPath would have created a path with no tasks, because
// the concepts are empty or none of them has a seeded task. Nothing is stored.
var ErrNoTasks = errors.New("no tasks to assign")

// StartedPath is the result of StartPath.
type StartedPath struct {
	GeneratedPath
	// Created is true when this call created the path and false when an
	// existing path for the user and skill was returned.
	Created bool
}

// TaskRow is one task of a path joined with its concept and task definition.
// Task definition fields are nil for legacy rows without a task_id. Level is
// one of basic, intermediate, advanced.
type TaskRow struct {
	ID        int64
	PathID    int64
	ConceptID int64
	TaskID    *int64
	Sequence  int
	Completed bool

	CompletedAt *time.Time

	ConceptName        string
	ConceptDescription string
	ConceptCategory    string
	ConceptLevel       string
	ConceptParentID    *int64

	TaskTitle        *string
	TaskType         *string
	TaskDifficulty   *string
	TaskDescription  *string
	ExpectedOutcome  *string
	EstimatedMinutes *int32
}

// PathStats is the task aggregate of one path. NextTaskID is the first
// incomplete task in Task_Order and LastCompletedAt the latest completion time;
// both are nil when there is none.
type PathStats struct {
	UserPath
	TotalTasks      int64
	CompletedTasks  int64
	LastCompletedAt *time.Time
	NextTaskID      *int64
}

// Repository reads and writes learning path data.
type Repository interface {
	// ListPathStats returns one aggregate per path of the user, newest first,
	// computed in one query. Paths without tasks are included.
	ListPathStats(ctx context.Context, userID string) ([]PathStats, error)
	// ListLearningDays returns the distinct calendar days on which the user
	// completed a task, in the IANA time zone tz, newest first. Each value is
	// midnight UTC of the local date. Only completion times count.
	ListLearningDays(ctx context.Context, userID, tz string) ([]time.Time, error)
	// ListTutorableSkills returns every skill with can_tutor set.
	ListTutorableSkills(ctx context.Context) ([]SkillRef, error)
	// ListUserPaths returns the user's paths, newest first.
	ListUserPaths(ctx context.Context, userID string) ([]UserPath, error)
	// CreatePathWithTasks creates a path for the user and assigns the seeded
	// tasks of the given concepts, ordered by the concepts' learning order and
	// the task position. It is atomic. Concepts without a seeded task add
	// nothing. The assignments reference tasks by id and copy no task content.
	CreatePathWithTasks(ctx context.Context, userID string, skillID int64, conceptIDs []int64) (GeneratedPath, error)
	// StartPath is an idempotent start. In one transaction, serialised per
	// user and skill by an advisory lock, it returns the user's oldest existing
	// path for the skill (Created false) or creates one with the tasks of
	// conceptIDs (Created true). Returns ErrSkillNotFound for an unknown skill and
	// ErrNoTasks, creating nothing, when no task would be assigned.
	StartPath(ctx context.Context, userID string, skillID int64, conceptIDs []int64) (StartedPath, error)
	// GetPath returns the user's path, or ErrPathNotFound when it does not
	// exist or belongs to another user.
	GetPath(ctx context.Context, userID string, pathID int64) (UserPath, error)
	// FindPathBySkill returns the user's oldest path for the skill. The bool is
	// false, with a nil error, when the user has none.
	FindPathBySkill(ctx context.Context, userID string, skillID int64) (UserPath, bool, error)
	// ListPathTasks returns every task of the path in storage order (the
	// service orders them). It returns ErrPathNotFound when the path does not
	// exist or is not the user's; a path without tasks returns an empty slice.
	ListPathTasks(ctx context.Context, userID string, pathID int64) ([]TaskRow, error)
	// SetTaskCompleted sets the task's completed flag and updates the path's
	// completed flag in one transaction. Completing an already completed task
	// keeps its completion time. Returns ErrTaskNotFound when the task is not
	// in that path or the path is not the user's.
	SetTaskCompleted(ctx context.Context, userID string, pathID, taskID int64, completed bool) error
}

// txBeginner starts a transaction. A *pgxpool.Pool satisfies it.
type txBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type repository struct {
	q  *db.Queries
	tx txBeginner
}

// New returns a Repository backed by conn. StartPath and SetTaskCompleted need
// transactions, so conn should also provide Begin (a *pgxpool.Pool does);
// otherwise those methods return an error.
func New(conn db.DBTX) Repository {
	r := &repository{q: db.New(conn)}
	if b, ok := conn.(txBeginner); ok {
		r.tx = b
	}
	return r
}

// inTx runs fn with queries bound to a new transaction. It commits when fn
// returns nil and rolls back otherwise.
func (r *repository) inTx(ctx context.Context, fn func(q *db.Queries) error) error {
	if r.tx == nil {
		return errors.New("repository connection cannot begin transactions")
	}
	tx, err := r.tx.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err := fn(r.q.WithTx(tx)); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func parseUserID(userID string) (pgtype.UUID, error) {
	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return uid, fmt.Errorf("parse user id: %w", err)
	}
	return uid, nil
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

func (r *repository) StartPath(ctx context.Context, userID string, skillID int64, conceptIDs []int64) (StartedPath, error) {
	uid, err := parseUserID(userID)
	if err != nil {
		return StartedPath{}, err
	}
	if conceptIDs == nil {
		conceptIDs = []int64{}
	}
	var out StartedPath
	err = r.inTx(ctx, func(q *db.Queries) error {
		if err := q.LockUserSkillPath(ctx, db.LockUserSkillPathParams{
			UserID: userID, SkillID: strconv.FormatInt(skillID, 10),
		}); err != nil {
			return fmt.Errorf("lock user skill path: %w", err)
		}
		existing, err := q.GetUserPathBySkill(ctx, db.GetUserPathBySkillParams{UserID: uid, SkillID: skillID})
		switch {
		case err == nil:
			tasks, err := q.ListUserPathTasksDetailed(ctx, db.ListUserPathTasksDetailedParams{PathID: existing.ID, UserID: uid})
			if err != nil {
				return fmt.Errorf("count path tasks: %w", err)
			}
			out = StartedPath{GeneratedPath: GeneratedPath{
				UserPath:  UserPath{ID: existing.ID, SkillID: existing.SkillID, SkillName: existing.SkillName, SkillType: string(existing.SkillType), Completed: existing.Completed, StartedAt: existing.StartedAt, UpdatedAt: existing.UpdatedAt},
				TaskCount: int64(len(tasks)),
			}}
			return nil
		case !errors.Is(err, pgx.ErrNoRows):
			return fmt.Errorf("find path by skill: %w", err)
		}
		row, err := q.CreateUserPathWithTasks(ctx, db.CreateUserPathWithTasksParams{
			UserID: uid, SkillID: skillID, ConceptIds: conceptIDs,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation {
				return ErrSkillNotFound
			}
			return fmt.Errorf("create path with tasks: %w", err)
		}
		if row.TaskCount == 0 {
			return ErrNoTasks // rolls back the new path
		}
		out = StartedPath{
			GeneratedPath: GeneratedPath{
				UserPath:  UserPath{ID: row.ID, SkillID: row.SkillID, SkillName: row.SkillName, SkillType: string(row.SkillType), Completed: row.Completed, StartedAt: row.StartedAt, UpdatedAt: row.UpdatedAt},
				TaskCount: row.TaskCount,
			},
			Created: true,
		}
		return nil
	})
	if err != nil {
		return StartedPath{}, err
	}
	return out, nil
}

func (r *repository) GetPath(ctx context.Context, userID string, pathID int64) (UserPath, error) {
	uid, err := parseUserID(userID)
	if err != nil {
		return UserPath{}, err
	}
	row, err := r.q.GetUserPath(ctx, db.GetUserPathParams{ID: pathID, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) {
		return UserPath{}, ErrPathNotFound
	}
	if err != nil {
		return UserPath{}, fmt.Errorf("get path: %w", err)
	}
	return UserPath{ID: row.ID, SkillID: row.SkillID, SkillName: row.SkillName, SkillType: string(row.SkillType), Completed: row.Completed, StartedAt: row.StartedAt, UpdatedAt: row.UpdatedAt}, nil
}

func (r *repository) FindPathBySkill(ctx context.Context, userID string, skillID int64) (UserPath, bool, error) {
	uid, err := parseUserID(userID)
	if err != nil {
		return UserPath{}, false, err
	}
	row, err := r.q.GetUserPathBySkill(ctx, db.GetUserPathBySkillParams{UserID: uid, SkillID: skillID})
	if errors.Is(err, pgx.ErrNoRows) {
		return UserPath{}, false, nil
	}
	if err != nil {
		return UserPath{}, false, fmt.Errorf("find path by skill: %w", err)
	}
	return UserPath{ID: row.ID, SkillID: row.SkillID, SkillName: row.SkillName, SkillType: string(row.SkillType), Completed: row.Completed, StartedAt: row.StartedAt, UpdatedAt: row.UpdatedAt}, true, nil
}

func (r *repository) ListPathTasks(ctx context.Context, userID string, pathID int64) ([]TaskRow, error) {
	if _, err := r.GetPath(ctx, userID, pathID); err != nil {
		return nil, err
	}
	uid, err := parseUserID(userID)
	if err != nil {
		return nil, err
	}
	rows, err := r.q.ListUserPathTasksDetailed(ctx, db.ListUserPathTasksDetailedParams{PathID: pathID, UserID: uid})
	if err != nil {
		return nil, fmt.Errorf("list path tasks: %w", err)
	}
	out := make([]TaskRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, TaskRow{
			ID: row.ID, PathID: row.PathID, ConceptID: row.ConceptID,
			TaskID: int8Ptr(row.TaskID), Sequence: int(row.Sequence), Completed: row.Completed,
			CompletedAt:        timePtr(row.CompletedAt),
			ConceptName:        row.ConceptName,
			ConceptDescription: row.ConceptDescription,
			ConceptCategory:    row.ConceptCategory,
			ConceptLevel:       string(row.ConceptLevel),
			ConceptParentID:    int8Ptr(row.ConceptParentID),
			TaskTitle:          textPtr(row.TaskTitle),
			TaskType:           textPtr(row.TaskType),
			TaskDifficulty:     textPtr(row.TaskDifficulty),
			TaskDescription:    textPtr(row.TaskDescription),
			ExpectedOutcome:    textPtr(row.TaskExpectedOutcome),
			EstimatedMinutes:   int4Ptr(row.TaskEstimatedMinutes),
		})
	}
	return out, nil
}

func (r *repository) SetTaskCompleted(ctx context.Context, userID string, pathID, taskID int64, completed bool) error {
	uid, err := parseUserID(userID)
	if err != nil {
		return err
	}
	return r.inTx(ctx, func(q *db.Queries) error {
		n, err := q.SetUserPathTaskCompleted(ctx, db.SetUserPathTaskCompletedParams{
			Completed: completed, TaskID: taskID, PathID: pathID, UserID: uid,
		})
		if err != nil {
			return fmt.Errorf("set task completed: %w", err)
		}
		if n == 0 {
			return ErrTaskNotFound
		}
		if err := q.SyncUserPathCompleted(ctx, db.SyncUserPathCompletedParams{ID: pathID, UserID: uid}); err != nil {
			return fmt.Errorf("sync path completed: %w", err)
		}
		return nil
	})
}

func int8Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	return &v.Int64
}

func int4Ptr(v pgtype.Int4) *int32 {
	if !v.Valid {
		return nil
	}
	return &v.Int32
}

func textPtr(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	return &v.String
}

func timePtr(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	return &v.Time
}

func (r *repository) ListPathStats(ctx context.Context, userID string) ([]PathStats, error) {
	uid, err := parseUserID(userID)
	if err != nil {
		return nil, err
	}
	rows, err := r.q.ListUserPathStats(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("list path stats: %w", err)
	}
	out := make([]PathStats, 0, len(rows))
	for _, row := range rows {
		out = append(out, PathStats{
			UserPath: UserPath{
				ID: row.ID, SkillID: row.SkillID, SkillName: row.SkillName,
				SkillType: string(row.SkillType), StartedAt: row.StartedAt,
			},
			TotalTasks:      row.TotalTasks,
			CompletedTasks:  row.CompletedTasks,
			LastCompletedAt: timePtr(row.LastCompletedAt),
			NextTaskID:      int8Ptr(row.NextTaskID),
		})
	}
	return out, nil
}

func (r *repository) ListLearningDays(ctx context.Context, userID, tz string) ([]time.Time, error) {
	uid, err := parseUserID(userID)
	if err != nil {
		return nil, err
	}
	rows, err := r.q.ListUserLearningDays(ctx, db.ListUserLearningDaysParams{Tz: tz, UserID: uid})
	if err != nil {
		return nil, fmt.Errorf("list learning days: %w", err)
	}
	out := make([]time.Time, 0, len(rows))
	for _, d := range rows {
		if d.Valid {
			out = append(out, d.Time)
		}
	}
	return out, nil
}
