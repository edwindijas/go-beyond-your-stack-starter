package services

import (
	"context"
	"fmt"
)

// Access is the state of a task relative to the Current_Task.
type Access string

const (
	// AccessCompleted marks a completed task.
	AccessCompleted Access = "completed"
	// AccessCurrent marks the first incomplete task in Task_Order.
	AccessCurrent Access = "current"
	// AccessLocked marks an incomplete task that comes after the current one.
	AccessLocked Access = "locked"
)

// computeAccess maps each task id to its Access. ordered must be in
// Task_Order. A completed task is always completed, even after the current
// task. When no task is incomplete, every task is completed.
func computeAccess(ordered []TaskRow) map[int64]Access {
	current, hasCurrent := firstIncomplete(ordered)
	out := make(map[int64]Access, len(ordered))
	for _, t := range ordered {
		switch {
		case t.Completed:
			out[t.ID] = AccessCompleted
		case hasCurrent && t.ID == current.ID:
			out[t.ID] = AccessCurrent
		default:
			out[t.ID] = AccessLocked
		}
	}
	return out
}

// TaskLockedError means the task comes after the Current_Task. It names the
// current task so that the client can send the learner there.
type TaskLockedError struct{ CurrentTaskID int64 }

// Error implements error.
func (e *TaskLockedError) Error() string {
	return fmt.Sprintf("task is locked: complete task %d first", e.CurrentTaskID)
}

// requireAccessible loads the path and its tasks from the repository and
// checks that the task can be opened. It returns the task row, the tasks in
// Task_Order and the task's Access. A path that is not the caller's gives
// ErrPathNotFound (the controller folds it into the task 404), a task that is
// not in the path gives ErrTaskNotFound, and a locked task gives
// *TaskLockedError.
func (s *Service) requireAccessible(ctx context.Context, uid string, pathID, taskID int64) (TaskRow, []TaskRow, Access, error) {
	if _, err := s.repo.GetPath(ctx, uid, pathID); err != nil {
		return TaskRow{}, nil, "", err
	}
	rows, err := s.loadTasks(ctx, uid, pathID)
	if err != nil {
		return TaskRow{}, nil, "", err
	}
	ordered := orderTasks(rows)
	var task TaskRow
	found := false
	for _, t := range ordered {
		if t.ID == taskID {
			task, found = t, true
			break
		}
	}
	if !found {
		return TaskRow{}, nil, "", ErrTaskNotFound
	}
	access := computeAccess(ordered)[taskID]
	if access == AccessLocked {
		current, _ := firstIncomplete(ordered) // a locked task implies one exists
		return TaskRow{}, nil, "", &TaskLockedError{CurrentTaskID: current.ID}
	}
	return task, ordered, access, nil
}
