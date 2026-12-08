package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// lpsvcTB is the part of testing.TB and rapid.T the helpers need.
type lpsvcTB interface {
	Helper()
	Fatalf(format string, args ...any)
}

// lpsvcVerifier treats the token as the user id.
type lpsvcVerifier struct{}

func (lpsvcVerifier) VerifyAccessToken(token string) (string, error) { return token, nil }

// lpsvcCtx returns a context carrying userID, built through the real
// Authenticate middleware.
func lpsvcCtx(t lpsvcTB, userID string) context.Context {
	t.Helper()
	var got context.Context
	h := middleware.Authenticate(lpsvcVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Context()
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+userID)
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got == nil {
		t.Fatalf("authenticate rejected user %q", userID)
	}
	return got
}

// lpsvcGap is a fake GapSource.
type lpsvcGap struct {
	ids      []int64
	analysis GapAnalysis
	err      error
}

func (g *lpsvcGap) MissingConceptIDs(context.Context, int64) ([]int64, error) {
	return g.ids, g.err
}

func (g *lpsvcGap) Analyze(context.Context, int64) (GapAnalysis, error) {
	return g.analysis, g.err
}

const lpsvcSkillID = 1

// lpsvcTaskSpec describes the seeded task of one concept. A nil title means a
// task row without a task definition.
type lpsvcConcept struct {
	id    int64
	level string
	tasks int
	bare  bool // rows without task definition
}

// lpsvcFixture builds a repository, a fake gap and a service for one skill.
func lpsvcFixture(concepts []lpsvcConcept) (*fakerepo.Repo, *lpsvcGap, *Service) {
	repo := fakerepo.New()
	repo.AddSkill(repositories.SkillRef{ID: lpsvcSkillID, Name: "Go", Type: "language"})
	gap := &lpsvcGap{analysis: GapAnalysis{
		TargetSkill: GapSkill{ID: lpsvcSkillID, Name: "Go", Type: "language", Language: "go"},
	}}
	for _, c := range concepts {
		rows := make([]repositories.TaskRow, c.tasks)
		for i := range rows {
			rows[i] = repositories.TaskRow{
				ConceptName: "concept", ConceptLevel: c.level, ConceptCategory: "core",
			}
			if !c.bare {
				id := c.id*100 + int64(i)
				title, typ, diff := "task", "exercise", c.level
				mins := int32(10)
				rows[i].TaskID, rows[i].TaskTitle, rows[i].TaskType = &id, &title, &typ
				rows[i].TaskDifficulty, rows[i].EstimatedMinutes = &diff, &mins
			}
		}
		repo.SetConceptTasks(c.id, rows...)
		gap.ids = append(gap.ids, c.id)
		gap.analysis.Concepts = append(gap.analysis.Concepts, GapConcept{
			ID: c.id, Name: "concept", Level: c.level, Category: "core",
			LearningStatus: "new", Explanation: "not known yet",
		})
	}
	return repo, gap, New(repo, gap)
}

func lpsvcDefaultConcepts() []lpsvcConcept {
	return []lpsvcConcept{
		{id: 10, level: levelBasic, tasks: 2},
		{id: 11, level: levelIntermediate, tasks: 1},
	}
}

func lpsvcMustStart(t *testing.T, s *Service, ctx context.Context) StartResult {
	t.Helper()
	res, err := s.StartPath(ctx, lpsvcSkillID)
	if err != nil {
		t.Fatalf("StartPath: %v", err)
	}
	return res
}

