package learningpaths_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// subServer returns a mux over a path whose first task is code-writing with
// the languages go and python. The path has one more task of type exercise.
func subServer(t *testing.T, firstType string) (mux *http.ServeMux, repo *fakerepo.Repo, pathID, taskID int64) {
	t.Helper()
	mux, repo = ovServerRepo()
	title, diff, mins := "task", "basic", int32(10)
	tid := int64(10 * 100)
	repo.SetConceptTasks(10, repositories.TaskRow{
		ConceptName: "concept 10", ConceptLevel: "basic", ConceptCategory: "core",
		TaskID: &tid, TaskTitle: &title, TaskType: &firstType, TaskDifficulty: &diff, EstimatedMinutes: &mins,
		Languages: []string{"go", "python"},
	})
	started, _ := ovStartPath(t, mux, ovOwner)
	return mux, repo, started.Data.ID, *started.Data.NextTaskID
}

func subURL(pathID, taskID int64, suffix string) string {
	return fmt.Sprintf("%s/%d/tasks/%d/submissions%s", ovBase, pathID, taskID, suffix)
}

const subBody = `{"language":"go","code":"package main"}`

func TestSubmissionRoutesRequireSession(t *testing.T) {
	mux, _, pathID, taskID := subServer(t, "code-writing")
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, subURL(pathID, taskID, "")},
		{http.MethodGet, subURL(pathID, taskID, "/latest")},
		// The session check comes before the method check.
		{http.MethodGet, subURL(pathID, taskID, "")},
		{http.MethodPost, subURL(pathID, taskID, "/latest")},
	} {
		rec := ovDo(mux, tc.method, tc.path, "", subBody)
		if rec.Code != http.StatusUnauthorized || *ovEnv(t, rec).Success {
			t.Errorf("%s %s: want 401 failure envelope, got %d: %s", tc.method, tc.path, rec.Code, rec.Body)
		}
	}
}

func TestSubmissionMethodNotAllowedEnvelope(t *testing.T) {
	// TestSubmissionRoutesMethodNotAllowed checks the Allow header values.
	// This one checks that the body is a failure envelope.
	mux, _, pathID, taskID := subServer(t, "code-writing")
	rec := ovDo(mux, http.MethodPut, subURL(pathID, taskID, ""), ovOwner, subBody)
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "POST" || *ovEnv(t, rec).Success {
		t.Fatalf("got %d Allow=%q: %s", rec.Code, rec.Header().Get("Allow"), rec.Body)
	}
}

func TestCreateSubmissionBodyShape(t *testing.T) {
	mux, _, pathID, taskID := subServer(t, "code-writing")
	rec := ovDo(mux, http.MethodPost, subURL(pathID, taskID, ""), ovOwner, subBody)
	if rec.Code != http.StatusCreated || !*ovEnv(t, rec).Success {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body)
	}
	var env struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Data) != 4 {
		t.Errorf("want exactly id, language, status and created_at, got %v", env.Data)
	}
	for _, k := range []string{"id", "language", "status", "created_at"} {
		if _, ok := env.Data[k]; !ok {
			t.Errorf("data lacks %q: %s", k, rec.Body)
		}
	}
	if env.Data["language"] != "go" || env.Data["status"] != "pending" {
		t.Errorf("language/status = %v/%v", env.Data["language"], env.Data["status"])
	}
	if strings.Contains(rec.Body.String(), "package main") {
		t.Errorf("201 body echoes the code: %s", rec.Body)
	}

	latest := ovDo(mux, http.MethodGet, subURL(pathID, taskID, "/latest"), ovOwner, "")
	if latest.Code != http.StatusOK || !strings.Contains(latest.Body.String(), "package main") {
		t.Errorf("latest: %d %s", latest.Code, latest.Body)
	}
}

func TestLatestSubmissionNotFound(t *testing.T) {
	mux, _, pathID, taskID := subServer(t, "code-writing")
	rec := ovDo(mux, http.MethodGet, subURL(pathID, taskID, "/latest"), ovOwner, "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Submission not found") || *ovEnv(t, rec).Success {
		t.Fatalf("want 404 Submission not found, got %d: %s", rec.Code, rec.Body)
	}
}

func TestSubmissionRejectsOtherTaskTypes(t *testing.T) {
	mux, _, pathID, taskID := subServer(t, "exercise")
	rec := ovDo(mux, http.MethodPost, subURL(pathID, taskID, ""), ovOwner, subBody)
	if rec.Code != http.StatusUnprocessableEntity || *ovEnv(t, rec).Success {
		t.Fatalf("want 422, got %d: %s", rec.Code, rec.Body)
	}
}

func TestSubmissionOnCompletedTaskConflicts(t *testing.T) {
	mux, repo, pathID, taskID := subServer(t, "code-writing")
	if err := repo.CompleteTask(context.Background(), ovOwner, pathID, taskID); err != nil {
		t.Fatal(err)
	}
	rec := ovDo(mux, http.MethodPost, subURL(pathID, taskID, ""), ovOwner, subBody)
	if rec.Code != http.StatusConflict || *ovEnv(t, rec).Success {
		t.Fatalf("want 409, got %d: %s", rec.Code, rec.Body)
	}
}

// TestOtherEndpointsKeepTheirResponses is a small regression check that the
// submission routes did not change the existing endpoints.
func TestOtherEndpointsKeepTheirResponses(t *testing.T) {
	mux, _, pathID, taskID := subServer(t, "code-writing")
	base := fmt.Sprintf("%s/%d", ovBase, pathID)
	for _, tc := range []struct {
		name, method, path, token, body string
		want                            int
	}{
		{"list paths", http.MethodGet, ovBase, ovOwner, "", 200},
		{"list paths 401", http.MethodGet, ovBase, "", "", 401},
		{"overview", http.MethodGet, base + "/overview", ovOwner, "", 200},
		{"tasks", http.MethodGet, base + "/tasks", ovOwner, "", 200},
		{"progress", http.MethodGet, base + "/progress", ovOwner, "", 200},
		{"task overview", http.MethodGet, fmt.Sprintf("%s/tasks/%d/overview", base, taskID), ovOwner, "", 200},
		{"foreign overview 404", http.MethodGet, base + "/overview", ovOther, "", 404},
		{"paths DELETE 405", http.MethodDelete, ovBase, ovOwner, "", 405},
		{"retired task PUT 405", http.MethodPut, fmt.Sprintf("%s/tasks/%d", base, taskID), ovOwner, `{"completed":true}`, 405},
		{"unknown task 404", http.MethodGet, base + "/tasks/99999/overview", ovOwner, "", 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := ovDo(mux, tc.method, tc.path, tc.token, tc.body)
			if rec.Code != tc.want {
				t.Fatalf("want %d, got %d: %s", tc.want, rec.Code, rec.Body)
			}
			if got := *ovEnv(t, rec).Success; got != (tc.want < 400) {
				t.Errorf("success = %v for status %d", got, rec.Code)
			}
		})
	}
}
