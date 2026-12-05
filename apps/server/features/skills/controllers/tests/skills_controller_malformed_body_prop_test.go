package tests

import (
	"context"
	"encoding/json"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

// malformedBodyFailingService fails the test if any service method is called.
type malformedBodyFailingService struct{ t *rapid.T }

func (s malformedBodyFailingService) fail() {
	s.t.Fatalf("service must not be called for a malformed body")
}

func (s malformedBodyFailingService) Create(context.Context, string, *int64) (services.SkillView, error) {
	s.fail()
	return services.SkillView{}, nil
}
func (s malformedBodyFailingService) Get(context.Context, int64) (services.SkillView, error) {
	s.fail()
	return services.SkillView{}, nil
}
func (s malformedBodyFailingService) ListRoots(context.Context) ([]services.SkillView, error) {
	s.fail()
	return nil, nil
}
func (s malformedBodyFailingService) ListAll(context.Context) ([]services.SkillView, error) {
	s.fail()
	return nil, nil
}
func (s malformedBodyFailingService) ListChildren(context.Context, int64) ([]services.SkillView, error) {
	s.fail()
	return nil, nil
}
func (s malformedBodyFailingService) Update(context.Context, int64, string, *int64) (services.SkillView, error) {
	s.fail()
	return services.SkillView{}, nil
}
func (s malformedBodyFailingService) Delete(context.Context, int64) error {
	s.fail()
	return nil
}

// malformedBodyValidObject draws a valid skill input JSON object.
func malformedBodyValidObject(t *rapid.T) []byte {
	name := rapid.StringMatching(`[A-Za-z0-9]{1,20}`).Draw(t, "name")
	obj := map[string]any{"name": name}
	if rapid.Bool().Draw(t, "withParent") {
		obj["parent_id"] = rapid.Int64Range(1, 1000).Draw(t, "parent")
	}
	b, _ := json.Marshal(obj)
	return b
}

// malformedBodyGen draws a body that is not a single valid JSON object.
func malformedBodyGen() *rapid.Generator[[]byte] {
	return rapid.Custom(func(t *rapid.T) []byte {
		switch rapid.IntRange(0, 3).Draw(t, "kind") {
		case 0: // truncated JSON (any strict prefix of a valid object)
			valid := malformedBodyValidObject(t)
			n := rapid.IntRange(0, len(valid)-1).Draw(t, "cut")
			return valid[:n]
		case 1: // array
			items := rapid.SliceOf(rapid.OneOf(
				rapid.Map(rapid.Int(), func(i int) any { return i }),
				rapid.Map(rapid.String(), func(s string) any { return s }),
				rapid.Just[any](map[string]any{"name": "x"}),
			)).Draw(t, "items")
			if items == nil {
				items = []any{}
			}
			b, _ := json.Marshal(items)
			return b
		case 2: // scalar, including a literal null
			var v any
			switch rapid.IntRange(0, 3).Draw(t, "scalar") {
			case 0:
				v = rapid.Float64().Draw(t, "num")
			case 1:
				v = rapid.String().Draw(t, "str")
			case 2:
				v = rapid.Bool().Draw(t, "bool")
			default:
				v = nil
			}
			b, _ := json.Marshal(v)
			return b
		default: // trailing non-whitespace data after a valid object
			valid := malformedBodyValidObject(t)
			trailing := rapid.OneOf(
				rapid.StringMatching(`[A-Za-z0-9{}\[\],:"]{1,10}`),
				rapid.Map(rapid.Just(0), func(int) string { return string(malformedBodyValidObject(t)) }),
			).Draw(t, "trailing")
			ws := rapid.StringMatching(`[ \t\n]{0,3}`).Draw(t, "ws")
			return append(append(append([]byte{}, valid...), []byte(ws)...), []byte(trailing)...)
		}
	})
}

// Feature: skills-routes, Property 11: Malformed request bodies are rejected
// **Validates: Requirements 7.2**
func TestPropertyMalformedBodiesRejected(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		body := malformedBodyGen().Draw(rt, "body")
		ctrl := controllers.NewSkillsController(malformedBodyFailingService{t: rt})

		handlers := map[string]struct {
			method string
			fn     http.HandlerFunc
		}{
			"create": {http.MethodPost, ctrl.Create},
			"update": {http.MethodPut, ctrl.Update},
		}
		for name, h := range handlers {
			req := httptest.NewRequest(h.method, "/api/skills/1", strings.NewReader(string(body)))
			req.SetPathValue("id", "1")
			rec := httptest.NewRecorder()
			h.fn(rec, req)

			if rec.Code != http.StatusBadRequest {
				rt.Fatalf("%s: body %q: status = %d, want 400", name, body, rec.Code)
			}
			var env struct {
				Success bool `json:"success"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
				rt.Fatalf("%s: response is not JSON: %v", name, err)
			}
			if env.Success {
				rt.Fatalf("%s: body %q: success = true, want false", name, body)
			}
		}
	})
}