// lpsvcSolve registers a two-option question for the task and submits the
// correct option through SubmitAnswer, the only way to complete a task.
func lpsvcSolve(t lpsvcTB, repo *fakerepo.Repo, s *Service, ctx context.Context, userID string, pathID, taskID int64) (Verdict, error) {
	t.Helper()
	rows, err := repo.ListPathTasks(ctx, userID, pathID)
	if err != nil {
		t.Fatalf("ListPathTasks: %v", err)
	}
	// A task is locked until every earlier task is completed, so solve those
	// first.
	var defID *int64
	for _, r := range orderTasks(toTaskRows(rows)) {
		if r.ID == taskID {
			defID = r.TaskID
			break
		}
		if !r.Completed && r.TaskID != nil {
			if _, err := lpsvcSolve(t, repo, s, ctx, userID, pathID, r.ID); err != nil {
				return Verdict{}, err
			}
		}
	}
	if defID == nil {
		return s.SubmitAnswer(ctx, pathID, taskID, "a", "")
	}
	right := repositories.SnippetRef{ConceptCode: "prog.right", Language: "go"}
	wrong := repositories.SnippetRef{ConceptCode: "prog.wrong", Language: "go"}
	repo.SetSkillLanguage(lpsvcSkillID, "go")
	repo.AddSnippet(right, repositories.Snippet{ConceptName: "Right", Language: "go", Code: "r", Description: "d"})
	repo.AddSnippet(wrong, repositories.Snippet{ConceptName: "Wrong", Language: "go", Code: "w", Description: "d"})
	repo.SetQuiz(*defID, repositories.QuizSource{Questions: []repositories.QuizQuestion{{
		Language: "go", Question: "Which?", CorrectOptionID: "a",
		Options: []repositories.QuizOption{{ID: "a", Source: right}, {ID: "b", Source: wrong}},
	}}})
	return s.SubmitAnswer(ctx, pathID, taskID, "a", "")
}

func lpsvcMustSolve(t lpsvcTB, repo *fakerepo.Repo, s *Service, ctx context.Context, userID string, pathID, taskID int64) TaskOverview {
	t.Helper()
	v, err := lpsvcSolve(t, repo, s, ctx, userID, pathID, taskID)
	if err != nil || !v.Correct || v.Task == nil {
		t.Fatalf("SubmitAnswer = %+v, %v", v, err)
	}
	return *v.Task
}

func TestLpsvcStartNothingToLearn(t *testing.T) {
	ctx := lpsvcCtx(t, "u1")

	t.Run("empty gap", func(t *testing.T) {
		repo, _, s := lpsvcFixture(nil)
		if _, err := s.StartPath(ctx, lpsvcSkillID); !errors.Is(err, ErrNothingToLearn) {
			t.Fatalf("err = %v, want ErrNothingToLearn", err)
		}
		paths, _ := repo.ListUserPaths(ctx, "u1")
		if len(paths) != 0 {
			t.Fatalf("created %d paths, want 0", len(paths))
		}
	})

	t.Run("concepts without seeded tasks", func(t *testing.T) {
		repo, gap, s := lpsvcFixture(nil)
		gap.ids = []int64{99}
		if _, err := s.StartPath(ctx, lpsvcSkillID); !errors.Is(err, ErrNothingToLearn) {
			t.Fatalf("err = %v, want ErrNothingToLearn", err)
		}
		paths, _ := repo.ListUserPaths(ctx, "u1")
		if len(paths) != 0 {
			t.Fatalf("created %d paths, want 0", len(paths))
		}
	})

	t.Run("invalid skill and no user", func(t *testing.T) {
		_, _, s := lpsvcFixture(lpsvcDefaultConcepts())
		if _, err := s.StartPath(ctx, 0); !errors.Is(err, ErrInvalidSkill) {
			t.Fatalf("err = %v, want ErrInvalidSkill", err)
		}
		if _, err := s.StartPath(context.Background(), lpsvcSkillID); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("err = %v, want ErrUnauthorized", err)
		}
	})
}

func TestLpsvcStartDuplicate(t *testing.T) {
	ctx := lpsvcCtx(t, "u1")
	repo, gap, s := lpsvcFixture(lpsvcDefaultConcepts())

	first := lpsvcMustStart(t, s, ctx)
	if !first.Created || first.TaskCount != 3 || first.NextTaskID == nil {
		t.Fatalf("first = %+v, want created with 3 tasks and a next task", first)
	}
	// An empty gap on a later call must still return the existing path.
	gap.ids = nil
	second := lpsvcMustStart(t, s, ctx)
	if second.Created || second.Path.ID != first.Path.ID || second.TaskCount != first.TaskCount {
		t.Fatalf("second = %+v, want existing path %d", second, first.Path.ID)
	}
	if *second.NextTaskID != *first.NextTaskID {
		t.Fatalf("next task changed: %d vs %d", *second.NextTaskID, *first.NextTaskID)
	}
	paths, _ := repo.ListUserPaths(ctx, "u1")
	if len(paths) != 1 {
		t.Fatalf("paths = %d, want 1", len(paths))
	}
}

