package services

import (
	"reflect"
	"testing"

	"pgregory.net/rapid"
)

// p4OpenIndexes returns the positions of the tasks that are not completed.
func p4OpenIndexes(items []TaskItem) []int {
	var open []int
	for i, it := range items {
		if !it.Completed {
			open = append(open, i)
		}
	}
	return open
}

// Property 4: A correct submission completes the task and updates progress.
//
// **Validates: Requirements 6.1, 6.5**
func TestProperty4_CorrectSubmissionUpdatesProgress(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo, _, s := lpsvcFixture(lpsvcSolvable(lpsvcDrawConcepts(t)))
		ctx := lpsvcCtx(t, "user-a")
		start, err := s.StartPath(ctx, lpsvcSkillID)
		if err != nil {
			t.Fatalf("StartPath: %v", err)
		}
		pid := start.Path.ID
		items, err := s.ListTasks(ctx, pid)
		if err != nil {
			t.Fatalf("ListTasks: %v", err)
		}

		// Reach an arbitrary state by solving some tasks first, keeping one open.
		// Tasks unlock in order, so complete a prefix.
		for i := range items {
			if i == len(items)-1 || !rapid.Bool().Draw(t, "preComplete") {
				break
			}
			lpsvcMustSolve(t, repo, s, ctx, "user-a", pid, items[i].ID)
		}

		before, err := s.ListTasks(ctx, pid)
		if err != nil {
			t.Fatalf("ListTasks: %v", err)
		}
		pBefore, err := s.GetProgress(ctx, pid)
		if err != nil {
			t.Fatalf("GetProgress: %v", err)
		}
		open := p4OpenIndexes(before)
		if len(open) == 0 {
			t.Skip("no open task")
		}
		target := before[open[0]] // only the current task is unlocked

		v := lpsvcMustSolve(t, repo, s, ctx, "user-a", pid, target.ID)
		if !v.Task.Completed || v.Task.CompletedAt == nil {
			t.Fatalf("task not completed: %+v", v.Task)
		}

		after, err := s.ListTasks(ctx, pid)
		if err != nil {
			t.Fatalf("ListTasks: %v", err)
		}
		pAfter, err := s.GetProgress(ctx, pid)
		if err != nil {
			t.Fatalf("GetProgress: %v", err)
		}

		if len(after) != len(before) {
			t.Fatalf("task count changed: %d -> %d", len(before), len(after))
		}
		for i := range after {
			if before[i].ID == target.ID {
				if !after[i].Completed || after[i].CompletedAt == nil {
					t.Fatalf("target not completed: %+v", after[i])
				}
				continue
			}
			if !reflect.DeepEqual(before[i].Concept, after[i].Concept) ||
				before[i].Completed != after[i].Completed ||
				!reflect.DeepEqual(before[i].CompletedAt, after[i].CompletedAt) ||
				before[i].ID != after[i].ID || before[i].Position != after[i].Position {
				t.Fatalf("other task %d changed:\nbefore %+v\nafter  %+v", before[i].ID, before[i], after[i])
			}
		}
		if pAfter.Progress.CompletedTasks != pBefore.Progress.CompletedTasks+1 {
			t.Fatalf("completed_tasks %d -> %d, want +1", pBefore.Progress.CompletedTasks, pAfter.Progress.CompletedTasks)
		}
		if pAfter.Progress.RemainingTasks != pBefore.Progress.RemainingTasks-1 {
			t.Fatalf("remaining_tasks %d -> %d, want -1", pBefore.Progress.RemainingTasks, pAfter.Progress.RemainingTasks)
		}
	})
}
