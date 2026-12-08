package learningpaths_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	learningpaths "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/services"
)

const (
	ovOwner = "owner"
	ovOther = "other"
	ovBase  = "/api/v1/users/me/paths"
)

// ovVerifier treats the token as the user id.
type ovVerifier struct{}

func (ovVerifier) VerifyAccessToken(token string) (string, error) { return token, nil }

type ovEnvelope struct {
	Success *bool           `json:"success"`
	Message *string         `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// ovServer returns a mux over the real service and an in-memory repository.
func ovServer() *http.ServeMux {
	repo := fakerepo.New()
	repo.AddSkill(repositories.SkillRef{ID: 1, Name: "Go", Type: "language"})
	for _, id := range []int64{10, 11} {
		tid := id * 100
		title, typ, diff := "task", "exercise", "basic"
		mins := int32(10)
		repo.SetConceptTasks(id, repositories.TaskRow{
			ConceptName: fmt.Sprintf("concept %d", id), ConceptLevel: "basic", ConceptCategory: "core",
			TaskID: &tid, TaskTitle: &title, TaskType: &typ, TaskDifficulty: &diff, EstimatedMinutes: &mins,
		})
	}
	mux := http.NewServeMux()
	learningpaths.RegisterRepository(repo, ovVerifier{}, ovGapSource{})(mux)
	return mux
}

type ovGapSource struct{}

func (ovGapSource) MissingConceptIDs(_ context.Context, _ int64) ([]int64, error) {
	return []int64{10, 11}, nil
}

func (ovGapSource) Analyze(_ context.Context, _ int64) (services.GapAnalysis, error) {
	return services.GapAnalysis{
		TargetSkill: services.GapSkill{ID: 1, Name: "Go", Type: "language", Language: "go"},
		Concepts: []services.GapConcept{
			{ID: 10, Name: "concept 10", Level: "basic", Category: "core", LearningStatus: "new", Explanation: "x"},
			{ID: 11, Name: "concept 11", Level: "basic", Category: "core", LearningStatus: "new", Explanation: "x"},
		},
	}, nil
}

func ovDo(mux *http.ServeMux, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func ovEnv(t *testing.T, rec *httptest.ResponseRecorder) ovEnvelope {
	t.Helper()
	var env ovEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("body is not JSON: %v: %s", err, rec.Body)
	}
	if env.Success == nil || env.Message == nil {
		t.Fatalf("envelope lacks success or message: %s", rec.Body)
	}
	return env
}

type ovStart struct {
	Data struct {
		ID         int64  `json:"id"`
		Created    bool   `json:"created"`
		NextTaskID *int64 `json:"next_task_id"`
		TaskCount  int64  `json:"task_count"`
	} `json:"data"`
}

func ovStartPath(t *testing.T, mux *http.ServeMux, user string) (ovStart, int) {
	t.Helper()
	rec := ovDo(mux, http.MethodPost, ovBase, user, `{"target_skill_id":1}`)
	var out ovStart
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("start body: %v: %s", err, rec.Body)
	}
	return out, rec.Code
}

func TestStartCreatedThenExisting(t *testing.T) {
	mux := ovServer()
	first, code := ovStartPath(t, mux, ovOwner)
	if code != http.StatusCreated || !first.Data.Created || first.Data.NextTaskID == nil || first.Data.TaskCount != 2 {
		t.Fatalf("first start: code=%d %+v", code, first.Data)
	}
	second, code := ovStartPath(t, mux, ovOwner)
	if code != http.StatusOK || second.Data.Created || second.Data.ID != first.Data.ID {
		t.Fatalf("second start: code=%d %+v", code, second.Data)
	}
	if second.Data.NextTaskID == nil || *second.Data.NextTaskID != *first.Data.NextTaskID {
		t.Fatalf("next_task_id changed: %v vs %v", second.Data.NextTaskID, first.Data.NextTaskID)
	}
}

func TestOverviewEndpointsSucceedWithEnvelope(t *testing.T) {
	mux := ovServer()
	started, _ := ovStartPath(t, mux, ovOwner)
	p := fmt.Sprintf("%s/%d", ovBase, started.Data.ID)
	task := fmt.Sprintf("%s/tasks/%d", p, *started.Data.NextTaskID)
	for _, path := range []string{ovBase + "/preview?skill_id=1", p + "/overview", p + "/tasks", p + "/progress", task + "/overview"} {
		rec := ovDo(mux, http.MethodGet, path, ovOwner, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: want 200, got %d: %s", path, rec.Code, rec.Body)
		}
		if env := ovEnv(t, rec); !*env.Success || len(env.Data) == 0 {
			t.Fatalf("%s: bad envelope: %s", path, rec.Body)
		}
	}
	rec := ovDo(mux, http.MethodPut, task, ovOwner, `{"completed":true}`)
	if rec.Code != http.StatusOK || !*ovEnv(t, rec).Success {
		t.Fatalf("PUT completion: %d %s", rec.Code, rec.Body)
	}
}

func TestOverviewEndpointsRequireUser(t *testing.T) {
	mux := ovServer()
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodGet, ovBase + "/preview?skill_id=1", ""},
		{http.MethodGet, ovBase + "/1/overview", ""},
		{http.MethodGet, ovBase + "/1/tasks", ""},
		{http.MethodGet, ovBase + "/1/progress", ""},
		{http.MethodGet, ovBase + "/1/tasks/1/overview", ""},
		{http.MethodPut, ovBase + "/1/tasks/1", `{"completed":true}`},
		{http.MethodPost, ovBase, `{"target_skill_id":1}`},
	} {
		rec := ovDo(mux, tc.method, tc.path, "", tc.body)
		if rec.Code != http.StatusUnauthorized || *ovEnv(t, rec).Success {
			t.Errorf("%s %s: want 401 failure envelope, got %d: %s", tc.method, tc.path, rec.Code, rec.Body)
		}
	}
}

func TestNotFoundBodiesIdentical(t *testing.T) {
	mux := ovServer()
	started, _ := ovStartPath(t, mux, ovOwner)
	otherStarted, _ := ovStartPath(t, mux, ovOther)
	taskID := *started.Data.NextTaskID
	p := fmt.Sprintf("%s/%d", ovBase, started.Data.ID)
	missing := ovBase + "/999999"

	// Path-level endpoints: a missing path and another user's path.
	for _, suffix := range []string{"/overview", "/tasks", "/progress"} {
		a := ovDo(mux, http.MethodGet, missing+suffix, ovOwner, "")
		b := ovDo(mux, http.MethodGet, p+suffix, ovOther, "")
		if a.Code != http.StatusNotFound || b.Code != http.StatusNotFound || a.Body.String() != b.Body.String() {
			t.Errorf("%s: want identical 404s, got %d %s / %d %s", suffix, a.Code, a.Body, b.Code, b.Body)
		}
	}

	// Task-level endpoints: missing task, task of another path, foreign path, missing path.
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		build := func(path string, task int64, user string) *httptest.ResponseRecorder {
			url, body := fmt.Sprintf("%s/tasks/%d", path, task), ""
			if method == http.MethodGet {
				url += "/overview"
			} else {
				body = `{"completed":true}`
			}
			return ovDo(mux, method, url, user, body)
		}
		otherPath := fmt.Sprintf("%s/%d", ovBase, otherStarted.Data.ID)
		responses := map[string]*httptest.ResponseRecorder{
			"missing task":  build(p, 999999, ovOwner),
			"wrong path":    build(otherPath, taskID, ovOwner),
			"missing path":  build(missing, taskID, ovOwner),
			"foreign path":  build(p, taskID, ovOther),
			"owner's other": build(p, taskID+1000000, ovOwner),
		}
		want := responses["missing task"]
		for name, rec := range responses {
			if rec.Code != http.StatusNotFound || rec.Body.String() != want.Body.String() {
				t.Errorf("%s %s: want body %s, got %d %s", method, name, want.Body, rec.Code, rec.Body)
			}
		}
	}
}

func TestMethodNotAllowedSetsAllow(t *testing.T) {
	mux := ovServer()
	for _, tc := range []struct{ method, path, allow string }{
		{http.MethodPost, ovBase + "/preview", "GET"},
		{http.MethodDelete, ovBase + "/1/overview", "GET"},
		{http.MethodPost, ovBase + "/1/tasks", "GET"},
		{http.MethodPut, ovBase + "/1/progress", "GET"},
		{http.MethodPost, ovBase + "/1/tasks/1/overview", "GET"},
		{http.MethodGet, ovBase + "/1/tasks/1", "PUT"},
		{http.MethodDelete, ovBase + "/1/tasks/1", "PUT"},
	} {
		rec := ovDo(mux, tc.method, tc.path, ovOwner, "")
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != tc.allow || *ovEnv(t, rec).Success {
			t.Errorf("%s %s: want 405 Allow %q, got %d %q: %s", tc.method, tc.path, tc.allow, rec.Code, rec.Header().Get("Allow"), rec.Body)
		}
	}
}

func TestInvalidIDsAre422(t *testing.T) {
	mux := ovServer()
	for _, id := range []string{"abc", "0", "-1", "1.5"} {
		for _, tc := range []struct{ method, path, body string }{
			{http.MethodGet, ovBase + "/" + id + "/overview", ""},
			{http.MethodGet, ovBase + "/" + id + "/tasks", ""},
			{http.MethodGet, ovBase + "/" + id + "/progress", ""},
			{http.MethodGet, ovBase + "/" + id + "/tasks/1/overview", ""},
			{http.MethodGet, ovBase + "/1/tasks/" + id + "/overview", ""},
			{http.MethodPut, ovBase + "/" + id + "/tasks/1", `{"completed":true}`},
			{http.MethodPut, ovBase + "/1/tasks/" + id, `{"completed":true}`},
		} {
			rec := ovDo(mux, tc.method, tc.path, ovOwner, tc.body)
			if rec.Code != http.StatusUnprocessableEntity || *ovEnv(t, rec).Success {
				t.Errorf("%s %s: want 422, got %d: %s", tc.method, tc.path, rec.Code, rec.Body)
			}
		}
	}
	for _, q := range []string{"", "?skill_id=abc", "?skill_id=0", "?skill_id=-3"} {
		if rec := ovDo(mux, http.MethodGet, ovBase+"/preview"+q, ovOwner, ""); rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("preview%s: want 422, got %d: %s", q, rec.Code, rec.Body)
		}
	}
}

func TestInvalidCompletionBody(t *testing.T) {
	mux := ovServer()
	started, _ := ovStartPath(t, mux, ovOwner)
	url := fmt.Sprintf("%s/%d/tasks/%d", ovBase, started.Data.ID, *started.Data.NextTaskID)
	for name, tc := range map[string]struct {
		body string
		want int
	}{
		"missing completed": {`{}`, http.StatusUnprocessableEntity},
		"null completed":    {`{"completed":null}`, http.StatusUnprocessableEntity},
		"unknown field":     {`{"completed":true,"x":1}`, http.StatusUnprocessableEntity},
		"wrong type":        {`{"completed":"yes"}`, http.StatusUnprocessableEntity},
		"malformed":         {`{`, http.StatusBadRequest},
	} {
		rec := ovDo(mux, http.MethodPut, url, ovOwner, tc.body)
		if rec.Code != tc.want || *ovEnv(t, rec).Success {
			t.Errorf("%s: want %d, got %d: %s", name, tc.want, rec.Code, rec.Body)
		}
	}
}