func TestLpsvcOverviewLoading(t *testing.T) {
	ctx := lpsvcCtx(t, "u1")
	_, gap, s := lpsvcFixture(lpsvcDefaultConcepts())
	gap.analysis.Sources = []GapSourceSkill{{Name: "Python", Level: "advanced"}}
	gap.analysis.CurrentLevel = "beginner"
	start := lpsvcMustStart(t, s, ctx)

	ov, err := s.GetOverview(ctx, start.Path.ID)
	if err != nil {
		t.Fatalf("GetOverview: %v", err)
	}
	if ov.Path == nil || ov.Path.ID != start.Path.ID || ov.Path.Skill.Name != "Go" || ov.Path.Completed {
		t.Fatalf("path = %+v", ov.Path)
	}
	if ov.Course.Name != "Go" || ov.Course.Difficulty != levelIntermediate {
		t.Fatalf("course = %+v", ov.Course)
	}
	if ov.Course.Scope.Tasks != 3 || ov.Course.Scope.Concepts != 2 || ov.Course.Scope.EstimatedMinutes != 30 {
		t.Fatalf("scope = %+v", ov.Course.Scope)
	}
	if ov.Progress.TotalTasks != 3 || ov.Progress.CompletedTasks != 0 || ov.Progress.ProgressPercentage != 0 {
		t.Fatalf("progress = %+v", ov.Progress)
	}
	if ov.Action != ActionContinue || ov.Stage != levelBasic || !ov.HasPath {
		t.Fatalf("action=%q stage=%q hasPath=%v", ov.Action, ov.Stage, ov.HasPath)
	}
	if ov.NextTaskID == nil || *ov.NextTaskID != *start.NextTaskID {
		t.Fatalf("next = %v, want %d", ov.NextTaskID, *start.NextTaskID)
	}
	if len(ov.Gap.ExistingSkills) != 1 || ov.Gap.CurrentLevel != "beginner" {
		t.Fatalf("gap source = %+v", ov.Gap)
	}
}

func TestLpsvcSkillGapContent(t *testing.T) {
	ctx := lpsvcCtx(t, "u1")
	_, gap, s := lpsvcFixture(lpsvcDefaultConcepts())
	// A known concept: reported by the analysis, without a task.
	gap.analysis.Concepts = append(gap.analysis.Concepts, GapConcept{
		ID: 12, Name: "known", Level: levelBasic, LearningStatus: statusIgnore,
	})
	start := lpsvcMustStart(t, s, ctx)

	ov, err := s.GetOverview(ctx, start.Path.ID)
	if err != nil {
		t.Fatalf("GetOverview: %v", err)
	}
	g := ov.Gap
	if g.Empty {
		t.Fatalf("gap reported empty")
	}
	if len(g.Groups.Basic) != 1 || len(g.Groups.Intermediate) != 1 || len(g.Groups.Advanced) != 0 {
		t.Fatalf("groups = %+v", g.Groups)
	}
	if !g.Groups.Basic[0].Addressed || g.Groups.Basic[0].Explanation == "" {
		t.Fatalf("basic concept = %+v, want addressed with explanation", g.Groups.Basic[0])
	}
	// The path is built from stored tasks, so a concept without a task is not shown.
	if len(g.Known) != 0 {
		t.Fatalf("known = %+v, want none (no task references it)", g.Known)
	}
	if g.TargetLevel != levelIntermediate || g.HowAddressed == "" {
		t.Fatalf("target level %q, how %q", g.TargetLevel, g.HowAddressed)
	}

	// The preview uses the live analysis alone and lists the known concept.
	pv, err := s.PreviewPath(ctx, lpsvcSkillID)
	if err != nil {
		t.Fatalf("PreviewPath: %v", err)
	}
	if pv.Path != nil || pv.Action != ActionStart || pv.Stage != StageNotStarted || !pv.HasPath {
		t.Fatalf("preview = %+v", pv)
	}
	if len(pv.Gap.Known) != 1 || len(pv.Gap.Groups.Basic) != 1 {
		t.Fatalf("preview gap = %+v", pv.Gap)
	}
}

