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

// invalidNameFailingServicer fails the test if any service method is called.
type invalidNameFailingServicer struct {
	t *rapid.T
}

func (s invalidNameFailingServicer) fail(method string) {
	s.t.Fatalf("service.%s must not be called for an invalid name", method)
}

func (s invalidNameFailingServicer) Create(context.Context, string, *int64) (services.SkillView, error) {
	s.fail("Create")
	return services.SkillView{}, nil
}
func (s invalidNameFailingServicer) Get(context.Context, int64) (services.SkillView, error) {
	s.fail("Get")
	return services.SkillView{}, nil
}
func (s invalidNameFailingServicer) ListRoots(context.Context) ([]services.SkillView, error) {
	s.fail("ListRoots")
	return nil, nil
}
func (s invalidNameFailingServicer) ListAll(context.Context) ([]services.SkillView, error) {
	s.fail("ListAll")
	return nil, nil
}
func (s invalidNameFailingServicer) ListChildren(context.Context, int64) ([]services.SkillView, error) {
	s.fail("ListChildren")
	return nil, nil
}
func (s invalidNameFailingServicer) Update(context.Context, int64, string, *int64) (services.SkillView, error) {
	s.fail("Update")
	return services.SkillView{}, nil
}
func (s invalidNameFailingServicer) Delete(context.Context, int64) error {
	s.fail("Delete")
	return nil
}

// invalidNameWhitespace holds characters removed by strings.TrimSpace.
var invalidNameWhitespace = []rune{' ', '\t', '\n', '\r', '\v', '\f', 0x85, 0xA0, 0x2003, 0x3000}

func invalidNameWhitespaceGen(minLen, maxLen int) *rapid.Generator[string] {
	return rapid.Map(
		rapid.SliceOfN(rapid.SampledFrom(invalidNameWhitespace), minLen, maxLen),
		func(rs []rune) string { return string(rs) },
	)
}

// invalidNameBodyGen produces a JSON object body whose name is invalid.
func invalidNameBodyGen() *rapid.Generator[[]byte] {
	return rapid.Custom(func(t *rapid.T) []byte {
		obj := map[string]any{}
		switch rapid.IntRange(0, 3).Draw(t, "kind") {
		case 0: // absent
		case 1: // non-string
			obj["name"] = rapid.OneOf(
				rapid.Just[any](nil),
				rapid.Map(rapid.Int64(), func(v int64) any { return v }),
				rapid.Map(rapid.Float64Range(-1e6, 1e6), func(v float64) any { return v }),
				rapid.Map(rapid.Bool(), func(v bool) any { return v }),
				rapid.Just[any]([]any{"a"}),
				rapid.Just[any](map[string]any{"k": "v"}),
			).Draw(t, "nonString")
		case 2: // empty or all-whitespace
			obj["name"] = invalidNameWhitespaceGen(0, 20).Draw(t, "blank")
		case 3: // >255 chars after trimming
			core := rapid.StringOfN(rapid.Rune(), 256, 400, -1)
			body := rapid.Map(core, func(s string) string {
				// Ensure no edge whitespace shrinks the trimmed length below 256.
				return strings.Map(func(r rune) rune {
					if strings.TrimSpace(string(r)) == "" {
						return 'x'
					}
					return r
				}, s)
			}).Draw(t, "long")
			obj["name"] = invalidNameWhitespaceGen(0, 5).Draw(t, "pre") + body +
				invalidNameWhitespaceGen(0, 5).Draw(t, "post")
		}
		if rapid.Bool().Draw(t, "withParent") {
			obj["parent_id"] = rapid.Int64Min(1).Draw(t, "parent")
		}
		b, err := json.Marshal(obj)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		return b
	})
}

// Feature: skills-routes, Property 13: Invalid names are rejected with 422
// **Validates: Requirements 7.4**
func TestProperty13_InvalidNamesAreRejectedWith422(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		body := invalidNameBodyGen().Draw(t, "body")
		controller := controllers.NewSkillsController(invalidNameFailingServicer{t: t})

		for _, op := range []string{"create", "update"} {
			var req *http.Request
			rec := httptest.NewRecorder()
			if op == "create" {
				req = httptest.NewRequest(http.MethodPost, "/api/skills", strings.NewReader(string(body)))
				controller.Create(rec, req)
			} else {
				id := rapid.Int64Min(1).Draw(t, "id")
				req = httptest.NewRequest(http.MethodPut, "/api/skills/"+strconv.FormatInt(id, 10), strings.NewReader(string(body)))
				req.SetPathValue("id", strconv.FormatInt(id, 10))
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
			if !strings.Contains(env.Message, "name") {
				t.Fatalf("%s: message %q does not mention name", op, env.Message)
			}
		}
	})
}
