package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// PathSummary identifies a started path. It is nil in a preview.
type PathSummary struct {
	ID        int64     `json:"id"`
	Skill     GapSkill  `json:"skill"`
	Completed bool      `json:"completed"`
	StartedAt time.Time `json:"started_at"`
}

// Course describes what the path teaches.
type Course struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Language    string `json:"language"`
	Difficulty  string `json:"difficulty"`
	Scope       Scope  `json:"scope"`
}

// LevelGroups holds the gap concepts to learn, by level.
type LevelGroups struct {
	Basic        []GapConcept `json:"basic"`
	Intermediate []GapConcept `json:"intermediate"`
	Advanced     []GapConcept `json:"advanced"`
}

// GapView is the skill gap section of an Overview.
type GapView struct {
	Empty          bool             `json:"empty"`
	ExistingSkills []GapSourceSkill `json:"existing_skills"`
	TargetSkill    GapSkill         `json:"target_skill"`
	CurrentLevel   string           `json:"current_level"`
	TargetLevel    string           `json:"target_level"`
	Groups         LevelGroups      `json:"groups"`
	Known          []GapConcept     `json:"known"`
	HowAddressed   string           `json:"how_addressed"`
}

// Overview is the course, gap, progress and action of a path or preview.
type Overview struct {
	Path       *PathSummary `json:"path"`
	Course     Course       `json:"course"`
	Gap        GapView      `json:"gap"`
	Progress   Progress     `json:"progress"`
	Stage      string       `json:"stage"`
	Action     string       `json:"action"`
	NextTaskID *int64       `json:"next_task_id"`
	HasPath    bool         `json:"has_path"`
}

// ProgressView is Progress with the learning stage and the Next_Task.
type ProgressView struct {
	Progress
	Stage      string `json:"stage"`
	NextTaskID *int64 `json:"next_task_id"`
}

// TaskPathRef names the path a task belongs to.
type TaskPathRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// TaskDetail is the lesson text of a task. It never carries the answer or
// the multiple choice options.
type TaskDetail struct {
	Description string   `json:"description"`
	Question    string   `json:"question"`
	Hints       []string `json:"hints"`
}

// TaskOverview is one task in the context of its path. Detail is nil when the
// task has no definition.
type TaskOverview struct {
	Task           TaskItem         `json:"task"`
	Detail         *TaskDetail      `json:"detail"`
	Path           TaskPathRef      `json:"path"`
	Progress       Progress         `json:"progress"`
	Current        *TaskItem        `json:"current"`
	PreviousTaskID *int64           `json:"previous_task_id"`
	NextTaskID     *int64           `json:"next_task_id"`
	Upcoming       []TaskItem       `json:"upcoming"`
	Completed      []TaskItem       `json:"completed"`
	Structure      []StructureGroup `json:"structure"`
}

// StartResult is the outcome of StartPath.
type StartResult struct {
	Path       repositories.UserPath
	Created    bool
	TaskCount  int64
	NextTaskID *int64
}

// toTaskRows maps repository rows to the service rows.
func toTaskRows(rows []repositories.TaskRow) []TaskRow {
	out := make([]TaskRow, len(rows))
	for i, r := range rows {
		out[i] = TaskRow{
			ID: r.ID, PathID: r.PathID, ConceptID: r.ConceptID, TaskID: r.TaskID,
			Sequence: r.Sequence, Completed: r.Completed, CompletedAt: r.CompletedAt,
			ConceptName: r.ConceptName, ConceptDescription: r.ConceptDescription,
			ConceptCategory: r.ConceptCategory, ConceptLevel: r.ConceptLevel,
			ConceptParentID: r.ConceptParentID,
			TaskTitle:       r.TaskTitle, TaskType: r.TaskType, TaskDifficulty: r.TaskDifficulty,
			TaskDescription: r.TaskDescription, TaskQuestion: r.TaskQuestion, TaskHints: r.TaskHints,
			ExpectedOutcome: r.ExpectedOutcome, EstimatedMinutes: r.EstimatedMinutes,
		}
	}
	return out
}

func requireUser(ctx context.Context) (string, error) {
	uid, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return "", ErrUnauthorized
	}
	return uid, nil
}

// nextTaskID is the id of the Next_Task, or nil when all tasks are done.
func nextTaskID(tasks []TaskRow) *int64 {
	next, ok := firstIncomplete(orderTasks(tasks))
	if !ok {
		return nil
	}
	id := next.ID
	return &id
}

// loadTasks returns the path's tasks, mapped to service rows.
func (s *Service) loadTasks(ctx context.Context, uid string, pathID int64) ([]TaskRow, error) {
	rows, err := s.repo.ListPathTasks(ctx, uid, pathID)
	if err != nil {
		return nil, err
	}
	return toTaskRows(rows), nil
}

