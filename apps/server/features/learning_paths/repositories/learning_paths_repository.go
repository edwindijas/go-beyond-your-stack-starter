// Package repositories is the data access layer of the learning_paths feature.
package repositories

import (
	"context"
	"encoding/json"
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
	// SkillLanguage is the skill's language slug (for example "go"). It is
	// set by GetPath only and is empty for a skill without a language.
	SkillLanguage string
	Completed     bool
	StartedAt     time.Time
	UpdatedAt     time.Time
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
	TaskQuestion     *string
	TaskHints        []string
	ExpectedOutcome  *string
	EstimatedMinutes *int32

	// Languages and ReferenceLanguage come from the task's answer data,
	// Tags from its tags. HasChoiceQuestion is true when the task stores at
	// least one multiple-choice question. All are zero for a row without a
	// task definition.
	Languages         []string
	ReferenceLanguage *string
	Tags              []string
	HasChoiceQuestion bool
}

// Submission is one stored code submission of a user.
type Submission struct {
	ID        int64
	Language  string
	Code      string
	Status    string
	CreatedAt time.Time
}

// SnippetRef points at the snippet of a concept in one language.
type SnippetRef struct {
	ConceptCode string
	Language    string
}

// Snippet is a stored code example with its explanation.
type Snippet struct {
	ConceptName string
	Language    string
	Code        string
	Description string
}

// QuizOption is one answer option. Source names the snippet the option shows.
type QuizOption struct {
	ID     string
	Source SnippetRef
}

// QuizQuestion is one stored multiple-choice question for a language.
type QuizQuestion struct {
	Language        string
	Question        string
	CorrectOptionID string
	Options         []QuizOption
}

// QuizSource is the stored question data of one task. SkillLanguage is empty
// when the path skill has no language, and ReferenceLanguage is empty when the
// task names none.
type QuizSource struct {
	Completed         bool
	SkillLanguage     string
	ReferenceLanguage string
	Questions         []QuizQuestion
}

// ErrCorruptQuestion means stored question data cannot be decoded or is
// incomplete: a question with no options, or an option without an id or source.
var ErrCorruptQuestion = errors.New("corrupt question data")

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
	// ListTutorableSkills returns every skill with can_tutor set and a language slug.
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
	// GetQuizSource returns the stored question data of one task of the user's
	// path. It returns ErrTaskNotFound when the task is not in that path or the
	// path is not the user's. A task without a definition has no Questions.
	// Question data that is incomplete returns ErrCorruptQuestion.
	GetQuizSource(ctx context.Context, userID string, pathID, taskID int64) (QuizSource, error)
	// ListSnippets resolves snippet pointers. Pointers without a stored snippet
	// are absent from the result.
	ListSnippets(ctx context.Context, refs []SnippetRef) (map[SnippetRef]Snippet, error)
	// CompleteTask marks the task completed and syncs the path's completed flag
	// in one transaction. It never reopens a task, and completing a completed
	// task keeps its completion time. Returns ErrTaskNotFound when the task is
	// not in that path or the path is not the user's.
	CompleteTask(ctx context.Context, userID string, pathID, taskID int64) error
	// CreateSubmission stores a pending submission of the user. conceptID must
	// be the concept of the task. It returns ErrTaskNotFound when the task is
	// not in that path, does not belong to that concept, or the path is not
	// the user's. Submissions are never updated or deleted.
	CreateSubmission(ctx context.Context, userID string, pathID, taskID, conceptID int64, language, code string) (Submission, error)
	// LatestSubmission returns the user's newest submission for the task. The
	// bool is false, with a nil error, when there is none. Other users'
	// submissions are never returned.
	LatestSubmission(ctx context.Context, userID string, pathID, taskID int64) (Submission, bool, error)
}

// txBeginner starts a transaction. A *pgxpool.Pool satisfies it.
type txBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type repository struct {
	q  *db.Queries
	tx txBeginner
}

// New returns a Repository backed by conn. StartPath and CompleteTask need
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
	return UserPath{ID: row.ID, SkillID: row.SkillID, SkillName: row.SkillName, SkillType: string(row.SkillType), SkillLanguage: row.SkillLanguage.String, Completed: row.Completed, StartedAt: row.StartedAt, UpdatedAt: row.UpdatedAt}, nil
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
			TaskQuestion:       textPtr(row.TaskQuestion),
			TaskHints:          decodeHints(row.TaskHints),
			ExpectedOutcome:    textPtr(row.TaskExpectedOutcome),
			EstimatedMinutes:   int4Ptr(row.TaskEstimatedMinutes),
			Languages:          decodeStrings(row.TaskLanguages),
			ReferenceLanguage:  emptyToNil(row.TaskReferenceLanguage),
			Tags:               decodeStrings(row.TaskTags),
			HasChoiceQuestion:  row.HasChoiceQuestion,
		})
	}
	return out, nil
}

