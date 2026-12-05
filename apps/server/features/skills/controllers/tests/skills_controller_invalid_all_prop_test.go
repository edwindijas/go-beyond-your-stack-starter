package tests

import (
	"context"
	"encoding/json"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

// invalidAllFailService fails the test if the controller reaches the service.
type invalidAllFailService struct{ t *rapid.T }

func (s invalidAllFailService) fail(op string) {
	s.t.Fatalf("service.%s called for invalid all value", op)
}

func (s invalidAllFailService) Create(context.Context, string, *int64) (services.SkillView, error) {
	s.fail("Create")
	return services.SkillView{}, nil
}
func (s invalidAllFailService) Get(context.Context, int64) (services.SkillView, error) {
	s.fail("Get")
	return services.SkillView{}, nil
}
func (s invalidAllFailService) ListRoots(context.Context) ([]services.SkillView, error) {
	s.fail("ListRoots")
	return nil, nil
}
func (s invalidAllFailService) ListAll(context.Context) ([]services.SkillView, error) {
	s.fail("ListAll")
	return nil, nil
}
func (s invalidAllFailService) ListChildren(context.Context, int64) ([]services.SkillView, error) {
	s.fail("ListChildren")
	return nil, nil
}
func (s invalidAllFailService) Update(context.Context, int64, string, *int64) (services.SkillView, error) {
	s.fail("Update")
	return services.SkillView{}, nil
}
func (s invalidAllFailService) Delete(context.Context, int64) error {
	s.fail("Delete")
	return nil
}

// invalidAllValueGen yields non-empty values other than "true" and "false".
// An empty value is treated as an absent parameter, so it is excluded.
func invalidAllValueGen() *rapid.Generator[string] {
	arbitrary := rapid.String().Filter(func(s string) bool {
		return s != "" && s != "true" && s != "false"
	})
	nearMiss := rapid.SampledFrom([]string{
		"TRUE", "True", "FALSE", "False", "1", "0", "yes", "no", " true", "true ", "tru", "falsee", "t", "f", "null",
	})
	return rapid.OneOf(arbitrary, nearMiss)
}

// Feature: skills-routes, Property 5: Invalid all values are rejected
// **Validates: Requirements 3.6**
func TestProperty_InvalidAllValuesAreRejected(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		val := invalidAllValueGen().Draw(rt, "all")
		ctrl := controllers.NewSkillsController(invalidAllFailService{t: rt})

		req := httptest.NewRequest(http.MethodGet, "/api/skills?all="+url.QueryEscape(val), nil)
		rec := httptest.NewRecorder()
		ctrl.List(rec, req)

		if rec.Code != http.StatusBadRequest {
			rt.Fatalf("all=%q: status = %d, want 400; body=%s", val, rec.Code, rec.Body.String())
		}
		var env map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			rt.Fatalf("all=%q: invalid JSON body: %v", val, err)
		}
		if success, ok := env["success"].(bool); !ok || success {
			rt.Fatalf("all=%q: success = %v, want false", val, env["success"])
		}
		msg, _ := env["message"].(string)
		if !strings.Contains(msg, "all") {
			rt.Fatalf("all=%q: message %q does not identify the 'all' parameter", val, msg)
		}
	})
}
