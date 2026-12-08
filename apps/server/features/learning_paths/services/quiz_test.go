package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

func quizQ(lang string) repositories.QuizQuestion {
	return repositories.QuizQuestion{Language: lang, Question: "q-" + lang, CorrectOptionID: "a"}
}

func TestSelectQuestion(t *testing.T) {
	tests := []struct {
		name string
		src  repositories.QuizSource
		want string // language of the selected question, "" for none
	}{
		{"skill language wins", repositories.QuizSource{SkillLanguage: "go", ReferenceLanguage: "python",
			Questions: []repositories.QuizQuestion{quizQ("python"), quizQ("go")}}, "go"},
		{"falls back to reference", repositories.QuizSource{SkillLanguage: "rust", ReferenceLanguage: "python",
			Questions: []repositories.QuizQuestion{quizQ("go"), quizQ("python")}}, "python"},
		{"empty skill language uses reference", repositories.QuizSource{ReferenceLanguage: "python",
			Questions: []repositories.QuizQuestion{quizQ("python")}}, "python"},
		{"no match", repositories.QuizSource{SkillLanguage: "rust", ReferenceLanguage: "java",
			Questions: []repositories.QuizQuestion{quizQ("go")}}, ""},
		{"no questions", repositories.QuizSource{SkillLanguage: "go"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q, ok := selectQuestion(tt.src, "")
			if ok != (tt.want != "") || q.Language != tt.want {
				t.Fatalf("got (%q, %v), want %q", q.Language, ok, tt.want)
			}
		})
	}
}

func quizSetup(t *testing.T) (*Service, int64, int64, func(lang string, withSnippets bool)) {
	t.Helper()
	repo, _, s := lpsvcFixture([]lpsvcConcept{{id: 10, level: levelBasic, tasks: 1}})
	repo.SetSkillLanguage(lpsvcSkillID, "go")
	ctx := lpsvcCtx(t, "u1")
	res := lpsvcMustStart(t, s, ctx)
	if res.NextTaskID == nil {
		t.Fatal("no task")
	}
	set := func(lang string, withSnippets bool) {
		repo.SetQuiz(10*100, repositories.QuizSource{ReferenceLanguage: "python", Questions: []repositories.QuizQuestion{
			{Language: lang, Question: "Which?", CorrectOptionID: "b", Options: []repositories.QuizOption{
				{ID: "a", Source: repositories.SnippetRef{ConceptCode: "prog.x", Language: "go"}},
				{ID: "b", Source: repositories.SnippetRef{ConceptCode: "prog.y", Language: "go"}},
			}},
		}})
		if withSnippets {
			repo.AddSnippet(repositories.SnippetRef{ConceptCode: "prog.x", Language: "go"},
				repositories.Snippet{ConceptName: "X", Language: "go", Code: "code-x", Description: "secret-desc-x"})
			repo.AddSnippet(repositories.SnippetRef{ConceptCode: "prog.y", Language: "go"},
				repositories.Snippet{ConceptName: "Y", Language: "go", Code: "code-y", Description: "secret-desc-y"})
		}
	}
	return s, res.Path.ID, *res.NextTaskID, set
}

func TestGetQuestion(t *testing.T) {
	ctx := lpsvcCtx(t, "u1")

	t.Run("returns options with id and code only", func(t *testing.T) {
		s, pid, tid, set := quizSetup(t)
		set("go", true)
		q, err := s.GetQuestion(ctx, pid, tid, "")
		if err != nil {
			t.Fatalf("GetQuestion: %v", err)
		}
		if q.Question != "Which?" || len(q.Options) != 2 ||
			q.Options[0] != (QuestionOption{ID: "a", Code: "code-x"}) ||
			q.Options[1] != (QuestionOption{ID: "b", Code: "code-y"}) {
			t.Fatalf("unexpected question %+v", q)
		}
		raw, _ := json.Marshal(q)
		for _, leak := range []string{"correct", "source", "desc", "prog."} {
			if strings.Contains(string(raw), leak) {
				t.Fatalf("response leaks %q: %s", leak, raw)
			}
		}
	})

	t.Run("uses reference language when skill has none", func(t *testing.T) {
		s, pid, tid, set := quizSetup(t)
		set("python", true)
		if _, err := s.GetQuestion(ctx, pid, tid, ""); err != nil {
			t.Fatalf("GetQuestion: %v", err)
		}
	})

	t.Run("no matching question", func(t *testing.T) {
		s, pid, tid, set := quizSetup(t)
		set("rust", true)
		if _, err := s.GetQuestion(ctx, pid, tid, ""); !errors.Is(err, ErrQuestionNotFound) {
			t.Fatalf("err = %v, want ErrQuestionNotFound", err)
		}
	})

	t.Run("task without definition", func(t *testing.T) {
		repo, _, s := lpsvcFixture([]lpsvcConcept{{id: 10, level: levelBasic, tasks: 1, bare: true}})
		_ = repo
		res := lpsvcMustStart(t, s, ctx)
		if _, err := s.GetQuestion(ctx, res.Path.ID, *res.NextTaskID, ""); !errors.Is(err, ErrQuestionNotFound) {
			t.Fatalf("err = %v, want ErrQuestionNotFound", err)
		}
	})

	t.Run("missing snippet is internal", func(t *testing.T) {
		s, pid, tid, set := quizSetup(t)
		set("go", false)
		_, err := s.GetQuestion(ctx, pid, tid, "")
		if !errors.Is(err, ErrSnippetMissing) || errors.Is(err, ErrQuestionNotFound) {
			t.Fatalf("err = %v, want ErrSnippetMissing", err)
		}
	})

	t.Run("not found, other user, invalid ids, no user", func(t *testing.T) {
		s, pid, tid, set := quizSetup(t)
		set("go", true)
		if _, err := s.GetQuestion(ctx, pid, tid+99, ""); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("missing task err = %v", err)
		}
		if _, err := s.GetQuestion(lpsvcCtx(t, "u2"), pid, tid, ""); !errors.Is(err, ErrPathNotFound) {
			t.Fatalf("other user err = %v", err)
		}
		if _, err := s.GetQuestion(ctx, 0, tid, ""); !errors.Is(err, ErrInvalidID) {
			t.Fatalf("invalid id err = %v", err)
		}
		if _, err := s.GetQuestion(context.Background(), pid, tid, ""); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("no user err = %v", err)
		}
	})
}

