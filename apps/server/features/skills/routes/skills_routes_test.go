package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

// skillsUnitStubService records which service method each request reached.
type skillsUnitStubService struct {
	mu    sync.Mutex
	calls []string
}

var _ controllers.SkillsServicer = (*skillsUnitStubService)(nil)

func (s *skillsUnitStubService) record(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, name)
}

func (s *skillsUnitStubService) Create(_ context.Context, name string, _ *int64) (services.SkillView, error) {
	s.record("Create")
	return services.SkillView{ID: 1, Name: name}, nil
}

func (s *skillsUnitStubService) Get(_ context.Context, id int64) (services.SkillView, error) {
	s.record("Get")
	return services.SkillView{ID: id, Name: "x"}, nil
}

func (s *skillsUnitStubService) ListRoots(context.Context) ([]services.SkillView, error) {
	s.record("ListRoots")
	return nil, nil
}

func (s *skillsUnitStubService) ListAll(context.Context) ([]services.SkillView, error) {
	s.record("ListAll")
	return nil, nil
}

func (s *skillsUnitStubService) ListChildren(context.Context, int64) ([]services.SkillView, error) {
	s.record("ListChildren")
	return nil, nil
}

func (s *skillsUnitStubService) Update(_ context.Context, id int64, name string, _ *int64) (services.SkillView, error) {
	s.record("Update")
	return services.SkillView{ID: id, Name: name}, nil
}

func (s *skillsUnitStubService) Delete(context.Context, int64) error {
	s.record("Delete")
	return nil
}

type skillsUnitCase struct {
	method string
	path   string
	body   string
	want   string
	status int
}

var skillsUnitCases = []skillsUnitCase{
	{http.MethodGet, "/api/skills", "", "ListRoots", http.StatusOK},
	{http.MethodPost, "/api/skills", `{"name":"Go"}`, "Create", http.StatusCreated},
	{http.MethodGet, "/api/skills/1", "", "Get", http.StatusOK},
	{http.MethodPut, "/api/skills/1", `{"name":"Go"}`, "Update", http.StatusOK},
	{http.MethodDelete, "/api/skills/1", "", "Delete", http.StatusOK},
	{http.MethodGet, "/api/skills/1/children", "", "ListChildren", http.StatusOK},
}

func skillsUnitServe(mux http.Handler, c skillsUnitCase) *httptest.ResponseRecorder {
	req := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestSkillsRoutesReachController(t *testing.T) {
	for _, c := range skillsUnitCases {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			stub := &skillsUnitStubService{}
			mux := http.NewServeMux()
			Register(mux, controllers.NewSkillsController(stub))

			rec := skillsUnitServe(mux, c)

			if rec.Code != c.status {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, c.status, rec.Body.String())
			}
			if len(stub.calls) != 1 || stub.calls[0] != c.want {
				t.Fatalf("service calls = %v, want [%s]", stub.calls, c.want)
			}
		})
	}
}

func TestSkillsRoutesContentType(t *testing.T) {
	const want = "application/json; charset=utf-8"
	for _, c := range skillsUnitCases {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			mux := http.NewServeMux()
			Register(mux, controllers.NewSkillsController(&skillsUnitStubService{}))

			rec := skillsUnitServe(mux, c)

			if got := rec.Header().Get("Content-Type"); got != want {
				t.Fatalf("Content-Type = %q, want %q", got, want)
			}
		})
	}
}

func TestSkillsRoutesMiddlewareWrapsHandler(t *testing.T) {
	var order []string
	mk := func(name string) middleware.Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				w.Header().Add("X-Order", name)
				next.ServeHTTP(w, r)
			})
		}
	}

	for _, c := range skillsUnitCases {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			order = nil
			stub := &skillsUnitStubService{}
			mux := http.NewServeMux()
			Register(mux, controllers.NewSkillsController(stub), mk("first"), mk("second"))

			rec := skillsUnitServe(mux, c)

			if got := strings.Join(order, ","); got != "first,second" {
				t.Fatalf("middleware order = %q, want first,second", got)
			}
			if got := rec.Header().Values("X-Order"); len(got) != 2 {
				t.Fatalf("X-Order = %v, want two values", got)
			}
			if len(stub.calls) != 1 || stub.calls[0] != c.want {
				t.Fatalf("service calls = %v, want [%s]", stub.calls, c.want)
			}
		})
	}
}

func TestSkillsRoutesMiddlewareCanShortCircuit(t *testing.T) {
	block := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTeapot)
		})
	}
	stub := &skillsUnitStubService{}
	mux := http.NewServeMux()
	Register(mux, controllers.NewSkillsController(stub), block)

	rec := skillsUnitServe(mux, skillsUnitCases[0])

	if rec.Code != http.StatusTeapot {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusTeapot)
	}
	if len(stub.calls) != 0 {
		t.Fatalf("controller reached despite short-circuit: %v", stub.calls)
	}
}
