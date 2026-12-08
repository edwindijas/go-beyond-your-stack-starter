package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"context"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/services"
)

// lockedService embeds Servicer so that only the methods under test are
// implemented. GetTaskOverview always reports a locked task.
type lockedService struct {
	Servicer
	err error
}

func (s lockedService) GetTaskOverview(context.Context, int64, int64) (services.TaskOverview, error) {
	return services.TaskOverview{}, s.err
}

func TestGetTaskOverviewLocked(t *testing.T) {
	c := New(lockedService{err: fmt.Errorf("guard: %w", &services.TaskLockedError{CurrentTaskID: 42})})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{pathId}/tasks/{taskId}/overview", c.GetTaskOverview)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/1/tasks/9/overview", nil))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	var env struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    map[string]any
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Success || env.Message != "Complete your current task first" {
		t.Fatalf("envelope = %+v", env)
	}
	if got, ok := env.Data["current_task_id"].(float64); !ok || got != 42 {
		t.Fatalf("data = %v, want current_task_id 42", env.Data)
	}
	if len(env.Data) != 1 {
		t.Fatalf("data has extra keys: %v", env.Data)
	}
	body := rec.Body.String()
	for _, leak := range []string{"title", "question", "hints", "definition"} {
		if strings.Contains(body, leak) {
			t.Fatalf("body leaks %q: %s", leak, body)
		}
	}
}

// langService records the language it receives and rejects any language
// other than "go" and "python" like the real service does.
type langService struct {
	Servicer
	gotLanguage string
}

func (s *langService) check(language string) error {
	s.gotLanguage = language
	if language != "" && language != "go" && language != "python" {
		return services.ErrInvalidLanguage
	}
	return nil
}

func (s *langService) GetQuestion(_ context.Context, _, _ int64, language string) (services.Question, error) {
	if err := s.check(language); err != nil {
		return services.Question{}, err
	}
	return services.Question{Question: "q in " + language}, nil
}

func (s *langService) SubmitAnswer(_ context.Context, _, _ int64, _, language string) (services.Verdict, error) {
	if err := s.check(language); err != nil {
		return services.Verdict{}, err
	}
	return services.Verdict{Correct: true, Explanation: "ok " + language}, nil
}

func langMux(s *langService) *http.ServeMux {
	c := New(s)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{pathId}/tasks/{taskId}/question", c.GetQuestion)
	mux.HandleFunc("POST /{pathId}/tasks/{taskId}/answer", c.SubmitAnswer)
	return mux
}

func serve(mux *http.ServeMux, method, target, body string) *httptest.ResponseRecorder {
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, target, nil)
	} else {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestGetQuestionLanguage(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		wantCode int
		wantLang string
		wantBody string
	}{
		{"valid language", "?language=python", http.StatusOK, "python", "q in python"},
		{"absent language", "", http.StatusOK, "", "q in "},
		{"invalid language", "?language=cobol", http.StatusUnprocessableEntity, "cobol", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &langService{}
			rec := serve(langMux(s), http.MethodGet, "/1/tasks/2/question"+tt.query, "")
			if rec.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantCode, rec.Body)
			}
			if s.gotLanguage != tt.wantLang {
				t.Fatalf("service language = %q, want %q", s.gotLanguage, tt.wantLang)
			}
			if tt.wantBody != "" && !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Fatalf("body = %s, want %q", rec.Body, tt.wantBody)
			}
		})
	}
}

func TestSubmitAnswerLanguage(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantCode int
		wantLang string
	}{
		{"with language", `{"option_id":"a","language":"go"}`, http.StatusOK, "go"},
		{"absent language", `{"option_id":"a"}`, http.StatusOK, ""},
		{"invalid language", `{"option_id":"a","language":"cobol"}`, http.StatusUnprocessableEntity, "cobol"},
		{"unknown field still rejected", `{"option_id":"a","lang":"go"}`, http.StatusUnprocessableEntity, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &langService{}
			rec := serve(langMux(s), http.MethodPost, "/1/tasks/2/answer", tt.body)
			if rec.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantCode, rec.Body)
			}
			if s.gotLanguage != tt.wantLang {
				t.Fatalf("service language = %q, want %q", s.gotLanguage, tt.wantLang)
			}
		})
	}
}

// subService is a stub for the submission endpoints.
type subService struct {
	Servicer
	err                error
	gotLang, gotCode   string
	createCalls        int
	gotPathID, gotTask int64
}

func (s *subService) CreateSubmission(_ context.Context, pathID, taskID int64, language, code string) (services.Submission, error) {
	s.createCalls++
	s.gotPathID, s.gotTask, s.gotLang, s.gotCode = pathID, taskID, language, code
	if s.err != nil {
		return services.Submission{}, s.err
	}
	return services.Submission{ID: 7, Language: language, Code: code, Status: "pending", CreatedAt: time.Unix(0, 0).UTC()}, nil
}

