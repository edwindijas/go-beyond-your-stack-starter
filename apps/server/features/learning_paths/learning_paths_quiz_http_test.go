package learningpaths_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// quizServer returns a mux whose first task has a two-option question.
// Option "b" is correct.
func quizServer(t *testing.T) (mux *http.ServeMux, taskBase string) {
	t.Helper()
	mux, repo := ovServerRepo()
	repo.SetSkillLanguage(1, "go")
	repo.SetQuiz(10*100, repositories.QuizSource{Questions: []repositories.QuizQuestion{{
		Language: "go", Question: "Which?", CorrectOptionID: "b",
		Options: []repositories.QuizOption{
			{ID: "a", Source: repositories.SnippetRef{ConceptCode: "prog.x", Language: "go"}},
			{ID: "b", Source: repositories.SnippetRef{ConceptCode: "prog.y", Language: "go"}},
		},
	}}})
	repo.AddSnippet(repositories.SnippetRef{ConceptCode: "prog.x", Language: "go"},
		repositories.Snippet{ConceptName: "X", Language: "go", Code: "code-x", Description: "desc-x"})
	repo.AddSnippet(repositories.SnippetRef{ConceptCode: "prog.y", Language: "go"},
		repositories.Snippet{ConceptName: "Y", Language: "go", Code: "code-y", Description: "desc-y"})
	started, _ := ovStartPath(t, mux, ovOwner)
	return mux, fmt.Sprintf("%s/%d/tasks/%d", ovBase, started.Data.ID, *started.Data.NextTaskID)
}

func TestQuestionAndAnswerEndpoints(t *testing.T) {
	mux, task := quizServer(t)

	rec := ovDo(mux, http.MethodGet, task+"/question", ovOwner, "")
	if rec.Code != http.StatusOK || !*ovEnv(t, rec).Success {
		t.Fatalf("question: %d %s", rec.Code, rec.Body)
	}
	for _, leak := range []string{"correct_option_id", "source", "desc-"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Errorf("question body leaks %q: %s", leak, rec.Body)
		}
	}

	rec = ovDo(mux, http.MethodPost, task+"/answer", ovOwner, `{"option_id":"a"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"correct":false`) {
		t.Fatalf("wrong answer: %d %s", rec.Code, rec.Body)
	}
	rec = ovDo(mux, http.MethodPost, task+"/answer", ovOwner, `{"option_id":"b"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"correct":true`) {
		t.Fatalf("right answer: %d %s", rec.Code, rec.Body)
	}
}

func TestQuizEndpointErrors(t *testing.T) {
	mux, task := quizServer(t)
	for _, tc := range []struct {
		name, method, path, user, body string
		want                           int
	}{
		{"question 401", http.MethodGet, task + "/question", "", "", 401},
		{"answer 401", http.MethodPost, task + "/answer", "", `{"option_id":"a"}`, 401},
		{"question foreign 404", http.MethodGet, task + "/question", ovOther, "", 404},
		{"answer foreign 404", http.MethodPost, task + "/answer", ovOther, `{"option_id":"a"}`, 404},
		{"question POST 405", http.MethodPost, task + "/question", ovOwner, "", 405},
		{"answer GET 405", http.MethodGet, task + "/answer", ovOwner, "", 405},
		{"answer unknown field 422", http.MethodPost, task + "/answer", ovOwner, `{"option_id":"a","x":1}`, 422},
		{"answer empty option 422", http.MethodPost, task + "/answer", ovOwner, `{"option_id":""}`, 422},
		{"answer unknown option 422", http.MethodPost, task + "/answer", ovOwner, `{"option_id":"zzz"}`, 422},
		{"answer bad JSON 400", http.MethodPost, task + "/answer", ovOwner, `{`, 400},
		{"answer too large 413", http.MethodPost, task + "/answer", ovOwner, `{"option_id":"` + strings.Repeat("a", 2048) + `"}`, 413},
		{"answer bad id 422", http.MethodPost, ovBase + "/abc/tasks/1/answer", ovOwner, `{"option_id":"a"}`, 422},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := ovDo(mux, tc.method, tc.path, tc.user, tc.body)
			if rec.Code != tc.want || *ovEnv(t, rec).Success {
				t.Fatalf("want %d failure envelope, got %d: %s", tc.want, rec.Code, rec.Body)
			}
		})
	}
}

func TestQuestionNotFoundWithoutQuiz(t *testing.T) {
	mux, _ := ovServerRepo()
	started, _ := ovStartPath(t, mux, ovOwner)
	task := fmt.Sprintf("%s/%d/tasks/%d", ovBase, started.Data.ID, *started.Data.NextTaskID)
	rec := ovDo(mux, http.MethodGet, task+"/question", ovOwner, "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Question not found") {
		t.Fatalf("want 404 Question not found, got %d: %s", rec.Code, rec.Body)
	}
}