// StartPath starts the caller's path for a skill. It is idempotent: an
// existing path is returned unchanged. The tasks come from the skill gap.
func (s *Service) StartPath(ctx context.Context, targetSkillID int64) (StartResult, error) {
	uid, err := requireUser(ctx)
	if err != nil {
		return StartResult{}, err
	}
	if targetSkillID <= 0 {
		return StartResult{}, ErrInvalidSkill
	}
	ids, err := s.gap.MissingConceptIDs(ctx, targetSkillID)
	if err != nil {
		return StartResult{}, fmt.Errorf("skill gap: %w", err)
	}
	if len(ids) == 0 {
		// An empty gap creates nothing, but an existing path is still returned.
		_, exists, err := s.repo.FindPathBySkill(ctx, uid, targetSkillID)
		if err != nil {
			return StartResult{}, err
		}
		if !exists {
			return StartResult{}, ErrNothingToLearn
		}
	}
	started, err := s.repo.StartPath(ctx, uid, targetSkillID, ids)
	if errors.Is(err, repositories.ErrNoTasks) {
		return StartResult{}, ErrNothingToLearn // no concept has a seeded task
	}
	if err != nil {
		return StartResult{}, err
	}
	tasks, err := s.loadTasks(ctx, uid, started.ID)
	if err != nil {
		return StartResult{}, err
	}
	return StartResult{
		Path:       started.UserPath,
		Created:    started.Created,
		TaskCount:  started.TaskCount,
		NextTaskID: nextTaskID(tasks),
	}, nil
}

// PreviewPath describes an unstarted skill from the skill gap analysis alone.
// It stores nothing.
func (s *Service) PreviewPath(ctx context.Context, targetSkillID int64) (Overview, error) {
	uid, err := requireUser(ctx)
	if err != nil {
		return Overview{}, err
	}
	if targetSkillID <= 0 {
		return Overview{}, ErrInvalidSkill
	}
	a, err := s.gap.Analyze(ctx, targetSkillID)
	if err != nil {
		return Overview{}, fmt.Errorf("skill gap: %w", err)
	}
	_, has, err := s.repo.FindPathBySkill(ctx, uid, targetSkillID)
	if err != nil {
		return Overview{}, err
	}
	groups := groupGap(a.Concepts, nil)
	scope := Scope{Concepts: len(groups.Basic) + len(groups.Intermediate) + len(groups.Advanced)}
	progress := computeProgress(nil)
	return Overview{
		Course: Course{
			Name:        a.TargetSkill.Name,
			Description: previewDescription(a.TargetSkill, scope.Concepts),
			Language:    a.TargetSkill.Language,
			Difficulty:  a.TargetLevel,
			Scope:       scope,
		},
		Gap:      gapView(a, a.TargetLevel, groups, nil),
		Progress: progress,
		Stage:    StageNotStarted,
		Action:   ActionStart,
		HasPath:  has,
	}, nil
}

// GetOverview describes a started path. The gap is built from the stored
// tasks, enriched with the live analysis status of each concept.
func (s *Service) GetOverview(ctx context.Context, pathID int64) (Overview, error) {
	uid, err := requireUser(ctx)
	if err != nil {
		return Overview{}, err
	}
	if pathID <= 0 {
		return Overview{}, ErrInvalidID
	}
	path, err := s.repo.GetPath(ctx, uid, pathID)
	if err != nil {
		return Overview{}, err
	}
	tasks, err := s.loadTasks(ctx, uid, pathID)
	if err != nil {
		return Overview{}, err
	}
	a, err := s.gap.Analyze(ctx, path.SkillID)
	if err != nil {
		return Overview{}, fmt.Errorf("skill gap: %w", err)
	}
	inPath := make(map[int64]bool, len(tasks))
	for _, t := range tasks {
		inPath[t.ConceptID] = true
	}
	live := make([]GapConcept, 0, len(tasks))
	for _, c := range a.Concepts {
		if inPath[c.ID] {
			live = append(live, c)
		}
	}
	groups := groupGap(live, tasks)
	scope := scopeOf(tasks)
	difficulty := difficultyOf(tasks)
	progress := computeProgress(tasks)
	skill := a.TargetSkill
	skill.ID, skill.Name, skill.Type = path.SkillID, path.SkillName, path.SkillType
	a.TargetSkill = skill
	return Overview{
		Path: &PathSummary{ID: path.ID, Skill: skill, Completed: path.Completed, StartedAt: path.StartedAt},
		Course: Course{
			Name:        skill.Name,
			Description: courseDescription(skill, scope),
			Language:    skill.Language,
			Difficulty:  difficulty,
			Scope:       scope,
		},
		Gap:        gapView(a, difficulty, groups, &scope.Tasks),
		Progress:   progress,
		Stage:      learningStage(tasks),
		Action:     primaryAction(progress),
		NextTaskID: nextTaskID(tasks),
		HasPath:    true,
	}, nil
}

// ListTasks returns the path's tasks in Task_Order with their status.
func (s *Service) ListTasks(ctx context.Context, pathID int64) ([]TaskItem, error) {
	uid, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	if pathID <= 0 {
		return nil, ErrInvalidID
	}
	tasks, err := s.loadTasks(ctx, uid, pathID)
	if err != nil {
		return nil, err
	}
	return statusOf(tasks), nil
}

