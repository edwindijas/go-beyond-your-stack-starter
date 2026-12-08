package services

import (
	"fmt"
	"sort"
	"time"
)

// Concept levels, lowest to highest.
const (
	levelBasic        = "basic"
	levelIntermediate = "intermediate"
	levelAdvanced     = "advanced"
)

// Task statuses returned by statusOf.
const (
	TaskStatusCurrent   = "current"
	TaskStatusCompleted = "completed"
	TaskStatusUpcoming  = "upcoming"
)

// Primary action states and learning stages.
const (
	ActionStart     = "start"
	ActionContinue  = "continue"
	ActionCompleted = "completed"

	StageCompleted  = "completed"
	StageNotStarted = "not_started"
)

// statusIgnore is the learning status of a concept the user already knows.
const statusIgnore = "ignore"

// statusNew is the learning status given to a task concept that the live
// analysis does not report.
const statusNew = "new"

// GapSkill identifies the target skill of a gap analysis.
type GapSkill struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Language string `json:"language"`
}

// GapSourceSkill is a skill of the user that the analysis used.
type GapSourceSkill struct {
	Name  string `json:"name"`
	Level string `json:"level"`
}

// GapConcept is one concept classified by the skill gap analysis.
// Addressed is set by groupGap when a task of the path references it.
type GapConcept struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	Level          string `json:"level"`
	Category       string `json:"category"`
	LearningStatus string `json:"learning_status"`
	LearningAction string `json:"learning_action"`
	Explanation    string `json:"explanation"`
	Addressed      bool   `json:"addressed"`
	// Source is the existing skill the status is based on. It is nil when no
	// skill of the user applies.
	Source *GapConceptSource `json:"source"`
}

// GapAnalysis is the feature-local view of the skill gap analysis.
type GapAnalysis struct {
	TargetSkill  GapSkill
	TargetLevel  string // highest level among non-ignored concepts, "" when none
	CurrentLevel string // the user's level in the target skill, "" when none
	Sources      []GapSourceSkill
	Concepts     []GapConcept
}

// GapGroups holds gap concepts by level, plus the concepts already known.
type GapGroups struct {
	Basic        []GapConcept `json:"basic"`
	Intermediate []GapConcept `json:"intermediate"`
	Advanced     []GapConcept `json:"advanced"`
	Known        []GapConcept `json:"known"`
}

// Empty reports whether no concept is left to learn (requirement 2.8).
// Known concepts do not count.
func (g GapGroups) Empty() bool {
	return len(g.Basic)+len(g.Intermediate)+len(g.Advanced) == 0
}

// TaskRow is one stored task of a path joined with its concept and, when one
// exists, its task definition.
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
	ConceptLevel       string // basic | intermediate | advanced
	ConceptParentID    *int64

	TaskTitle        *string
	TaskType         *string
	TaskDifficulty   *string
	TaskDescription  *string
	TaskQuestion     *string
	TaskHints        []string
	ExpectedOutcome  *string
	EstimatedMinutes *int32

	Languages         []string
	ReferenceLanguage *string
	Tags              []string
	HasChoiceQuestion bool
}

// Progress summarises the completion of a path.
type Progress struct {
	TotalTasks         int        `json:"total_tasks"`
	CompletedTasks     int        `json:"completed_tasks"`
	RemainingTasks     int        `json:"remaining_tasks"`
	ProgressPercentage float64    `json:"progress_percentage"`
	LastActivityAt     *time.Time `json:"last_activity_at"`
}

// ConceptInfo is the concept part of a TaskItem.
type ConceptInfo struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Level       string `json:"level"`
	Category    string `json:"category"`
}

// TaskInfo is the task definition part of a TaskItem.
type TaskInfo struct {
	Title            string `json:"title"`
	Difficulty       string `json:"difficulty"`
	EstimatedMinutes int32  `json:"estimated_minutes"`
	ExpectedOutcome  string `json:"expected_outcome"`
	Type             string `json:"type"`
}

// TaskItem is a task as shown to the user. Task is nil when the row has no
// task definition.
type TaskItem struct {
	ID          int64       `json:"id"`
	Position    int         `json:"position"`
	Status      string      `json:"status"`
	Completed   bool        `json:"completed"`
	CompletedAt *time.Time  `json:"completed_at"`
	Concept     ConceptInfo `json:"concept"`
	Task        *TaskInfo   `json:"task"`
}

// StructureConcept is one concept inside a StructureGroup. A concept is
// completed when all of its tasks are.
type StructureConcept struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	ParentID  *int64 `json:"parent_id"`
	Completed bool   `json:"completed"`
}

// StructureGroup is the tasks of one category and level.
type StructureGroup struct {
	Category  string             `json:"category"`
	Level     string             `json:"level"`
	Total     int                `json:"total"`
	Completed int                `json:"completed"`
	Concepts  []StructureConcept `json:"concepts"`
}

