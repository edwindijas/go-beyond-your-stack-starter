package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

type sentinelStatusCase struct {
	err    error
	status int
}

var sentinelStatusCases = []sentinelStatusCase{
	{repositories.ErrNotFound, http.StatusNotFound},
	{repositories.ErrDuplicateName, http.StatusConflict},
	{repositories.ErrHasChildren, http.StatusConflict},
	{repositories.ErrInUse, http.StatusConflict},
	{repositories.ErrParentNotFound, http.StatusUnprocessableEntity},
	{repositories.ErrInvalidHierarchy, http.StatusUnprocessableEntity},
}

// sentinelStatusRoute describes one endpoint and the repository method it reaches.
type sentinelStatusRoute struct {
	method, path, repoMethod string
	body                     bool
}

var sentinelStatusRoutes = []sentinelStatusRoute{
	{http.MethodPost, "/api/skills", fakerepo.MethodCreate, true},
	{http.MethodGet, "/api/skills/%d", fakerepo.MethodGetByID, false},
	{http.MethodGet, "/api/skills", fakerepo.MethodListRoots, false},
	{http.MethodGet, "/api/skills?all=true", fakerepo.MethodListAll, false},
	{http.MethodGet, "/api/skills/%d/children", fakerepo.MethodListChildren, false},
	{http.MethodPut, "/api/skills/%d", fakerepo.MethodUpdate, true},
	{http.MethodDelete, "/api/skills/%d", fakerepo.MethodDelete, false},
}

// Feature: skills-routes, Property 15: Repository sentinel errors map to the correct status code
// **Validates: Requirements 8.1, 8.2, 8.3, 8.4, 8.5**
func TestProperty_SentinelErrorsMapToStatusCode(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		tc := rapid.SampledFrom(sentinelStatusCases).Draw(rt, "case")
		rte := rapid.SampledFrom(sentinelStatusRoutes).Draw(rt, "route")
		id := rapid.Int64Range(1, 1_000_000).Draw(rt, "id")
		name := rapid.StringMatching(`[A-Za-z][A-Za-z0-9 ]{0,30}[A-Za-z0-9]`).Draw(rt, "name")

		repo := fakerepo.New()
		if rte.repoMethod == "ListChildren" {
			// ListChildren first checks the parent exists, so seed it.
			seeded, err := repo.Create(context.Background(), "parent", nil)
			if err != nil {
				rt.Fatal(err)
			}
			id = seeded.ID
		}
		repo.SetError(rte.repoMethod, tc.err)
		ctrl := controllers.NewSkillsController(services.NewSkillsService(repo))

		mux := http.NewServeMux()
		mux.HandleFunc("POST /api/skills", ctrl.Create)
		mux.HandleFunc("GET /api/skills", ctrl.List)
		mux.HandleFunc("GET /api/skills/{id}", ctrl.Get)
		mux.HandleFunc("PUT /api/skills/{id}", ctrl.Update)
		mux.HandleFunc("DELETE /api/skills/{id}", ctrl.Delete)
		mux.HandleFunc("GET /api/skills/{id}/children", ctrl.ListChildren)

		path := rte.path
		if strings.Contains(path, "%d") {
			path = fmt.Sprintf(path, id)
		}
		var body *strings.Reader
		if rte.body {
			b, _ := json.Marshal(map[string]any{"name": name, "parent_id": nil})
			body = strings.NewReader(string(b))
		} else {
			body = strings.NewReader("")
		}
		req := httptest.NewRequest(rte.method, path, body)
		if rte.body {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != tc.status {
			rt.Fatalf("%s %s with %v: status = %d, want %d (body %s)", rte.method, path, tc.err, rec.Code, tc.status, rec.Body.String())
		}
		var env map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			rt.Fatalf("response is not JSON: %v", err)
		}
		if string(env["success"]) != "false" {
			rt.Fatalf("success = %s, want false", env["success"])
		}
		if d, ok := env["data"]; !ok || string(d) != "null" {
			rt.Fatalf("data = %s, want null", d)
		}
	})
}
