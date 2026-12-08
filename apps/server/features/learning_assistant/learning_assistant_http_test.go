package learningassistant_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	learningassistant "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm/prompts"
)

const chatPath = "/api/v1/users/me/paths/3/tasks/9/assistant/chat"

type verifier struct{}

func (verifier) VerifyAccessToken(token string) (string, error) {
	if token == "good" {
		return "user-1", nil
	}
	return "", errors.New("bad token")
}

type tasks struct {
	err error
	// seenPath and seenTask record what the service asked for.
	seenPath, seenTask int64
	lc                 services.LearningContext
}

func (t *tasks) LearningContext(_ context.Context, p, k int64) (services.LearningContext, error) {
	t.seenPath, t.seenTask = p, k
	return t.lc, t.err
}

type generator struct {
	reply string
	err   error
	got   llm.Request
	calls int
}

func (g *generator) Generate(_ context.Context, r llm.Request) (string, error) {
	g.calls++
	g.got = r
	return g.reply, g.err
}

func setup(t *testing.T, tk *tasks, g *generator) http.Handler {
	t.Helper()
	lib, err := prompts.Default()
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	learningassistant.RegisterRoutes(learningassistant.Deps{Verifier: verifier{}, Tasks: tk, LLM: g, Prompts: lib})(mux)
	return mux
}

func do(h http.Handler, method, body string, mutate func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, chatPath, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer good")
	req.Header.Set("Content-Type", "application/json")
	if mutate != nil {
		mutate(req)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

type envelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) envelope {
	t.Helper()
	var e envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("body %q: %v", rec.Body.String(), err)
	}
	return e
}

const question = `{"messages":[{"role":"user","content":"I don't understand the task."}],"code":"func x() {}"}`

func TestChatSuccess(t *testing.T) {
	tk, g := &tasks{lc: services.LearningContext{TaskTitle: "Sum"}}, &generator{reply: "This task asks you to add."}
	rec := do(setup(t, tk, g), http.MethodPost, question, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var data struct {
		Message struct{ Role, Content string }
	}
	if err := json.Unmarshal(decode(t, rec).Data, &data); err != nil {
		t.Fatal(err)
	}
	if data.Message.Role != "assistant" || data.Message.Content != "This task asks you to add." {
		t.Fatalf("data = %+v", data)
	}
	if tk.seenPath != 3 || tk.seenTask != 9 {
		t.Fatalf("task source asked for path %d task %d", tk.seenPath, tk.seenTask)
	}
}

func TestChatIntroductionNeedsNoMessages(t *testing.T) {
	g := &generator{reply: "Welcome"}
	rec := do(setup(t, &tasks{}, g), http.MethodPost, `{"messages":[]}`, nil)
	if rec.Code != http.StatusOK || g.calls != 1 {
		t.Fatalf("status = %d, calls = %d", rec.Code, g.calls)
	}
}

func TestChatAuthentication(t *testing.T) {
	g := &generator{reply: "x"}
	h := setup(t, &tasks{}, g)
	for name, mutate := range map[string]func(*http.Request){
		"no token":  func(r *http.Request) { r.Header.Del("Authorization") },
		"bad token": func(r *http.Request) { r.Header.Set("Authorization", "Bearer nope") },
	} {
		if rec := do(h, http.MethodPost, question, mutate); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d", name, rec.Code)
		}
	}
	if g.calls != 0 {
		t.Fatal("the model was called without authentication")
	}
}

func TestChatCookieNeedsJSONContentType(t *testing.T) {
	h := setup(t, &tasks{}, &generator{reply: "x"})
	rec := do(h, http.MethodPost, question, func(r *http.Request) {
		r.Header.Del("Authorization")
		r.Header.Set("Content-Type", "text/plain")
		r.AddCookie(&http.Cookie{Name: "access_token", Value: "good"})
	})
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestChatMethodNotAllowed(t *testing.T) {
	rec := do(setup(t, &tasks{}, &generator{}), http.MethodGet, "", nil)
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != http.MethodPost {
		t.Fatalf("status = %d, Allow = %q", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestChatErrorMapping(t *testing.T) {
	tests := []struct {
		name   string
		tasks  *tasks
		gen    *generator
		body   string
		status int
	}{
		{"task not found", &tasks{err: services.ErrTaskNotFound}, &generator{}, question, 404},
		{"task locked", &tasks{err: &services.TaskLockedError{CurrentTaskID: 4}}, &generator{}, question, 403},
		{"not configured", &tasks{}, &generator{err: llm.ErrNotConfigured}, question, 503},
		{"unclassified failure", &tasks{}, &generator{err: errors.New("db exploded sk-secret")}, question, 500},
		{"provider failure wrapped", &tasks{}, &generator{err: errors.Join(llm.ErrProvider, errors.New("sk-secret"))}, question, 502},
		{"timeout", &tasks{}, &generator{err: llm.ErrTimeout}, question, 504},
		{"empty reply", &tasks{}, &generator{err: llm.ErrEmptyResponse}, question, 502},
		{"system role", &tasks{}, &generator{}, `{"messages":[{"role":"system","content":"x"},{"role":"user","content":"q"}]}`, 422},
		{"assistant last", &tasks{}, &generator{}, `{"messages":[{"role":"assistant","content":"x"}]}`, 422},
		{"unknown field", &tasks{}, &generator{}, `{"messages":[],"task_description":"forged"}`, 422},
		{"wrong type", &tasks{}, &generator{}, `{"messages":"hi"}`, 422},
		{"bad json", &tasks{}, &generator{}, `{`, 400},
		{"body too large", &tasks{}, &generator{}, `{"code":"` + strings.Repeat("x", 300<<10) + `"}`, 413},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(setup(t, tt.tasks, tt.gen), http.MethodPost, tt.body, nil)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.status, rec.Body)
			}
			e := decode(t, rec)
			if e.Success {
				t.Fatal("success = true")
			}
			if strings.Contains(rec.Body.String(), "sk-secret") {
				t.Fatalf("response leaks provider text: %s", rec.Body)
			}
		})
	}
}

func TestChatLockedBodyNamesCurrentTask(t *testing.T) {
	rec := do(setup(t, &tasks{err: &services.TaskLockedError{CurrentTaskID: 4}}, &generator{}), http.MethodPost, question, nil)
	var data struct {
		CurrentTaskID int64 `json:"current_task_id"`
	}
	if err := json.Unmarshal(decode(t, rec).Data, &data); err != nil || data.CurrentTaskID != 4 {
		t.Fatalf("data = %+v, %v", data, err)
	}
}

func TestChatInvalidIDs(t *testing.T) {
	h := setup(t, &tasks{}, &generator{})
	for _, p := range []string{"0/tasks/9", "3/tasks/abc", "-1/tasks/9"} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/users/me/paths/"+p+"/assistant/chat", strings.NewReader(question))
		req.Header.Set("Authorization", "Bearer good")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d", p, rec.Code)
		}
	}
}

// Task facts in the request body are rejected, so a client cannot supply them.
func TestChatIgnoresClientSuppliedContext(t *testing.T) {
	g := &generator{reply: "x"}
	tk := &tasks{lc: services.LearningContext{TaskTitle: "Real title"}}
	body := `{"messages":[{"role":"user","content":"hi"}],"skill_level":"expert"}`
	if rec := do(setup(t, tk, g), http.MethodPost, body, nil); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", rec.Code)
	}
	if g.calls != 0 {
		t.Fatal("model called")
	}
}
