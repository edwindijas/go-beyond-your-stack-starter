package services

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// lpsvcDrawConcepts draws 1 to 5 concepts with one to three tasks each.
func lpsvcDrawConcepts(t *rapid.T) []lpsvcConcept {
	n := rapid.IntRange(1, 5).Draw(t, "concepts")
	out := make([]lpsvcConcept, n)
	for i := range out {
		out[i] = lpsvcConcept{
			id:    int64(10 + i),
			level: rapid.SampledFrom([]string{levelBasic, levelIntermediate, levelAdvanced}).Draw(t, "level"),
			tasks: rapid.IntRange(1, 3).Draw(t, "tasks"),
			bare:  rapid.Bool().Draw(t, "bare"),
		}
	}
	return out
}

// lpsvcSolvable gives every concept a task definition, so its tasks have a
// question and can be completed through SubmitAnswer.
func lpsvcSolvable(cs []lpsvcConcept) []lpsvcConcept {
	for i := range cs {
		cs[i].bare = false
	}
	return cs
}

// lpsvcSnapshot is the stored state of one user's paths.
type lpsvcSnapshot struct {
	Paths []repositories.UserPath
	Tasks map[int64][]repositories.TaskRow
}

func lpsvcTake(t *rapid.T, repo repositories.Repository, user string) lpsvcSnapshot {
	ctx := lpsvcCtx(t, user)
	paths, err := repo.ListUserPaths(ctx, user)
	if err != nil {
		t.Fatalf("ListUserPaths: %v", err)
	}
	snap := lpsvcSnapshot{Paths: paths, Tasks: map[int64][]repositories.TaskRow{}}
	for _, p := range paths {
		rows, err := repo.ListPathTasks(ctx, user, p.ID)
		if err != nil {
			t.Fatalf("ListPathTasks: %v", err)
		}
		snap.Tasks[p.ID] = rows
	}
	return snap
}

// TestProperty9_StartIdempotence validates Property 9.
//
// **Validates: Requirements 4.4, 4.5**
func TestProperty9_StartIdempotence(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		concepts := lpsvcDrawConcepts(t)
		repo, gap, s := lpsvcFixture(concepts)
		ctx := lpsvcCtx(t, "user-a")

		first, err := s.StartPath(ctx, lpsvcSkillID)
		if errors.Is(err, ErrNothingToLearn) {
			// Every drawn concept has at least one task, so this cannot happen.
			t.Fatalf("unexpected ErrNothingToLearn")
		}
		if err != nil {
			t.Fatalf("first start: %v", err)
		}
		if !first.Created {
			t.Fatalf("first start reported created=false")
		}
		before := lpsvcTake(t, repo, "user-a")

		for i, n := 0, rapid.IntRange(1, 6).Draw(t, "repeats"); i < n; i++ {
			// Later calls may see a different gap; the stored path must not change.
			if rapid.Bool().Draw(t, "shrinkGap") {
				gap.ids = gap.ids[:rapid.IntRange(0, len(gap.ids)).Draw(t, "keep")]
			}
			again, err := s.StartPath(ctx, lpsvcSkillID)
			if err != nil {
				t.Fatalf("repeat start %d: %v", i, err)
			}
			if again.Created || again.Path.ID != first.Path.ID || again.TaskCount != first.TaskCount {
				t.Fatalf("repeat %d = %+v, want existing path %d", i, again, first.Path.ID)
			}
		}
		after := lpsvcTake(t, repo, "user-a")
		if len(after.Paths) != 1 {
			t.Fatalf("paths = %d, want 1", len(after.Paths))
		}
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("stored state changed by repeated start")
		}
	})
}

// TestProperty10_CompletionInvariants validates Property 10.
//
// **Validates: Requirements 7.2, 7.3, 7.4, 7.5**
func TestProperty10_CompletionInvariants(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo, _, s := lpsvcFixture(lpsvcSolvable(lpsvcDrawConcepts(t)))
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		repo.SetClock(func() time.Time { now = now.Add(time.Minute); return now })
		ctx := lpsvcCtx(t, "user-a")
		start, err := s.StartPath(ctx, lpsvcSkillID)
		if err != nil {
			t.Fatalf("start: %v", err)
		}
		items, err := s.ListTasks(ctx, start.Path.ID)
		if err != nil {
			t.Fatalf("ListTasks: %v", err)
		}

		stamps := map[int64]time.Time{}
		ops := rapid.IntRange(1, 25).Draw(t, "ops")
		for i := 0; i < ops; i++ {
			it := items[rapid.IntRange(0, len(items)-1).Draw(t, "task")]
			const completed = true // tasks are never reopened
			res := lpsvcMustSolve(t, repo, s, ctx, "user-a", start.Path.ID, it.ID)
			if res.Task.Completed != completed || (res.Task.CompletedAt != nil) != completed {
				t.Fatalf("task = %+v, want completed=%v with matching completed_at", res.Task, completed)
			}
			if prev, had := stamps[it.ID]; had && completed && !res.Task.CompletedAt.Equal(prev) {
				t.Fatalf("completed_at changed on repeat completion: %v -> %v", prev, res.Task.CompletedAt)
			}
			if completed {
				stamps[it.ID] = *res.Task.CompletedAt
			} else {
				delete(stamps, it.ID)
			}

			rows, _ := repo.ListPathTasks(ctx, "user-a", start.Path.ID)
			all := true
			for _, r := range rows {
				all = all && r.Completed
				if r.Completed != (r.CompletedAt != nil) {
					t.Fatalf("row %d completed=%v completed_at=%v", r.ID, r.Completed, r.CompletedAt)
				}
			}
			p, _ := repo.GetPath(ctx, "user-a", start.Path.ID)
			if p.Completed != all {
				t.Fatalf("path completed=%v, all tasks completed=%v", p.Completed, all)
			}
		}
	})
}