func TestQuizNotFoundBodiesAreIdentical(t *testing.T) {
	mux, task := quizServer(t)
	base := task[:strings.Index(task, "/tasks/")]
	foreignPath := ovDo(mux, http.MethodPost, task+"/answer", ovOther, `{"option_id":"a"}`)
	missingTask := ovDo(mux, http.MethodPost, base+"/tasks/99999/answer", ovOwner, `{"option_id":"a"}`)
	missingPath := ovDo(mux, http.MethodPost, ovBase+"/99999/tasks/1/answer", ovOwner, `{"option_id":"a"}`)
	for name, rec := range map[string]*httptest.ResponseRecorder{"foreign": foreignPath, "task": missingTask, "path": missingPath} {
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s: want 404, got %d: %s", name, rec.Code, rec.Body)
		}
	}
	if foreignPath.Body.String() != missingTask.Body.String() || foreignPath.Body.String() != missingPath.Body.String() {
		t.Errorf("404 bodies differ: %s | %s | %s", foreignPath.Body, missingTask.Body, missingPath.Body)
	}
	q1 := ovDo(mux, http.MethodGet, task+"/question", ovOther, "")
	q2 := ovDo(mux, http.MethodGet, base+"/tasks/99999/question", ovOwner, "")
	if q1.Code != 404 || q1.Body.String() != q2.Body.String() {
		t.Errorf("question 404 bodies differ: %d %s | %d %s", q1.Code, q1.Body, q2.Code, q2.Body)
	}
}

func TestOldCompletionRouteIsRetired(t *testing.T) {
	mux, task := quizServer(t)
	for _, method := range []string{http.MethodPut, http.MethodPost, http.MethodGet, http.MethodDelete} {
		rec := ovDo(mux, method, task, ovOwner, `{"completed":true}`)
		if rec.Code != http.StatusMethodNotAllowed || *ovEnv(t, rec).Success {
			t.Errorf("%s: want 405 failure envelope, got %d: %s", method, rec.Code, rec.Body)
		}
	}
	// The retired route must not complete the task.
	if got := overviewDetailBody(t, mux, task); strings.Contains(got, `"completed":true`) {
		t.Errorf("task completed through retired route: %s", got)
	}
}

func TestSubmissionRoutesMethodNotAllowed(t *testing.T) {
	mux, task := quizServer(t)
	cases := []struct {
		path, method, allow string
	}{
		{task + "/submissions", http.MethodGet, "POST"},
		{task + "/submissions", http.MethodDelete, "POST"},
		{task + "/submissions/latest", http.MethodPost, "GET"},
		{task + "/submissions/latest", http.MethodPut, "GET"},
	}
	for _, tc := range cases {
		rec := ovDo(mux, tc.method, tc.path, ovOwner, `{}`)
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != tc.allow {
			t.Errorf("%s %s: got %d Allow=%q, want 405 Allow=%q", tc.method, tc.path, rec.Code, rec.Header().Get("Allow"), tc.allow)
		}
	}
}

func overviewDetailBody(t *testing.T, mux *http.ServeMux, task string) string {
	t.Helper()
	rec := ovDo(mux, http.MethodGet, task+"/overview", ovOwner, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("overview: %d %s", rec.Code, rec.Body)
	}
	return rec.Body.String()
}

func TestWrongThenRightAnswerCompletesTask(t *testing.T) {
	mux, task := quizServer(t)
	base := task[:strings.Index(task, "/tasks/")]

	stats := func() (completed, remaining int) {
		d, code := dashGet(t, mux, dashPath, ovOwner)
		if code != http.StatusOK {
			t.Fatalf("dashboard: %d", code)
		}
		return d.Data.Stats.CompletedTasks, d.Data.Stats.RemainingTasks
	}
	if c, r := stats(); c != 0 || r != 2 {
		t.Fatalf("initial stats = %d/%d", c, r)
	}
	before := overviewDetailBody(t, mux, task)

	rec := ovDo(mux, http.MethodPost, task+"/answer", ovOwner, `{"option_id":"a"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"correct":false`) {
		t.Fatalf("wrong answer: %d %s", rec.Code, rec.Body)
	}
	if c, r := stats(); c != 0 || r != 2 {
		t.Fatalf("stats after wrong answer = %d/%d", c, r)
	}
	if after := overviewDetailBody(t, mux, task); after != before {
		t.Errorf("overview changed after a wrong answer:\n%s\n%s", before, after)
	}

	rec = ovDo(mux, http.MethodPost, task+"/answer", ovOwner, `{"option_id":"b"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"correct":true`) {
		t.Fatalf("right answer: %d %s", rec.Code, rec.Body)
	}
	if c, r := stats(); c != 1 || r != 1 {
		t.Fatalf("stats after right answer = %d/%d", c, r)
	}
	if after := overviewDetailBody(t, mux, task); after == before {
		t.Errorf("overview did not change after completion: %s", after)
	}
	prog := ovDo(mux, http.MethodGet, base+"/progress", ovOwner, "")
	if prog.Code != http.StatusOK || !strings.Contains(prog.Body.String(), `"completed_tasks":1`) {
		t.Errorf("progress: %d %s", prog.Code, prog.Body)
	}
}

func TestOverviewHasDetailAndNoAnswerKeys(t *testing.T) {
	mux, task := quizServer(t)
	body := overviewDetailBody(t, mux, task)

	var env struct {
		Data struct {
			Task struct {
				Definition map[string]json.RawMessage `json:"definition"`
			} `json:"task"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &env); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"description", "question", "hints"} {
		if _, ok := env.Data.Task.Definition[k]; !ok {
			t.Errorf("definition lacks %q: %s", k, body)
		}
	}
	for _, key := range []string{`"answer"`, `"multiple_choice"`, `"correct_option_id"`, `"correct_option"`} {
		if strings.Contains(body, key) {
			t.Errorf("overview body contains %s: %s", key, body)
		}
	}
}
