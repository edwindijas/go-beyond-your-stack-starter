package tests

import (
	"context"
	"encoding/json"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

// invalidIDFailService fails the test if the controller reaches the service.
type invalidIDFailService struct{ t *rapid.T }

func (s invalidIDFailService) fail(op string) { s.t.Fatalf("service.%s called for invalid id", op) }

func (s invalidIDFailService) Create(context.Context, string, *int64) (services.SkillView, error) {
	s.fail("Create")
	return services.SkillView{}, nil
}
func (s invalidIDFailService) Get(context.Context, int64) (services.SkillView, error) {
	s.fail("Get")
	return services.SkillView{}, nil
}
func (s invalidIDFailService) ListRoots(context.Context) ([]services.SkillView, error) {
	s.fail("ListRoots")
	return nil, nil
}
func (s invalidIDFailService) ListAll(context.Context) ([]services.SkillView, error) {
	s.fail("ListAll")
	return nil, nil
}
func (s invalidIDFailService) ListChildren(context.Context, int64) ([]services.SkillView, error) {
	s.fail("ListChildren")
	return nil, nil
}
func (s invalidIDFailService) Update(context.Context, int64, string, *int64) (services.SkillView, error) {
	s.fail("Update")
	return services.SkillView{}, nil
}
func (s invalidIDFailService) Delete(context.Context, int64) error {
	s.fail("Delete")
	return nil
}

// invalidIDIsInvalid reports whether seg is not a base-10 integer >= 1 fitting in int64.
func invalidIDIsInvalid(seg string) bool {
	n, err := strconv.ParseInt(seg, 10, 64)
	return err != nil || n < 1
}

// invalidIDSegmentGen yields path segments that are not valid ids.
func invalidIDSegmentGen() *rapid.Generator[string] {
	arbitrary := rapid.String().Filter(func(s string) bool {
		// Empty segments don't match the mux pattern; "." and ".." are cleaned by the mux.
		return s != "" && s != "." && s != ".." && !strings.Contains(s, "/") && invalidIDIsInvalid(s)
	})
	nonPositive := rapid.Map(rapid.Int64Max(0), func(n int64) string { return strconv.FormatInt(n, 10) })
	overflow := rapid.StringMatching(`[1-9][0-9]{19,30}`)
	negOverflow := rapid.StringMatching(`-[1-9][0-9]{19,30}`)
	alnum := rapid.StringMatching(`[A-Za-z][A-Za-z0-9_.\-]{0,20}`)
	return rapid.OneOf(arbitrary, nonPositive, overflow, negOverflow, alnum)
}

// Feature: skills-routes, Property 10: Invalid id path segments are rejected
// **Validates: Requirements 7.1**
func TestProperty_InvalidIDSegmentsAreRejected(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		seg := invalidIDSegmentGen().Draw(rt, "segment")
		ctrl := controllers.NewSkillsController(invalidIDFailService{t: rt})

		mux := http.NewServeMux()
		mux.HandleFunc("GET /api/skills/{id}", ctrl.Get)
		mux.HandleFunc("PUT /api/skills/{id}", ctrl.Update)
		mux.HandleFunc("DELETE /api/skills/{id}", ctrl.Delete)
		mux.HandleFunc("GET /api/skills/{id}/children", ctrl.ListChildren)

		escaped := url.PathEscape(seg)
		validBody := `{"name":"Go","parent_id":null}`
		cases := []struct {
			method, path, body string
		}{
			{http.MethodGet, "/api/skills/" + escaped, ""},
			{http.MethodPut, "/api/skills/" + escaped, validBody},
			{http.MethodDelete, "/api/skills/" + escaped, ""},
			{http.MethodGet, "/api/skills/" + escaped + "/children", ""},
		}
		for _, c := range cases {
			req := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				rt.Fatalf("%s %s (segment %q): status = %d, want 400; body=%s", c.method, c.path, seg, rec.Code, rec.Body.String())
			}
			var env map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
				rt.Fatalf("%s %s: invalid JSON body: %v", c.method, c.path, err)
			}
			if success, ok := env["success"].(bool); !ok || success {
				rt.Fatalf("%s %s: success = %v, want false", c.method, c.path, env["success"])
			}
			if data, present := env["data"]; !present || data != nil {
				rt.Fatalf("%s %s: data = %v, want null", c.method, c.path, env["data"])
			}
		}
	})
}
