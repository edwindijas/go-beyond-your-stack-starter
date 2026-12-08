package services

import (
	"errors"
	"testing"
)

func TestComputeAccess(t *testing.T) {
	row := func(id, seq int64, done bool) TaskRow { return TaskRow{ID: id, Sequence: int(seq), Completed: done} }
	tests := []struct {
		name string
		in   []TaskRow
		want map[int64]Access
	}{
		{"empty", nil, map[int64]Access{}},
		{"none done", []TaskRow{row(1, 1, false), row(2, 2, false), row(3, 3, false)},
			map[int64]Access{1: AccessCurrent, 2: AccessLocked, 3: AccessLocked}},
		{"some done", []TaskRow{row(1, 1, true), row(2, 2, false), row(3, 3, false)},
			map[int64]Access{1: AccessCompleted, 2: AccessCurrent, 3: AccessLocked}},
		{"completed after current stays completed", []TaskRow{row(1, 1, false), row(2, 2, true)},
			map[int64]Access{1: AccessCurrent, 2: AccessCompleted}},
		{"all done", []TaskRow{row(1, 1, true), row(2, 2, true)},
			map[int64]Access{1: AccessCompleted, 2: AccessCompleted}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := computeAccess(orderTasks(tt.in))
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for id, a := range tt.want {
				if got[id] != a {
					t.Fatalf("task %d = %q, want %q", id, got[id], a)
				}
			}
		})
	}
}

func TestRequireAccessible(t *testing.T) {
	owner, other := lpsvcCtx(t, "owner"), lpsvcCtx(t, "other")
	repo, _, s := lpsvcFixture(lpsvcDefaultConcepts())
	res := lpsvcMustStart(t, s, owner)
	rows, err := repo.ListPathTasks(owner, "owner", res.Path.ID)
	if err != nil || len(rows) != 3 {
		t.Fatalf("ListPathTasks = %d rows, %v", len(rows), err)
	}
	ordered := orderTasks(toTaskRows(rows))
	first, second, third := ordered[0], ordered[1], ordered[2]

	task, list, access, err := s.requireAccessible(owner, "owner", res.Path.ID, first.ID)
	if err != nil || access != AccessCurrent || task.ID != first.ID || len(list) != 3 {
		t.Fatalf("current: %+v %v %v", task, access, err)
	}

	_, _, _, err = s.requireAccessible(owner, "owner", res.Path.ID, third.ID)
	var locked *TaskLockedError
	if !errors.As(err, &locked) || locked.CurrentTaskID != first.ID {
		t.Fatalf("locked: err = %v, want TaskLockedError for %d", err, first.ID)
	}

	if _, _, _, err = s.requireAccessible(owner, "owner", res.Path.ID, third.ID+1000); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("missing task: err = %v", err)
	}
	if _, _, _, err = s.requireAccessible(other, "other", res.Path.ID, first.ID); !errors.Is(err, ErrPathNotFound) {
		t.Fatalf("foreign path: err = %v", err)
	}

	lpsvcMustSolve(t, repo, s, owner, "owner", res.Path.ID, first.ID)
	if _, _, access, err = s.requireAccessible(owner, "owner", res.Path.ID, first.ID); err != nil || access != AccessCompleted {
		t.Fatalf("completed: %v %v", access, err)
	}
	if _, _, access, err = s.requireAccessible(owner, "owner", res.Path.ID, second.ID); err != nil || access != AccessCurrent {
		t.Fatalf("next current: %v %v", access, err)
	}
}