func TestLpsvcEmptyGap(t *testing.T) {
	ctx := lpsvcCtx(t, "u1")
	_, gap, s := lpsvcFixture(nil)
	gap.analysis.Concepts = []GapConcept{{ID: 5, Name: "known", Level: levelBasic, LearningStatus: statusIgnore}}

	pv, err := s.PreviewPath(ctx, lpsvcSkillID)
	if err != nil {
		t.Fatalf("PreviewPath: %v", err)
	}
	if !pv.Gap.Empty || len(pv.Gap.Known) != 1 || pv.Progress.TotalTasks != 0 || pv.Action != ActionStart {
		t.Fatalf("preview = %+v", pv)
	}
}

func TestLpsvcContinueAndNextTask(t *testing.T) {
	ctx := lpsvcCtx(t, "u1")
	repo, _, s := lpsvcFixture(lpsvcDefaultConcepts())
	start := lpsvcMustStart(t, s, ctx)
	pathID := start.Path.ID

	tasks, err := s.ListTasks(ctx, pathID)
	if err != nil || len(tasks) != 3 {
		t.Fatalf("ListTasks = %v, %v", tasks, err)
	}
	if tasks[0].Status != TaskStatusCurrent || tasks[1].Status != TaskStatusUpcoming {
		t.Fatalf("statuses = %q, %q", tasks[0].Status, tasks[1].Status)
	}

	done := lpsvcMustSolve(t, repo, s, ctx, "u1", pathID, tasks[0].ID)
	if !done.Task.Completed || done.Task.CompletedAt == nil || done.Access != AccessCompleted {
		t.Fatalf("task = %+v access = %q", done.Task, done.Access)
	}
	if done.CurrentTaskID == nil || *done.CurrentTaskID != tasks[1].ID {
		t.Fatalf("current = %v, want task %d", done.CurrentTaskID, tasks[1].ID)
	}
	if done.Previous != nil || done.Next == nil || done.Next.ID != tasks[1].ID || done.Next.Access != AccessCurrent {
		t.Fatalf("overview = %+v", done)
	}

	pr, err := s.GetProgress(ctx, pathID)
	if err != nil {
		t.Fatalf("GetProgress: %v", err)
	}
	if pr.CompletedTasks != 1 || pr.RemainingTasks != 2 || pr.NextTaskID == nil || *pr.NextTaskID != tasks[1].ID {
		t.Fatalf("progress = %+v", pr)
	}
	ov, _ := s.GetOverview(ctx, pathID)
	if ov.Action != ActionContinue || *ov.NextTaskID != tasks[1].ID {
		t.Fatalf("overview action=%q next=%v", ov.Action, ov.NextTaskID)
	}

}

func TestLpsvcFullyCompletedPath(t *testing.T) {
	ctx := lpsvcCtx(t, "u1")
	repo, _, s := lpsvcFixture(lpsvcDefaultConcepts())
	start := lpsvcMustStart(t, s, ctx)
	tasks, _ := s.ListTasks(ctx, start.Path.ID)
	for _, it := range tasks {
		lpsvcMustSolve(t, repo, s, ctx, "u1", start.Path.ID, it.ID)
	}
	ov, err := s.GetOverview(ctx, start.Path.ID)
	if err != nil {
		t.Fatalf("GetOverview: %v", err)
	}
	if ov.Action != ActionCompleted || ov.Stage != StageCompleted || ov.NextTaskID != nil || !ov.Path.Completed {
		t.Fatalf("overview = action %q stage %q next %v completed %v", ov.Action, ov.Stage, ov.NextTaskID, ov.Path.Completed)
	}
	if ov.Progress.ProgressPercentage != 100 || ov.Progress.RemainingTasks != 0 || ov.Progress.LastActivityAt == nil {
		t.Fatalf("progress = %+v", ov.Progress)
	}
	last, _ := s.GetTaskOverview(ctx, start.Path.ID, tasks[len(tasks)-1].ID)
	if last.CurrentTaskID != nil || last.Next != nil || last.Previous == nil || last.Access != AccessCompleted || last.Position.Index != 3 {
		t.Fatalf("last task overview = %+v", last)
	}
}