func (r *repository) GetQuizSource(ctx context.Context, userID string, pathID, taskID int64) (QuizSource, error) {
	uid, err := parseUserID(userID)
	if err != nil {
		return QuizSource{}, err
	}
	row, err := r.q.GetTaskQuizSource(ctx, db.GetTaskQuizSourceParams{TaskID: taskID, PathID: pathID, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) {
		return QuizSource{}, ErrTaskNotFound
	}
	if err != nil {
		return QuizSource{}, fmt.Errorf("get quiz source: %w", err)
	}
	src := QuizSource{Completed: row.Completed}
	if row.LanguageSlug.Valid {
		src.SkillLanguage = row.LanguageSlug.String
	}
	if len(row.Answer) > 0 {
		var a struct {
			ReferenceLanguage string `json:"reference_language"`
		}
		if err := json.Unmarshal(row.Answer, &a); err != nil {
			return QuizSource{}, fmt.Errorf("%w: answer: %v", ErrCorruptQuestion, err)
		}
		src.ReferenceLanguage = a.ReferenceLanguage
	}
	questions, err := decodeQuestions(row.MultipleChoice)
	if err != nil {
		return QuizSource{}, err
	}
	src.Questions = questions
	return src, nil
}

// decodeQuestions decodes the multiple_choice column. NULL, empty and [] mean
// no questions. A question without options, or an option without an id or a
// source, is corrupt data.
func decodeQuestions(raw []byte) ([]QuizQuestion, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var stored []struct {
		Language        string `json:"language"`
		Question        string `json:"question"`
		CorrectOptionID string `json:"correct_option_id"`
		Options         []struct {
			ID     string `json:"id"`
			Source *struct {
				ConceptID string `json:"concept_id"`
				Language  string `json:"language"`
			} `json:"source"`
		} `json:"options"`
	}
	if err := json.Unmarshal(raw, &stored); err != nil {
		return nil, fmt.Errorf("%w: multiple_choice: %v", ErrCorruptQuestion, err)
	}
	out := make([]QuizQuestion, 0, len(stored))
	for i, sq := range stored {
		if len(sq.Options) == 0 {
			return nil, fmt.Errorf("%w: question %d has no options", ErrCorruptQuestion, i)
		}
		q := QuizQuestion{
			Language: sq.Language, Question: sq.Question, CorrectOptionID: sq.CorrectOptionID,
			Options: make([]QuizOption, 0, len(sq.Options)),
		}
		for j, so := range sq.Options {
			if so.ID == "" || so.Source == nil || so.Source.ConceptID == "" || so.Source.Language == "" {
				return nil, fmt.Errorf("%w: question %d option %d lacks an id or source", ErrCorruptQuestion, i, j)
			}
			q.Options = append(q.Options, QuizOption{
				ID:     so.ID,
				Source: SnippetRef{ConceptCode: so.Source.ConceptID, Language: so.Source.Language},
			})
		}
		out = append(out, q)
	}
	return out, nil
}

func (r *repository) ListSnippets(ctx context.Context, refs []SnippetRef) (map[SnippetRef]Snippet, error) {
	out := make(map[SnippetRef]Snippet, len(refs))
	if len(refs) == 0 {
		return out, nil
	}
	codes := make([]string, len(refs))
	langs := make([]string, len(refs))
	for i, ref := range refs {
		codes[i], langs[i] = ref.ConceptCode, ref.Language
	}
	rows, err := r.q.ListSnippetsByPointers(ctx, db.ListSnippetsByPointersParams{ConceptCodes: codes, Languages: langs})
	if err != nil {
		return nil, fmt.Errorf("list snippets: %w", err)
	}
	for _, row := range rows {
		out[SnippetRef{ConceptCode: row.ConceptCode, Language: row.Language}] = Snippet{
			ConceptName: row.ConceptName, Language: row.Language, Code: row.Code, Description: row.Description,
		}
	}
	return out, nil
}

func decodeHints(raw []byte) []string { return decodeStrings(raw) }

// decodeStrings decodes a JSON array of strings. NULL, empty and malformed
// data give nil.
func decodeStrings(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

func emptyToNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (r *repository) CompleteTask(ctx context.Context, userID string, pathID, taskID int64) error {
	uid, err := parseUserID(userID)
	if err != nil {
		return err
	}
	return r.inTx(ctx, func(q *db.Queries) error {
		n, err := q.CompleteUserPathTaskInPath(ctx, db.CompleteUserPathTaskInPathParams{
			TaskID: taskID, PathID: pathID, UserID: uid,
		})
		if err != nil {
			return fmt.Errorf("complete task: %w", err)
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

func (r *repository) CreateSubmission(ctx context.Context, userID string, pathID, taskID, conceptID int64, language, code string) (Submission, error) {
	uid, err := parseUserID(userID)
	if err != nil {
		return Submission{}, err
	}
	row, err := r.q.CreateTaskSubmission(ctx, db.CreateTaskSubmissionParams{
		Language: language, Code: code, TaskID: taskID, PathID: pathID, ConceptID: conceptID, UserID: uid,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Submission{}, ErrTaskNotFound
	}
	if err != nil {
		return Submission{}, fmt.Errorf("create submission: %w", err)
	}
	return Submission{ID: row.ID, Language: row.Language, Code: row.Code, Status: row.Status, CreatedAt: row.CreatedAt}, nil
}

func (r *repository) LatestSubmission(ctx context.Context, userID string, pathID, taskID int64) (Submission, bool, error) {
	uid, err := parseUserID(userID)
	if err != nil {
		return Submission{}, false, err
	}
	row, err := r.q.GetLatestTaskSubmission(ctx, db.GetLatestTaskSubmissionParams{TaskID: taskID, PathID: pathID, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) {
		return Submission{}, false, nil
	}
	if err != nil {
		return Submission{}, false, fmt.Errorf("latest submission: %w", err)
	}
	return Submission{ID: row.ID, Language: row.Language, Code: row.Code, Status: row.Status, CreatedAt: row.CreatedAt}, true, nil
}