func TestSubmitAnswer(t *testing.T) {
	ctx := lpsvcCtx(t, "u1")

	t.Run("correct answer completes the task", func(t *testing.T) {
		s, pid, tid, set := quizSetup(t)
		set("go", true)
		v, err := s.SubmitAnswer(ctx, pid, tid, "b", "")
		if err != nil {
			t.Fatalf("SubmitAnswer: %v", err)
		}
		if !v.Correct || v.Explanation != "Y in go: secret-desc-y" {
			t.Fatalf("unexpected verdict %+v", v)
		}
		if v.Task == nil || v.Task.Task.ID != tid || !v.Task.Task.Completed || v.Task.Access != AccessCompleted {
			t.Fatalf("want completed task overview, got %+v", v.Task)
		}
		// Submitting again stays correct and keeps the task completed.
		v, err = s.SubmitAnswer(ctx, pid, tid, "b", "")
		if err != nil || !v.Correct || v.Task == nil {
			t.Fatalf("resubmit: %+v, %v", v, err)
		}
	})

	t.Run("incorrect answer changes nothing and hides the right one", func(t *testing.T) {
		s, pid, tid, set := quizSetup(t)
		set("go", true)
		v, err := s.SubmitAnswer(ctx, pid, tid, "a", "")
		if err != nil {
			t.Fatalf("SubmitAnswer: %v", err)
		}
		if v.Correct || v.Task != nil || v.Explanation != "X in go: secret-desc-x" {
			t.Fatalf("unexpected verdict %+v", v)
		}
		if strings.Contains(v.Explanation, "secret-desc-y") {
			t.Fatal("explanation reveals the correct option")
		}
		o, err := s.GetTaskOverview(ctx, pid, tid)
		if err != nil {
			t.Fatal(err)
		}
		if o.Task.Completed {
			t.Fatal("task completed by a wrong answer")
		}
	})

	t.Run("invalid option ids", func(t *testing.T) {
		s, pid, tid, set := quizSetup(t)
		set("go", true)
		for _, id := range []string{"", "z", "B"} {
			if _, err := s.SubmitAnswer(ctx, pid, tid, id, ""); !errors.Is(err, ErrInvalidOption) {
				t.Fatalf("option %q: err = %v, want ErrInvalidOption", id, err)
			}
		}
		o, err := s.GetTaskOverview(ctx, pid, tid)
		if err != nil || o.Task.Completed {
			t.Fatalf("task must stay open: %+v, %v", o.Task, err)
		}
	})

	t.Run("errors", func(t *testing.T) {
		s, pid, tid, set := quizSetup(t)
		set("rust", true)
		if _, err := s.SubmitAnswer(ctx, pid, tid, "b", ""); !errors.Is(err, ErrQuestionNotFound) {
			t.Fatalf("no question err = %v", err)
		}
		s2, pid2, tid2, set2 := quizSetup(t)
		set2("go", false)
		if _, err := s2.SubmitAnswer(ctx, pid2, tid2, "b", ""); !errors.Is(err, ErrSnippetMissing) {
			t.Fatalf("missing snippet err = %v", err)
		}
		set("go", true)
		if _, err := s.SubmitAnswer(ctx, pid, tid+99, "b", ""); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("missing task err = %v", err)
		}
		if _, err := s.SubmitAnswer(lpsvcCtx(t, "u2"), pid, tid, "b", ""); !errors.Is(err, ErrPathNotFound) {
			t.Fatalf("other user err = %v", err)
		}
		if _, err := s.SubmitAnswer(ctx, pid, 0, "b", ""); !errors.Is(err, ErrInvalidID) {
			t.Fatalf("invalid id err = %v", err)
		}
		if _, err := s.SubmitAnswer(context.Background(), pid, tid, "b", ""); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("no user err = %v", err)
		}
	})
}