func TestLpsvcTaskOverviewHasPathLanguage(t *testing.T) {
	ctx := lpsvcCtx(t, "u1")
	repo, _, s := lpsvcFixture(lpsvcDefaultConcepts())
	repo.SetSkillLanguage(lpsvcSkillID, "go")
	start := lpsvcMustStart(t, s, ctx)
	to, err := s.GetTaskOverview(ctx, start.Path.ID, *start.NextTaskID)
	if err != nil {
		t.Fatalf("GetTaskOverview: %v", err)
	}
	want := TaskPathRef{ID: start.Path.ID, Name: "Go", Language: "go"}
	if to.Path != want {
		t.Fatalf("path = %+v, want %+v", to.Path, want)
	}
}

func TestLpsvcRemovedTaskDefinition(t *testing.T) {
	ctx := lpsvcCtx(t, "u1")
	_, _, s := lpsvcFixture([]lpsvcConcept{{id: 10, level: levelBasic, tasks: 2, bare: true}})
	start := lpsvcMustStart(t, s, ctx)

	tasks, err := s.ListTasks(ctx, start.Path.ID)
	if err != nil || len(tasks) != 2 {
		t.Fatalf("ListTasks = %v, %v", tasks, err)
	}
	for _, it := range tasks {
		if it.Task != nil || it.Concept.Name != "concept" {
			t.Fatalf("item = %+v, want nil task definition and concept fallback", it)
		}
	}
	ov, err := s.GetOverview(ctx, start.Path.ID)
	if err != nil {
		t.Fatalf("GetOverview: %v", err)
	}
	if ov.Course.Scope.Tasks != 2 || ov.Course.Scope.EstimatedMinutes != 0 {
		t.Fatalf("scope = %+v", ov.Course.Scope)
	}
	// A task without a definition has no question, so it cannot be completed.
	if _, err := s.SubmitAnswer(ctx, start.Path.ID, tasks[0].ID, "a", ""); !errors.Is(err, ErrQuestionNotFound) {
		t.Fatalf("SubmitAnswer err = %v, want ErrQuestionNotFound", err)
	}
	if to, err := s.GetTaskOverview(ctx, start.Path.ID, tasks[0].ID); err != nil || to.Task.Definition != nil || to.Task.Completed {
		t.Fatalf("GetTaskOverview = %+v, %v", to.Task, err)
	}
}

func TestLpsvcAnotherUsersPath(t *testing.T) {
	owner, other := lpsvcCtx(t, "owner"), lpsvcCtx(t, "other")
	repo, _, s := lpsvcFixture(lpsvcDefaultConcepts())
	start := lpsvcMustStart(t, s, owner)
	pathID := start.Path.ID
	tasks, _ := s.ListTasks(owner, pathID)

	if _, err := s.GetOverview(other, pathID); !errors.Is(err, ErrPathNotFound) {
		t.Fatalf("GetOverview err = %v", err)
	}
	if _, err := s.ListTasks(other, pathID); !errors.Is(err, ErrPathNotFound) {
		t.Fatalf("ListTasks err = %v", err)
	}
	if _, err := s.GetProgress(other, pathID); !errors.Is(err, ErrPathNotFound) {
		t.Fatalf("GetProgress err = %v", err)
	}
	if _, err := s.GetTaskOverview(other, pathID, tasks[0].ID); !errors.Is(err, ErrPathNotFound) {
		t.Fatalf("GetTaskOverview err = %v", err)
	}
	if _, err := s.SubmitAnswer(other, pathID, tasks[0].ID, "a", ""); !errors.Is(err, ErrPathNotFound) {
		t.Fatalf("SubmitAnswer err = %v", err)
	}
	// A task of the owner's path is not found through the other user's own path.
	otherStart := lpsvcMustStart(t, s, other)
	if _, err := s.GetTaskOverview(other, otherStart.Path.ID, tasks[0].ID); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("cross-path task err = %v", err)
	}
	rows, _ := repo.ListPathTasks(owner, "owner", pathID)
	for _, r := range rows {
		if r.Completed {
			t.Fatalf("owner's task %d changed by another user", r.ID)
		}
	}
	if _, err := s.GetOverview(owner, 0); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("id 0 err = %v", err)
	}
}