// Scope is the estimated learning scope of a path.
//
// EstimatedMinutes is the personalised duration: the original minutes of each
// task, halved for a concept that needs adapting. OriginalMinutes is the sum
// of the stored task durations, which are never changed.
type Scope struct {
	Tasks            int `json:"tasks"`
	Concepts         int `json:"concepts"`
	EstimatedMinutes int `json:"estimated_minutes"`
	OriginalMinutes  int `json:"original_minutes"`
}

// levelRank orders concept levels. Unknown levels rank 0.
func levelRank(level string) int {
	switch level {
	case levelBasic:
		return 1
	case levelIntermediate:
		return 2
	case levelAdvanced:
		return 3
	default:
		return 0
	}
}

// orderTasks returns a copy of tasks in Task_Order: sequence, then id.
func orderTasks(tasks []TaskRow) []TaskRow {
	out := make([]TaskRow, len(tasks))
	copy(out, tasks)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Sequence != out[j].Sequence {
			return out[i].Sequence < out[j].Sequence
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// firstIncomplete returns the Next_Task of an ordered list.
func firstIncomplete(ordered []TaskRow) (TaskRow, bool) {
	for _, t := range ordered {
		if !t.Completed {
			return t, true
		}
	}
	return TaskRow{}, false
}

// computeProgress calculates Progress from the task rows alone.
func computeProgress(tasks []TaskRow) Progress {
	p := Progress{TotalTasks: len(tasks), LastActivityAt: lastActivity(tasks)}
	for _, t := range tasks {
		if t.Completed {
			p.CompletedTasks++
		}
	}
	p.RemainingTasks = p.TotalTasks - p.CompletedTasks
	if p.TotalTasks > 0 {
		p.ProgressPercentage = float64(p.CompletedTasks) / float64(p.TotalTasks) * 100
	}
	return p
}

// statusOf returns the tasks in Task_Order with their position (from 1) and
// status: the Next_Task is current, completed tasks are completed and all
// others are upcoming.
func statusOf(tasks []TaskRow) []TaskItem {
	ordered := orderTasks(tasks)
	next, hasNext := firstIncomplete(ordered)
	items := make([]TaskItem, len(ordered))
	for i, t := range ordered {
		status := TaskStatusUpcoming
		switch {
		case t.Completed:
			status = TaskStatusCompleted
		case hasNext && t.ID == next.ID:
			status = TaskStatusCurrent
		}
		items[i] = taskItem(t, i+1, status)
	}
	return items
}

func taskItem(t TaskRow, position int, status string) TaskItem {
	item := TaskItem{
		ID:          t.ID,
		Position:    position,
		Status:      status,
		Completed:   t.Completed,
		CompletedAt: t.CompletedAt,
		Concept: ConceptInfo{
			ID:          t.ConceptID,
			Name:        t.ConceptName,
			Description: t.ConceptDescription,
			Level:       t.ConceptLevel,
			Category:    t.ConceptCategory,
		},
	}
	if t.TaskID != nil {
		info := &TaskInfo{
			Title:           deref(t.TaskTitle),
			Difficulty:      deref(t.TaskDifficulty),
			ExpectedOutcome: deref(t.ExpectedOutcome),
			Type:            deref(t.TaskType),
		}
		if t.EstimatedMinutes != nil {
			info.EstimatedMinutes = *t.EstimatedMinutes
		}
		item.Task = info
	}
	return item
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// learningStage is the concept level of the Next_Task, "completed" when all
// tasks are done and "not_started" when there are no tasks.
func learningStage(tasks []TaskRow) string {
	if len(tasks) == 0 {
		return StageNotStarted
	}
	next, ok := firstIncomplete(orderTasks(tasks))
	if !ok {
		return StageCompleted
	}
	return next.ConceptLevel
}

// primaryAction maps Progress to the primary action state.
func primaryAction(p Progress) string {
	switch {
	case p.TotalTasks == 0:
		return ActionStart
	case p.RemainingTasks == 0:
		return ActionCompleted
	default:
		return ActionContinue
	}
}

// neighbours returns the ids of the tasks before and after id in an already
// ordered list. ok is false when id is not in the list.
func neighbours(ordered []TaskRow, id int64) (prev, next *int64, ok bool) {
	for i, t := range ordered {
		if t.ID != id {
			continue
		}
		if i > 0 {
			v := ordered[i-1].ID
			prev = &v
		}
		if i < len(ordered)-1 {
			v := ordered[i+1].ID
			next = &v
		}
		return prev, next, true
	}
	return nil, nil, false
}

// groupGap groups the gap concepts by level. Concepts with status ignore go
// to Known only. Concepts of the tasks that the analysis does not report are
// added with status new, so the groups hold only gap or task concepts. A
// concept is addressed when a task references it. Each concept appears once,
// in input order, and concepts with an unknown level are left out.
func groupGap(concepts []GapConcept, tasks []TaskRow) GapGroups {
	groups := GapGroups{
		Basic:        []GapConcept{},
		Intermediate: []GapConcept{},
		Advanced:     []GapConcept{},
		Known:        []GapConcept{},
	}
	hasTask := make(map[int64]bool, len(tasks))
	for _, t := range tasks {
		hasTask[t.ConceptID] = true
	}

	all := make([]GapConcept, 0, len(concepts))
	seen := make(map[int64]bool, len(concepts))
	for _, c := range concepts {
		if !seen[c.ID] {
			seen[c.ID] = true
			all = append(all, c)
		}
	}
	for _, t := range orderTasks(tasks) {
		if seen[t.ConceptID] {
			continue
		}
		seen[t.ConceptID] = true
		all = append(all, GapConcept{
			ID:             t.ConceptID,
			Name:           t.ConceptName,
			Description:    t.ConceptDescription,
			Level:          t.ConceptLevel,
			Category:       t.ConceptCategory,
			LearningStatus: statusNew,
		})
	}

	for _, c := range all {
		c.Addressed = hasTask[c.ID]
		if c.LearningStatus == statusIgnore {
			groups.Known = append(groups.Known, c)
			continue
		}
		switch c.Level {
		case levelBasic:
			groups.Basic = append(groups.Basic, c)
		case levelIntermediate:
			groups.Intermediate = append(groups.Intermediate, c)
		case levelAdvanced:
			groups.Advanced = append(groups.Advanced, c)
		}
	}
	return groups
}

// buildStructure groups tasks by concept category and level, in the order
// the groups first appear in Task_Order. Each group counts its tasks and its
// completed tasks and lists its distinct concepts with the parent link.
func buildStructure(tasks []TaskRow) []StructureGroup {
	type key struct{ category, level string }
	groups := []StructureGroup{}
	index := map[key]int{}
	conceptPos := map[key]map[int64]int{}

	for _, t := range orderTasks(tasks) {
		k := key{t.ConceptCategory, t.ConceptLevel}
		gi, ok := index[k]
		if !ok {
			gi = len(groups)
			index[k] = gi
			conceptPos[k] = map[int64]int{}
			groups = append(groups, StructureGroup{
				Category: k.category,
				Level:    k.level,
				Concepts: []StructureConcept{},
			})
		}
		g := &groups[gi]
		g.Total++
		if t.Completed {
			g.Completed++
		}
		ci, ok := conceptPos[k][t.ConceptID]
		if !ok {
			ci = len(g.Concepts)
			conceptPos[k][t.ConceptID] = ci
			g.Concepts = append(g.Concepts, StructureConcept{
				ID:        t.ConceptID,
				Name:      t.ConceptName,
				ParentID:  t.ConceptParentID,
				Completed: true,
			})
		}
		if !t.Completed {
			g.Concepts[ci].Completed = false
		}
	}
	return groups
}

// difficultyOf is the highest concept level among the tasks, or "" when
// there are none.
func difficultyOf(tasks []TaskRow) string {
	best := ""
	for _, t := range tasks {
		if levelRank(t.ConceptLevel) > levelRank(best) {
			best = t.ConceptLevel
		}
	}
	return best
}

// scopeOf counts the tasks, the distinct concepts and the estimated minutes
// of the tasks that have a task definition.
func scopeOf(tasks []TaskRow) Scope {
	s := Scope{Tasks: len(tasks)}
	concepts := make(map[int64]struct{}, len(tasks))
	for _, t := range tasks {
		concepts[t.ConceptID] = struct{}{}
		if t.TaskID != nil && t.EstimatedMinutes != nil {
			s.EstimatedMinutes += int(*t.EstimatedMinutes)
			s.OriginalMinutes += int(*t.EstimatedMinutes)
		}
	}
	s.Concepts = len(concepts)
	return s
}

// lastActivity is the latest completed_at among completed tasks, or nil.
func lastActivity(tasks []TaskRow) *time.Time {
	var latest *time.Time
	for _, t := range tasks {
		if !t.Completed || t.CompletedAt == nil {
			continue
		}
		if latest == nil || t.CompletedAt.After(*latest) {
			v := *t.CompletedAt
			latest = &v
		}
	}
	return latest
}

// courseDescription composes the course description from the target skill,
// its language and the task and concept counts.
func courseDescription(skill GapSkill, scope Scope) string {
	subject := skill.Name
	if skill.Language != "" && skill.Language != skill.Name {
		subject = fmt.Sprintf("%s (%s)", skill.Name, skill.Language)
	}
	return fmt.Sprintf("Learn %s through %s covering %s.",
		subject, plural(scope.Tasks, "task"), plural(scope.Concepts, "concept"))
}

func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
