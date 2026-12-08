package services

import (
	"testing"

	"pgregory.net/rapid"
)

// Feature: task-workspace-redesign, Property 6: Neighbour references
// Validates: Requirements 3.4, 3.5
func TestTaskOverviewNeighboursProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo, _, s := lpsvcFixture(lpsvcSolvable(lpsvcDrawConcepts(t)))
		ctx := lpsvcCtx(t, "user-a")
		start, err := s.StartPath(ctx, lpsvcSkillID)
		if err != nil {
			t.Fatalf("start: %v", err)
		}
		pathID := start.Path.ID
		items, err := s.ListTasks(ctx, pathID)
		if err != nil {
			t.Fatalf("ListTasks: %v", err)
		}

		// Complete any subset of tasks, so completed tasks may follow the
		// current one.
		done := make([]bool, len(items))
		for i, it := range items {
			if rapid.Bool().Draw(t, "complete") {
				if err := repo.CompleteTask(ctx, "user-a", pathID, it.ID); err != nil {
					t.Fatalf("CompleteTask: %v", err)
				}
				done[i] = true
			}
		}

		// Expected access in Task_Order: completed, the first incomplete is
		// current, the rest are locked.
		want := make([]Access, len(items))
		seenCurrent := false
		for i := range items {
			switch {
			case done[i]:
				want[i] = AccessCompleted
			case !seenCurrent:
				want[i] = AccessCurrent
				seenCurrent = true
			default:
				want[i] = AccessLocked
			}
		}

		// Accessible targets only: a locked task returns *TaskLockedError.
		var targets []int
		for i, a := range want {
			if a != AccessLocked {
				targets = append(targets, i)
			}
		}
		idx := targets[rapid.IntRange(0, len(targets)-1).Draw(t, "target")]

		got, err := s.GetTaskOverview(ctx, pathID, items[idx].ID)
		if err != nil {
			t.Fatalf("GetTaskOverview(index %d): %v", idx, err)
		}

		check := func(name string, n *TaskNeighbour, at int) {
			if at < 0 || at >= len(items) {
				if n != nil {
					t.Fatalf("%s = %+v, want nil at index %d of %d", name, *n, idx, len(items))
				}
				return
			}
			if n == nil {
				t.Fatalf("%s is nil, want task %d", name, items[at].ID)
			}
			if n.ID != items[at].ID {
				t.Fatalf("%s id = %d, want %d", name, n.ID, items[at].ID)
			}
			if n.Access != want[at] {
				t.Fatalf("%s access = %q, want %q", name, n.Access, want[at])
			}
			if (n.Title == nil) != (n.Access == AccessLocked) {
				t.Fatalf("%s title nil = %v with access %q", name, n.Title == nil, n.Access)
			}
		}
		check("previous", got.Previous, idx-1)
		check("next", got.Next, idx+1)
	})
}
