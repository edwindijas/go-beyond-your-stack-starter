package routes_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

// methodPropFailService fails the test if any service method is called.
type methodPropFailService struct{ t *testing.T }

func (s methodPropFailService) fail() {
	s.t.Helper()
	s.t.Fatal("service must not be called for an unsupported method")
}

func (s methodPropFailService) Create(context.Context, string, *int64) (services.SkillView, error) {
	s.fail()
	return services.SkillView{}, nil
}
func (s methodPropFailService) Get(context.Context, int64) (services.SkillView, error) {
	s.fail()
	return services.SkillView{}, nil
}
func (s methodPropFailService) ListRoots(context.Context) ([]services.SkillView, error) {
	s.fail()
	return nil, nil
}
func (s methodPropFailService) ListAll(context.Context) ([]services.SkillView, error) {
	s.fail()
	return nil, nil
}
func (s methodPropFailService) ListChildren(context.Context, int64) ([]services.SkillView, error) {
	s.fail()
	return nil, nil
}
func (s methodPropFailService) Update(context.Context, int64, string, *int64) (services.SkillView, error) {
	s.fail()
	return services.SkillView{}, nil
}
func (s methodPropFailService) Delete(context.Context, int64) error {
	s.fail()
	return nil
}

type methodPropPattern struct {
	path      string // may contain %d for the id
	supported []string
}

var methodPropPatterns = []methodPropPattern{
	{"/api/skills", []string{http.MethodGet, http.MethodPost}},
	{"/api/skills/%d", []string{http.MethodGet, http.MethodPut, http.MethodDelete}},
	{"/api/skills/%d/children", []string{http.MethodGet}},
}

// Feature: skills-routes, Property 18: Unsupported methods yield a 405 envelope with the correct Allow header
//
// **Validates: Requirements 9.1**
func TestProperty18_UnsupportedMethodsYield405EnvelopeWithAllow(t *testing.T) {
	mux := http.NewServeMux()
	routes.Register(mux, controllers.NewSkillsController(methodPropFailService{t: t}))

	// RFC 7230 token characters, which httptest.NewRequest accepts.
	const tchar = "!#$%&'*+-.^_`|~0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	tokenGen := rapid.StringOfN(rapid.RuneFrom([]rune(tchar)), 1, 12, -1)
	methodGen := rapid.OneOf(
		rapid.SampledFrom([]string{
			http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch,
			http.MethodDelete, http.MethodOptions, http.MethodTrace, http.MethodConnect,
			http.MethodGet,
		}),
		tokenGen,
	)

	rapid.Check(t, func(t *rapid.T) {
		p := rapid.SampledFrom(methodPropPatterns).Draw(t, "pattern")
		method := rapid.Custom(func(t *rapid.T) string {
			return methodGen.Draw(t, "m")
		}).Filter(func(m string) bool { return !slices.Contains(p.supported, m) }).Draw(t, "method")

		path := p.path
		if strings.Contains(path, "%d") {
			id := rapid.Int64Range(1, 1<<40).Draw(t, "id")
			path = strings.Replace(path, "%d", strconv.FormatInt(id, 10), 1)
		}

		req := httptest.NewRequest(method, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s: status = %d, want 405", method, path, rec.Code)
		}

		got := strings.Split(rec.Header().Get("Allow"), ", ")
		want := slices.Clone(p.supported)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("%s %s: Allow = %q, want methods %v", method, path, rec.Header().Get("Allow"), want)
		}

		var env struct {
			Success *bool `json:"success"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("%s %s: body is not JSON: %v (%q)", method, path, err, rec.Body.String())
		}
		if env.Success == nil || *env.Success {
			t.Fatalf("%s %s: envelope success = %v, want false", method, path, env.Success)
		}
	})
}
