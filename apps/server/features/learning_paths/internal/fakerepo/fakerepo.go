// Package fakerepo is an in-memory learning_paths repository for service and
// property tests. It enforces the same rules as the PostgreSQL repository:
// every read and write is scoped to the owning user, tasks keep the order in
// which they were assigned, completed_at is set and cleared with the completed
// flag, and user_path.completed follows its tasks.
package fakerepo

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// Repo implements repositories.Repository in memory. The zero value is not
// usable, call New.
type Repo struct {
	mu sync.Mutex

	skills      map[int64]repositories.SkillRef
	conceptRows map[int64][]repositories.TaskRow // seeded task templates by concept id

	paths  []*path
	nextID int64
	now    func() time.Time
}

type path struct {
	userID string
	repositories.UserPath
	tasks []*repositories.TaskRow
}

var _ repositories.Repository = (*Repo)(nil)

// New returns an empty repository.
func New() *Repo {
	return &Repo{
		skills:      map[int64]repositories.SkillRef{},
		conceptRows: map[int64][]repositories.TaskRow{},
		nextID:      1,
		now:         time.Now,
	}
}

// SetClock replaces the clock used for timestamps.
func (r *Repo) SetClock(now func() time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.now = now
}

// AddSkill registers a skill that paths can target.
func (r *Repo) AddSkill(s repositories.SkillRef) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.skills[s.ID] = s
}

// SetConceptTasks registers the seeded tasks of a concept, in position order.
// Only the task definition and concept fields of each row are used. The ids,
// path id, sequence and completion fields are assigned by StartPath.
func (r *Repo) SetConceptTasks(conceptID int64, tasks ...repositories.TaskRow) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows := make([]repositories.TaskRow, len(tasks))
	for i, t := range tasks {
		t.ConceptID = conceptID
		rows[i] = t
	}
	r.conceptRows[conceptID] = rows
}

