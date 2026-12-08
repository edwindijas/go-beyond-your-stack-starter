package services

import (
	"errors"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// lpsubFixture starts a path whose first concept has two code-writing tasks
// (languages go and python) and whose second concept has one exercise task.
func lpsubFixture(t *testing.T) (ctxUser string, s *Service, pathID int64, tasks []TaskRow) {
	t.Helper()
	repo, _, s := lpsvcFixture(lpsvcDefaultConcepts())
	rows := make([]repositories.TaskRow, 2)
	for i := range rows {
		id := int64(1000 + i)
		title, typ, diff := "write", taskTypeCodeWriting, levelBasic
		rows[i] = repositories.TaskRow{
			ConceptName: "concept", ConceptLevel: levelBasic, ConceptCategory: "core",
			TaskID: &id, TaskTitle: &title, TaskType: &typ, TaskDifficulty: &diff,
			Languages: []string{"go", "python"},
		}
	}
	repo.SetConceptTasks(10, rows...)
	ctx := lpsvcCtx(t, "owner")
	res := lpsvcMustStart(t, s, ctx)
	list, err := repo.ListPathTasks(ctx, "owner", res.Path.ID)
	if err != nil {
		t.Fatal(err)
	}
	return "owner", s, res.Path.ID, orderTasks(toTaskRows(list))
}

func TestCreateSubmission(t *testing.T) {
	user, s, pathID, tasks := lpsubFixture(t)
	ctx := lpsvcCtx(t, user)
	first, exercise := tasks[0], tasks[2]

	t.Run("stores a pending submission and keeps the task open", func(t *testing.T) {
		got, err := s.CreateSubmission(ctx, pathID, first.ID, "go", "package main")
		if err != nil || got.Status != "pending" || got.Language != "go" || got.Code != "package main" || got.ID == 0 {
			t.Fatalf("got %+v, %v", got, err)
		}
		latest, err := s.LatestSubmission(ctx, pathID, first.ID)
		if err != nil || latest.ID != got.ID {
			t.Fatalf("latest = %+v, %v", latest, err)
		}
		task, _, access, err := s.requireAccessible(ctx, user, pathID, first.ID)
		if err != nil || access != AccessCurrent || task.Completed {
			t.Fatalf("task changed: %v %v", access, err)
		}
	})

	invalid := map[string]struct {
		taskID     int64
		lang, code string
	}{
		"wrong language": {first.ID, "rust", "x"},
		"empty language": {first.ID, "", "x"},
		"blank code":     {first.ID, "go", " \n\t"},
		"too long":       {first.ID, "go", strings.Repeat("é", maxSubmissionRunes+1)},
	}
	for name, c := range invalid {
		t.Run(name, func(t *testing.T) {
			if _, err := s.CreateSubmission(ctx, pathID, c.taskID, c.lang, c.code); !errors.Is(err, ErrInvalidSubmission) {
				t.Fatalf("err = %v", err)
			}
		})
	}

	t.Run("limit is inclusive", func(t *testing.T) {
		if _, err := s.CreateSubmission(ctx, pathID, first.ID, "go", strings.Repeat("é", maxSubmissionRunes)); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("locked task", func(t *testing.T) {
		if _, err := s.CreateSubmission(ctx, pathID, exercise.ID, "go", "x"); !isLocked(err) {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("bad ids and foreign user", func(t *testing.T) {
		if _, err := s.CreateSubmission(ctx, 0, first.ID, "go", "x"); !errors.Is(err, ErrInvalidID) {
			t.Fatalf("err = %v", err)
		}
		if _, err := s.CreateSubmission(ctx, pathID, first.ID+9999, "go", "x"); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("err = %v", err)
		}
		if _, err := s.CreateSubmission(lpsvcCtx(t, "other"), pathID, first.ID, "go", "x"); !errors.Is(err, ErrPathNotFound) {
			t.Fatalf("err = %v", err)
		}
	})
}

func isLocked(err error) bool {
	var l *TaskLockedError
	return errors.As(err, &l)
}

func TestCreateSubmissionCompletedTask(t *testing.T) {
	user, s, pathID, tasks := lpsubFixture(t)
	ctx := lpsvcCtx(t, user)
	if err := s.repo.CompleteTask(ctx, user, pathID, tasks[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateSubmission(ctx, pathID, tasks[0].ID, "go", "x"); !errors.Is(err, ErrTaskCompleted) {
		t.Fatalf("err = %v", err)
	}
	if _, err := s.CreateSubmission(ctx, pathID, tasks[1].ID, "go", "x"); err != nil {
		t.Fatalf("next task: %v", err)
	}
}

func TestCreateSubmissionRejectsOtherTaskTypes(t *testing.T) {
	repo, _, s := lpsvcFixture(lpsvcDefaultConcepts()) // exercise tasks
	ctx := lpsvcCtx(t, "owner")
	res := lpsvcMustStart(t, s, ctx)
	list, err := repo.ListPathTasks(ctx, "owner", res.Path.ID)
	if err != nil {
		t.Fatal(err)
	}
	first := orderTasks(toTaskRows(list))[0]
	if _, err := s.CreateSubmission(ctx, res.Path.ID, first.ID, "go", "x"); !errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("err = %v", err)
	}
}

func TestLatestSubmission(t *testing.T) {
	user, s, pathID, tasks := lpsubFixture(t)
	ctx := lpsvcCtx(t, user)
	if _, err := s.LatestSubmission(ctx, pathID, tasks[0].ID); !errors.Is(err, ErrSubmissionNotFound) {
		t.Fatalf("none: err = %v", err)
	}
	if _, err := s.CreateSubmission(ctx, pathID, tasks[0].ID, "go", "one"); err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateSubmission(ctx, pathID, tasks[0].ID, "python", "two")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.LatestSubmission(ctx, pathID, tasks[0].ID)
	if err != nil || got.ID != second.ID || got.Code != "two" {
		t.Fatalf("latest = %+v, %v", got, err)
	}
	if _, err := s.LatestSubmission(ctx, pathID, tasks[2].ID); !isLocked(err) {
		t.Fatalf("locked: err = %v", err)
	}
	if _, err := s.LatestSubmission(ctx, pathID, 0); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("id: err = %v", err)
	}
}