// GetProgress returns the path's progress, stage and Next_Task.
func (s *Service) GetProgress(ctx context.Context, pathID int64) (ProgressView, error) {
	uid, err := requireUser(ctx)
	if err != nil {
		return ProgressView{}, err
	}
	if pathID <= 0 {
		return ProgressView{}, ErrInvalidID
	}
	tasks, err := s.loadTasks(ctx, uid, pathID)
	if err != nil {
		return ProgressView{}, err
	}
	return ProgressView{
		Progress:   computeProgress(tasks),
		Stage:      learningStage(tasks),
		NextTaskID: nextTaskID(tasks),
	}, nil
}

// GetTaskOverview returns one task with its path context. A task that is
// missing, in another path or in another user's path gives ErrTaskNotFound,
// and a path that is not the caller's gives ErrPathNotFound.
func (s *Service) GetTaskOverview(ctx context.Context, pathID, taskID int64) (TaskOverview, error) {
	uid, err := requireUser(ctx)
	if err != nil {
		return TaskOverview{}, err
	}
	if pathID <= 0 || taskID <= 0 {
		return TaskOverview{}, ErrInvalidID
	}
	return s.taskOverview(ctx, uid, pathID, taskID)
}

func (s *Service) taskOverview(ctx context.Context, uid string, pathID, taskID int64) (TaskOverview, error) {
	path, err := s.repo.GetPath(ctx, uid, pathID)
	if err != nil {
		return TaskOverview{}, err
	}
	tasks, err := s.loadTasks(ctx, uid, pathID)
	if err != nil {
		return TaskOverview{}, err
	}
	items := statusOf(tasks)
	prev, next, ok := neighbours(orderTasks(tasks), taskID)
	if !ok {
		return TaskOverview{}, ErrTaskNotFound
	}
	out := TaskOverview{
		Path:           TaskPathRef{ID: path.ID, Name: path.SkillName},
		Progress:       computeProgress(tasks),
		PreviousTaskID: prev,
		NextTaskID:     next,
		Upcoming:       []TaskItem{},
		Completed:      []TaskItem{},
		Structure:      buildStructure(tasks),
	}
	for i := range items {
		it := items[i]
		if it.ID == taskID {
			out.Task = it
			out.Detail = taskDetail(tasks, taskID)
		}
		switch it.Status {
		case TaskStatusCurrent:
			out.Current = &items[i]
		case TaskStatusCompleted:
			out.Completed = append(out.Completed, it)
		default:
			out.Upcoming = append(out.Upcoming, it)
		}
	}
	return out, nil
}

// taskDetail returns the lesson text of the task, or nil when the task has no
// definition.
func taskDetail(tasks []TaskRow, taskID int64) *TaskDetail {
	for _, t := range tasks {
		if t.ID != taskID {
			continue
		}
		if t.TaskID == nil {
			return nil
		}
		hints := append([]string{}, t.TaskHints...)
		return &TaskDetail{Description: deref(t.TaskDescription), Question: deref(t.TaskQuestion), Hints: hints}
	}
	return nil
}

// gapView builds the gap section from the analysis and the grouped concepts.
// tasks is nil for a preview, which has no stored tasks.
func gapView(a GapAnalysis, targetLevel string, g GapGroups, tasks *int) GapView {
	total, addressed := 0, 0
	levels := map[string]bool{}
	for _, list := range [][]GapConcept{g.Basic, g.Intermediate, g.Advanced} {
		for _, c := range list {
			total++
			levels[c.Level] = true
			if c.Addressed {
				addressed++
			}
		}
	}
	sources := a.Sources
	if sources == nil {
		sources = []GapSourceSkill{}
	}
	how := fmt.Sprintf("This path will cover %s across %s.", plural(total, "gap concept"), plural(len(levels), "level"))
	if tasks != nil {
		how = fmt.Sprintf("This path covers %d of %s across %s with %s.",
			addressed, plural(total, "gap concept"), plural(len(levels), "level"), plural(*tasks, "task"))
	}
	return GapView{
		Empty:          g.Empty(),
		ExistingSkills: sources,
		TargetSkill:    a.TargetSkill,
		CurrentLevel:   a.CurrentLevel,
		TargetLevel:    targetLevel,
		Groups:         LevelGroups{Basic: g.Basic, Intermediate: g.Intermediate, Advanced: g.Advanced},
		Known:          g.Known,
		HowAddressed:   how,
	}
}

// previewDescription is the course description when no tasks exist yet.
func previewDescription(skill GapSkill, concepts int) string {
	subject := skill.Name
	if skill.Language != "" && skill.Language != skill.Name {
		subject = fmt.Sprintf("%s (%s)", skill.Name, skill.Language)
	}
	return fmt.Sprintf("Learn %s covering %s.", subject, plural(concepts, "concept"))
}