// ListTutorableSkills returns every registered skill ordered by id.
func (r *Repo) ListTutorableSkills(_ context.Context) ([]repositories.SkillRef, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]repositories.SkillRef, 0, len(r.skills))
	for _, s := range r.skills {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ListUserPaths returns the user's paths, newest first.
func (r *Repo) ListUserPaths(_ context.Context, userID string) ([]repositories.UserPath, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []repositories.UserPath{}
	for i := len(r.paths) - 1; i >= 0; i-- {
		if r.paths[i].userID == userID {
			out = append(out, r.paths[i].UserPath)
		}
	}
	return out, nil
}

// CreatePathWithTasks always creates a new path, like the PostgreSQL version.
func (r *Repo) CreatePathWithTasks(_ context.Context, userID string, skillID int64, conceptIDs []int64) (repositories.GeneratedPath, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.create(userID, skillID, conceptIDs)
}

// StartPath returns the user's oldest path for the skill, or creates one. It
// is idempotent per user and skill.
func (r *Repo) StartPath(_ context.Context, userID string, skillID int64, conceptIDs []int64) (repositories.StartedPath, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p := r.findBySkill(userID, skillID); p != nil {
		return repositories.StartedPath{
			GeneratedPath: repositories.GeneratedPath{UserPath: p.UserPath, TaskCount: int64(len(p.tasks))},
		}, nil
	}
	g, err := r.create(userID, skillID, conceptIDs)
	if err != nil {
		return repositories.StartedPath{}, err
	}
	if g.TaskCount == 0 {
		r.paths = r.paths[:len(r.paths)-1]
		return repositories.StartedPath{}, repositories.ErrNoTasks
	}
	return repositories.StartedPath{GeneratedPath: g, Created: true}, nil
}

// GetPath returns the path when it belongs to the user.
func (r *Repo) GetPath(_ context.Context, userID string, pathID int64) (repositories.UserPath, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.owned(userID, pathID)
	if p == nil {
		return repositories.UserPath{}, repositories.ErrPathNotFound
	}
	return p.UserPath, nil
}

// FindPathBySkill returns the user's oldest path for the skill.
func (r *Repo) FindPathBySkill(_ context.Context, userID string, skillID int64) (repositories.UserPath, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.findBySkill(userID, skillID)
	if p == nil {
		return repositories.UserPath{}, false, nil
	}
	return p.UserPath, true, nil
}

// ListPathTasks returns the path's tasks ordered by sequence then id.
func (r *Repo) ListPathTasks(_ context.Context, userID string, pathID int64) ([]repositories.TaskRow, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.owned(userID, pathID)
	if p == nil {
		return nil, repositories.ErrPathNotFound
	}
	out := make([]repositories.TaskRow, 0, len(p.tasks))
	for _, t := range p.tasks {
		out = append(out, copyRow(*t))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Sequence != out[j].Sequence {
			return out[i].Sequence < out[j].Sequence
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// SetTaskCompleted sets or clears a task's completion and syncs the path.
// Completing an already completed task keeps its original completed_at.
func (r *Repo) SetTaskCompleted(_ context.Context, userID string, pathID, taskID int64, completed bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.owned(userID, pathID)
	if p == nil {
		return repositories.ErrTaskNotFound
	}
	var task *repositories.TaskRow
	for _, t := range p.tasks {
		if t.ID == taskID {
			task = t
			break
		}
	}
	if task == nil {
		return repositories.ErrTaskNotFound
	}
	now := r.now()
	task.Completed = completed
	switch {
	case !completed:
		task.CompletedAt = nil
	case task.CompletedAt == nil:
		task.CompletedAt = &now
	}
	all := true
	for _, t := range p.tasks {
		if !t.Completed {
			all = false
			break
		}
	}
	p.Completed = all
	p.UpdatedAt = now
	return nil
}

func (r *Repo) create(userID string, skillID int64, conceptIDs []int64) (repositories.GeneratedPath, error) {
	skill, ok := r.skills[skillID]
	if !ok {
		return repositories.GeneratedPath{}, repositories.ErrSkillNotFound
	}
	now := r.now()
	p := &path{userID: userID, UserPath: repositories.UserPath{
		ID: r.nextID, SkillID: skillID, SkillName: skill.Name, SkillType: skill.Type,
		StartedAt: now, UpdatedAt: now,
	}}
	r.nextID++
	seq := 0
	for _, cid := range conceptIDs {
		for _, tpl := range r.conceptRows[cid] {
			seq++
			row := copyRow(tpl)
			row.ID = r.nextID
			r.nextID++
			row.PathID = p.ID
			row.Sequence = seq
			row.Completed = false
			row.CompletedAt = nil
			p.tasks = append(p.tasks, &row)
		}
	}
	r.paths = append(r.paths, p)
	return repositories.GeneratedPath{UserPath: p.UserPath, TaskCount: int64(len(p.tasks))}, nil
}

func (r *Repo) owned(userID string, pathID int64) *path {
	for _, p := range r.paths {
		if p.ID == pathID && p.userID == userID {
			return p
		}
	}
	return nil
}

func (r *Repo) findBySkill(userID string, skillID int64) *path {
	for _, p := range r.paths {
		if p.userID == userID && p.SkillID == skillID {
			return p
		}
	}
	return nil
}

func copyRow(t repositories.TaskRow) repositories.TaskRow {
	if t.CompletedAt != nil {
		c := *t.CompletedAt
		t.CompletedAt = &c
	}
	return t
}

// ListPathStats aggregates each of the user's paths, newest first.
func (r *Repo) ListPathStats(_ context.Context, userID string) ([]repositories.PathStats, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []repositories.PathStats{}
	for i := len(r.paths) - 1; i >= 0; i-- {
		p := r.paths[i]
		if p.userID != userID {
			continue
		}
		st := repositories.PathStats{UserPath: p.UserPath, TotalTasks: int64(len(p.tasks))}
		var next *repositories.TaskRow
		for _, t := range p.tasks {
			if t.Completed {
				st.CompletedTasks++
				if t.CompletedAt != nil && (st.LastCompletedAt == nil || t.CompletedAt.After(*st.LastCompletedAt)) {
					v := *t.CompletedAt
					st.LastCompletedAt = &v
				}
				continue
			}
			if next == nil || t.Sequence < next.Sequence || (t.Sequence == next.Sequence && t.ID < next.ID) {
				next = t
			}
		}
		if next != nil {
			id := next.ID
			st.NextTaskID = &id
		}
		out = append(out, st)
	}
	return out, nil
}

// ListLearningDays returns the distinct local dates of the user's task
// completions in tz, newest first, as midnight UTC values.
func (r *Repo) ListLearningDays(_ context.Context, userID, tz string) ([]time.Time, error) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	seen := map[time.Time]bool{}
	for _, p := range r.paths {
		if p.userID != userID {
			continue
		}
		for _, t := range p.tasks {
			if !t.Completed || t.CompletedAt == nil {
				continue
			}
			y, m, d := t.CompletedAt.In(loc).Date()
			seen[time.Date(y, m, d, 0, 0, 0, 0, time.UTC)] = true
		}
	}
	out := make([]time.Time, 0, len(seen))
	for d := range seen {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].After(out[j]) })
	return out, nil
}

// SetCompletedAt overrides the completion time of a task, for tests that need
// activity on specific days. It reports whether the task was found.
func (r *Repo) SetCompletedAt(userID string, pathID, taskID int64, at time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.owned(userID, pathID)
	if p == nil {
		return false
	}
	for _, t := range p.tasks {
		if t.ID == taskID {
			t.Completed = true
			t.CompletedAt = &at
			return true
		}
	}
	return false
}
