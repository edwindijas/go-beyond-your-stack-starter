package tests

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
	"pgregory.net/rapid"
)

type unmappedErrOp struct {
	method string
	target string
	body   string
}

var unmappedErrOps = []unmappedErrOp{
	{http.MethodPost, "/api/skills", `{"name":"go"}`},
	{http.MethodGet, "/api/skills", ""},
	{http.MethodGet, "/api/skills?all=true", ""},
	{http.MethodGet, "/api/skills/1", ""},
	{http.MethodGet, "/api/skills/1/children", ""},
	{http.MethodPut, "/api/skills/1", `{"name":"go"}`},
	{http.MethodDelete, "/api/skills/1", ""},
}

var unmappedErrMethods = []string{
	fakerepo.MethodCreate, fakerepo.MethodGetByID, fakerepo.MethodListAll,
	fakerepo.MethodListRoots, fakerepo.MethodListChildren,
	fakerepo.MethodUpdate, fakerepo.MethodDelete,
}

func unmappedErrMux(c *controllers.SkillsController) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/skills", c.Create)
	mux.HandleFunc("GET /api/skills", c.List)
	mux.HandleFunc("GET /api/skills/{id}", c.Get)
	mux.HandleFunc("PUT /api/skills/{id}", c.Update)
	mux.HandleFunc("DELETE /api/skills/{id}", c.Delete)
	mux.HandleFunc("GET /api/skills/{id}/children", c.ListChildren)
	return mux
}

// Feature: skills-routes, Property 16: Unmapped repository errors become a generic 500 without leaking details
// **Validates: Requirements 8.6**
func TestProperty16_UnmappedRepositoryErrorsBecomeGeneric500(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// The prefix cannot occur in any response text the API produces itself.
		msg := "unmapped-repo-failure-" + rapid.StringN(0, 60, -1).Draw(t, "msg")
		var scripted error = errors.New(msg)
		if rapid.Bool().Draw(t, "wrapped") {
			scripted = fmt.Errorf("repo op: %w", scripted)
		}
		op := rapid.SampledFrom(unmappedErrOps).Draw(t, "op")

		repo := fakerepo.New()
		for _, m := range unmappedErrMethods {
			repo.SetError(m, scripted)
		}
		mux := unmappedErrMux(controllers.NewSkillsController(services.NewSkillsService(repo)))

		req := httptest.NewRequest(op.method, op.target, strings.NewReader(op.body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("%s %s: status = %d, want 500; body=%s", op.method, op.target, rec.Code, rec.Body.String())
		}
		var env struct {
			Success bool   `json:"success"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("invalid JSON body %q: %v", rec.Body.String(), err)
		}
		if env.Success {
			t.Fatalf("success = true, want false")
		}
		if env.Message != "Internal server error" {
			t.Fatalf("message = %q, want %q", env.Message, "Internal server error")
		}
		body := rec.Body.String()
		escaped, _ := json.Marshal(msg)
		if strings.Contains(body, msg) || strings.Contains(body, strings.Trim(string(escaped), `"`)) {
			t.Fatalf("body leaks original error text %q: %s", msg, body)
		}
	})
}