// TestProperty11_ReadsDoNotMutate validates Property 11.
//
// **Validates: Requirements 7.1**
func TestProperty11_ReadsDoNotMutate(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo, _, s := lpsvcFixture(lpsvcSolvable(lpsvcDrawConcepts(t)))
		ctx := lpsvcCtx(t, "user-a")
		start, err := s.StartPath(ctx, lpsvcSkillID)
		if err != nil {
			t.Fatalf("start: %v", err)
		}
		items, _ := s.ListTasks(ctx, start.Path.ID)
		for _, it := range items {
			if rapid.Bool().Draw(t, "preComplete") {
				lpsvcMustSolve(t, repo, s, ctx, "user-a", start.Path.ID, it.ID)
			}
		}
		before := lpsvcTake(t, repo, "user-a")

		reads := []func() error{
			func() error { _, err := s.GetOverview(ctx, start.Path.ID); return err },
			func() error { _, err := s.ListTasks(ctx, start.Path.ID); return err },
			func() error { _, err := s.GetProgress(ctx, start.Path.ID); return err },
			func() error {
				_, err := s.GetTaskOverview(ctx, start.Path.ID, items[rapid.IntRange(0, len(items)-1).Draw(t, "task")].ID)
				var locked *TaskLockedError
				if errors.As(err, &locked) {
					return nil // a locked task is refused, which is not a failure here
				}
				return err
			},
			func() error { _, err := s.PreviewPath(ctx, lpsvcSkillID); return err },
			func() error { _, err := s.ListUserPaths(ctx); return err },
		}
		for i, n := 0, rapid.IntRange(1, 12).Draw(t, "reads"); i < n; i++ {
			if err := reads[rapid.IntRange(0, len(reads)-1).Draw(t, "read")](); err != nil {
				t.Fatalf("read failed: %v", err)
			}
		}
		if after := lpsvcTake(t, repo, "user-a"); !reflect.DeepEqual(before, after) {
			t.Fatalf("stored state changed by reads")
		}
	})
}

// TestProperty12_CrossUserIsolation validates Property 12.
//
// **Validates: Requirements 1.8, 5.7, 6.6, 11.3**
func TestProperty12_CrossUserIsolation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo, _, s := lpsvcFixture(lpsvcDrawConcepts(t))
		owner, other := lpsvcCtx(t, "user-a"), lpsvcCtx(t, "user-b")
		start, err := s.StartPath(owner, lpsvcSkillID)
		if err != nil {
			t.Fatalf("start: %v", err)
		}
		items, _ := s.ListTasks(owner, start.Path.ID)
		before := lpsvcTake(t, repo, "user-a")

		pathID := start.Path.ID
		taskID := items[rapid.IntRange(0, len(items)-1).Draw(t, "task")].ID
		missingPath := pathID + int64(rapid.IntRange(1000, 5000).Draw(t, "offset"))
		missingTask := taskID + int64(rapid.IntRange(1000, 5000).Draw(t, "offset"))

		type call func(pid, tid int64) error
		calls := map[string]call{
			"overview": func(pid, _ int64) error { _, err := s.GetOverview(other, pid); return err },
			"tasks":    func(pid, _ int64) error { _, err := s.ListTasks(other, pid); return err },
			"progress": func(pid, _ int64) error { _, err := s.GetProgress(other, pid); return err },
			"task":     func(pid, tid int64) error { _, err := s.GetTaskOverview(other, pid, tid); return err },
			"complete": func(pid, tid int64) error { _, err := s.SubmitAnswer(other, pid, tid, "a", ""); return err },
		}
		for name, c := range calls {
			foreign, missing := c(pathID, taskID), c(missingPath, missingTask)
			if foreign == nil || !errors.Is(foreign, missing) || foreign.Error() != missing.Error() {
				t.Fatalf("%s: foreign path error %v differs from missing path error %v", name, foreign, missing)
			}
		}
		if after := lpsvcTake(t, repo, "user-a"); !reflect.DeepEqual(before, after) {
			t.Fatalf("owner's rows changed: %s", fmt.Sprint(after))
		}
		if mine := lpsvcTake(t, repo, "user-b"); len(mine.Paths) != 0 {
			t.Fatalf("other user gained paths: %v", mine.Paths)
		}
	})
}
