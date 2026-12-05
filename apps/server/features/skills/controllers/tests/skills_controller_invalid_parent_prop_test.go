package tests

import (
	"context"
	"encoding/json"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
	"pgregory.net/rapid"
)

// invalidParentFailingServicer fails the test if any service method is called.
type invalidParentFailingServicer struct {
	t *rapid.T
}

func (s invalidParentFailingServicer) fail(method string) {
	s.t.Fatalf("service.%s must not be called for an invalid parent_id", method)
}

func (s invalidParentFailingServicer) Create(context.Context, string, *int64) (services.SkillView, error) {
	s.fail("Create")
	return services.SkillView{}, nil
}
func (s invalidParentFailingServicer) Get(context.Context, int64) (services.SkillView, error) {
	s.fail("Get")
	return services.SkillView{}, nil
}
func (s invalidParentFailingServicer) ListRoots(context.Context) ([]services.SkillView, error) {
	s.fail("ListRoots")
	return nil, nil
}
func (s invalidParentFailingServicer) ListAll(context.Context) ([]services.SkillView, error) {
	s.fail("ListAll")
	return nil, nil
}
func (s invalidParentFailingServicer) ListChildren(context.Context, int64) ([]services.SkillView, error) {
	s.fail("ListChildren")
	return nil, nil
}
func (s invalidParentFailingServicer) Update(context.Context, int64, string, *int64) (services.SkillView, error) {
	s.fail("Update")
	return services.SkillView{}, nil
}
func (s invalidParentFailingServicer) Delete(context.Context, int64) error {
	s.fail("Delete")
	return nil
}

// invalidParentValueGen produces parent_id values that are neither null nor an integer >= 1.
func invalidParentValueGen() *rapid.Generator[any] {
	return rapid.OneOf(
		rapid.Just[any](int64(0)),
		rapid.Map(rapid.Int64Range(-1<<62, -1), func(v int64) any { return v }),
		// Non-integer floats: a fractional part is guaranteed by adding .5.
		rapid.Map(rapid.Int64Range(-1_000_000, 1_000_000), func(v int64) any { return float64(v) + 0.5 }),
		rapid.Map(rapid.String(), func(v string) any { return v }),
		rapid.Map(rapid.Bool(), func(v bool) any { return v }),
		rapid.Just[any]([]any{}),
		rapid.Map(rapid.SliceOfN(rapid.Int64(), 1, 3), func(v []int64) any { return v }),
		rapid.Just[any](map[string]any{}),
		rapid.Map(rapid.String(), func(v string) any { return map[string]any{"id": v} }),
	)
}

// Feature: skills-routes, Property 14: Invalid parent_id values are rejected with 422
// **Validates: Requirements 7.5**
func TestProperty14_InvalidParentIDValuesAreRejectedWith422(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		parent := invalidParentValueGen().Draw(t, "parent")
		name := rapid.StringMatching(`[A-Za-z0-9]{1,50}`).Draw(t, "name")
		body, err := json.Marshal(map[string]any{"name": name, "parent_id": parent})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		controller := controllers.NewSkillsController(invalidParentFailingServicer{t: t})

		for _, op := range []string{"create", "update"} {
			rec := httptest.NewRecorder()
			if op == "create" {
				req := httptest.NewRequest(http.MethodPost, "/api/skills", strings.NewReader(string(body)))
				controller.Create(rec, req)
			} else {
				id := strconv.FormatInt(rapid.Int64Min(1).Draw(t, "id"), 10)
				req := httptest.NewRequest(http.MethodPut, "/api/skills/"+id, strings.NewReader(string(body)))
				req.SetPathValue("id", id)
				controller.Update(rec, req)
			}

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("%s: status = %d, want 422 for body %s", op, rec.Code, body)
			}
			var env struct {
				Success bool   `json:"success"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
				t.Fatalf("%s: decode response: %v", op, err)
			}
			if env.Success {
				t.Fatalf("%s: success = true, want false", op)
			}
			if !strings.Contains(env.Message, "parent_id") {
				t.Fatalf("%s: message %q does not mention parent_id", op, env.Message)
			}
		}
	})
}