func TestLpsvcTaskOverviewDetail(t *testing.T) {
	ctx := lpsvcCtx(t, "owner")
	repo, _, s := lpsvcFixture([]lpsvcConcept{{id: 10, level: levelBasic, tasks: 2}, {id: 11, level: levelIntermediate, tasks: 1, bare: true}})
	desc, q := "Read the code", "What prints?"
	repo.SetConceptTasks(10, repositories.TaskRow{
		ConceptName: "concept", ConceptLevel: levelBasic, ConceptCategory: "core",
		TaskID: new(int64), TaskDescription: &desc, TaskQuestion: &q, TaskHints: []string{"h1", "h2"},
	}, repositories.TaskRow{
		ConceptName: "concept", ConceptLevel: levelBasic, ConceptCategory: "core", TaskID: new(int64),
	})
	start := lpsvcMustStart(t, s, ctx)
	tasks, err := s.ListTasks(ctx, start.Path.ID)
	if err != nil || len(tasks) != 3 {
		t.Fatalf("ListTasks = %v, %v", tasks, err)
	}
	ov, err := s.GetTaskOverview(ctx, start.Path.ID, tasks[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	d := ov.Task.Definition
	if d == nil || d.Description != desc || d.Question != q || !reflect.DeepEqual(d.Hints, []string{"h1", "h2"}) {
		t.Fatalf("definition = %+v", d)
	}
	if ov.Next == nil || ov.Next.Access != AccessLocked || ov.Next.Title != nil {
		t.Fatalf("next = %+v, want locked without title", ov.Next)
	}
	raw, _ := json.Marshal(ov)
	for _, k := range []string{`"answer"`, `"multiple_choice"`, `"progress"`, `"upcoming"`} {
		if strings.Contains(string(raw), k) {
			t.Fatalf("overview must not carry %s: %s", k, raw)
		}
	}
	// A locked task is refused.
	var locked *TaskLockedError
	if _, err := s.GetTaskOverview(ctx, start.Path.ID, tasks[2].ID); !errors.As(err, &locked) || locked.CurrentTaskID != tasks[0].ID {
		t.Fatalf("locked err = %v", err)
	}
	lpsvcMustSolve(t, repo, s, ctx, "owner", start.Path.ID, tasks[0].ID)
	// A definition without hints encodes hints as [], not null.
	ov, _ = s.GetTaskOverview(ctx, start.Path.ID, tasks[1].ID)
	if ov.Task.Definition == nil || ov.Task.Definition.Hints == nil || len(ov.Task.Definition.Hints) != 0 {
		t.Fatalf("definition = %+v, want empty hints", ov.Task.Definition)
	}
	if ov.Previous == nil || ov.Previous.Access != AccessCompleted || ov.Next == nil || ov.Next.Title != nil {
		t.Fatalf("neighbours = %+v, %+v", ov.Previous, ov.Next)
	}
	lpsvcMustSolve(t, repo, s, ctx, "owner", start.Path.ID, tasks[1].ID)
	// No definition: definition is null.
	ov, _ = s.GetTaskOverview(ctx, start.Path.ID, tasks[2].ID)
	if ov.Task.Definition != nil {
		t.Fatalf("definition = %+v, want nil", ov.Task.Definition)
	}
}