func (s *subService) LatestSubmission(context.Context, int64, int64) (services.Submission, error) {
	if s.err != nil {
		return services.Submission{}, s.err
	}
	return services.Submission{ID: 8, Language: "go", Code: "x := 1", Status: "pending", CreatedAt: time.Unix(0, 0).UTC()}, nil
}

func subMux(s *subService) *http.ServeMux {
	c := New(s)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /{pathId}/tasks/{taskId}/submissions", c.CreateSubmission)
	mux.HandleFunc("GET /{pathId}/tasks/{taskId}/submissions/latest", c.LatestSubmission)
	return mux
}

func TestCreateSubmission(t *testing.T) {
	s := &subService{}
	rec := serve(subMux(s), http.MethodPost, "/3/tasks/4/submissions", `{"language":"go","code":"package main"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var env struct {
		Success bool           `json:"success"`
		Data    map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.Success || len(env.Data) != 4 || env.Data["id"].(float64) != 7 || env.Data["status"] != "pending" || env.Data["language"] != "go" {
		t.Fatalf("data = %v", env.Data)
	}
	if _, ok := env.Data["created_at"]; !ok {
		t.Fatalf("no created_at: %v", env.Data)
	}
	if s.gotPathID != 3 || s.gotTask != 4 || s.gotLang != "go" || s.gotCode != "package main" {
		t.Fatalf("service got %+v", s)
	}
}

func TestCreateSubmissionRejectsBadBodies(t *testing.T) {
	for name, body := range map[string]string{
		"completed":  `{"language":"go","code":"x","completed":true}`,
		"status":     `{"language":"go","code":"x","status":"verified"}`,
		"user_id":    `{"language":"go","code":"x","user_id":"u"}`,
		"wrong type": `{"language":"go","code":5}`,
	} {
		t.Run(name, func(t *testing.T) {
			s := &subService{}
			rec := serve(subMux(s), http.MethodPost, "/1/tasks/2/submissions", body)
			if rec.Code != http.StatusUnprocessableEntity || s.createCalls != 0 {
				t.Fatalf("status = %d, calls = %d: %s", rec.Code, s.createCalls, rec.Body)
			}
		})
	}
	rec := serve(subMux(&subService{}), http.MethodPost, "/0/tasks/2/submissions", `{"language":"go","code":"x"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad id status = %d", rec.Code)
	}
}

func TestCreateSubmissionBodyLimit(t *testing.T) {
	// 20000 four-byte runes is 80000 bytes and must be accepted.
	code := strings.Repeat("😀", 20000)
	s := &subService{}
	rec := serve(subMux(s), http.MethodPost, "/1/tasks/2/submissions", `{"language":"go","code":"`+code+`"}`)
	if rec.Code != http.StatusCreated || s.gotCode != code {
		t.Fatalf("status = %d: %.200s", rec.Code, rec.Body)
	}
	huge := strings.Repeat("a", maxSubmissionBodyBytes)
	rec = serve(subMux(&subService{}), http.MethodPost, "/1/tasks/2/submissions", `{"language":"go","code":"`+huge+`"}`)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversize status = %d", rec.Code)
	}
}

func TestSubmissionErrorMapping(t *testing.T) {
	tests := []struct {
		err  error
		code int
		msg  string
	}{
		{services.ErrInvalidSubmission, http.StatusUnprocessableEntity, ""},
		{services.ErrTaskCompleted, http.StatusConflict, ""},
		{&services.TaskLockedError{CurrentTaskID: 5}, http.StatusForbidden, ""},
		{services.ErrPathNotFound, http.StatusNotFound, "Task not found"},
		{services.ErrUnauthorized, http.StatusUnauthorized, ""},
	}
	for _, tt := range tests {
		s := &subService{err: tt.err}
		rec := serve(subMux(s), http.MethodPost, "/1/tasks/2/submissions", `{"language":"go","code":"x"}`)
		if rec.Code != tt.code || (tt.msg != "" && !strings.Contains(rec.Body.String(), tt.msg)) {
			t.Errorf("create %v: status = %d: %s", tt.err, rec.Code, rec.Body)
		}
		rec = serve(subMux(s), http.MethodGet, "/1/tasks/2/submissions/latest", "")
		if tt.err != services.ErrInvalidSubmission && tt.err != services.ErrTaskCompleted && rec.Code != tt.code {
			t.Errorf("latest %v: status = %d: %s", tt.err, rec.Code, rec.Body)
		}
	}
}

func TestLatestSubmission(t *testing.T) {
	rec := serve(subMux(&subService{}), http.MethodGet, "/1/tasks/2/submissions/latest", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var env struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Data) != 5 || env.Data["code"] != "x := 1" || env.Data["id"].(float64) != 8 {
		t.Fatalf("data = %v", env.Data)
	}

	rec = serve(subMux(&subService{err: services.ErrSubmissionNotFound}), http.MethodGet, "/1/tasks/2/submissions/latest", "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Submission not found") {
		t.Fatalf("not found: %d %s", rec.Code, rec.Body)
	}
}
