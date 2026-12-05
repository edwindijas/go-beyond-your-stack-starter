package tests

import (
	"context"
	"encoding/json"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
	"pgregory.net/rapid"
)

// unknownFieldsFailingService fails the test if any service method is called.
type unknownFieldsFailingService struct {
	t *rapid.T
}

func (s unknownFieldsFailingService) Create(context.Context, string, *int64) (services.SkillView, error) {
	s.t.Fatalf("service.Create must not be called for a body with unknown fields")
	return services.SkillView{}, nil
}

func (s unknownFieldsFailingService) Get(context.Context, int64) (services.SkillView, error) {
	s.t.Fatalf("service.Get must not be called")
	return services.SkillView{}, nil
}

func (s unknownFieldsFailingService) ListRoots(context.Context) ([]services.SkillView, error) {
	s.t.Fatalf("service.ListRoots must not be called")
	return nil, nil
}

func (s unknownFieldsFailingService) ListAll(context.Context) ([]services.SkillView, error) {
	s.t.Fatalf("service.ListAll must not be called")
	return nil, nil
}

func (s unknownFieldsFailingService) ListChildren(context.Context, int64) ([]services.SkillView, error) {
	s.t.Fatalf("service.ListChildren must not be called")
	return nil, nil
}

func (s unknownFieldsFailingService) Update(context.Context, int64, string, *int64) (services.SkillView, error) {
	s.t.Fatalf("service.Update must not be called for a body with unknown fields")
	return services.SkillView{}, nil
}

func (s unknownFieldsFailingService) Delete(context.Context, int64) error {
	s.t.Fatalf("service.Delete must not be called")
	return nil
}

// unknownFieldsJSONScalar draws an arbitrary JSON scalar.
func unknownFieldsJSONScalar() *rapid.Generator[any] {
	return rapid.OneOf(
		rapid.Just[any](nil),
		rapid.Map(rapid.Bool(), func(b bool) any { return b }),
		rapid.Map(rapid.Int64(), func(n int64) any { return n }),
		rapid.Map(rapid.Float64(), func(f float64) any { return f }),
		rapid.Map(rapid.String(), func(s string) any { return s }),
	)
}

// unknownFieldsJSONValue draws an arbitrary JSON value (scalar, array or object).
func unknownFieldsJSONValue() *rapid.Generator[any] {
	return rapid.OneOf(
		unknownFieldsJSONScalar(),
		rapid.Map(rapid.SliceOfN(unknownFieldsJSONScalar(), 0, 4), func(s []any) any {
			if s == nil {
				return []any{}
			}
			return s
		}),
		rapid.Map(rapid.MapOfN(rapid.String(), unknownFieldsJSONScalar(), 0, 4), func(m map[string]any) any { return m }),
	)
}

// unknownFieldsExtraKey draws a key that is not name or parent_id. Keys equal
// to them under case folding are excluded because encoding/json matches
// field names case-insensitively.
func unknownFieldsExtraKey() *rapid.Generator[string] {
	return rapid.String().Filter(func(k string) bool {
		return !strings.EqualFold(k, "name") && !strings.EqualFold(k, "parent_id")
	})
}

func unknownFieldsAssertRejected(t *rapid.T, rec *httptest.ResponseRecorder) {
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body: %s", rec.Code, rec.Body.String())
	}
	var env struct {
		Success *bool `json:"success"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("response is not JSON: %v; body: %s", err, rec.Body.String())
	}
	if env.Success == nil || *env.Success {
		t.Fatalf("success = %v, want false; body: %s", env.Success, rec.Body.String())
	}
}

// Feature: skills-routes, Property 12: Unknown fields are rejected
// **Validates: Requirements 7.3**
func TestProperty12_UnknownFieldsAreRejected(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		body := map[string]any{
			"name": strings.TrimSpace(rapid.StringMatching(`[A-Za-z0-9]{1,50}`).Draw(t, "name")),
		}
		if rapid.Bool().Draw(t, "hasParent") {
			body["parent_id"] = rapid.Int64Min(1).Draw(t, "parent")
		}
		body[unknownFieldsExtraKey().Draw(t, "extraKey")] = unknownFieldsJSONValue().Draw(t, "extraValue")

		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}

		controller := controllers.NewSkillsController(unknownFieldsFailingService{t: t})

		createReq := httptest.NewRequest(http.MethodPost, "/api/skills", strings.NewReader(string(raw)))
		createRec := httptest.NewRecorder()
		controller.Create(createRec, createReq)
		unknownFieldsAssertRejected(t, createRec)

		updateReq := httptest.NewRequest(http.MethodPut, "/api/skills/1", strings.NewReader(string(raw)))
		updateReq.SetPathValue("id", "1")
		updateRec := httptest.NewRecorder()
		controller.Update(updateRec, updateReq)
		unknownFieldsAssertRejected(t, updateRec)
	})
}
