package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

// ctrlUnitStub is a configurable service stub that records which method ran.
type ctrlUnitStub struct {
	called string
	views  []services.SkillView
}

func (s *ctrlUnitStub) Create(_ context.Context, name string, p *int64) (services.SkillView, error) {
	s.called = "Create"
	return services.SkillView{ID: 1, Name: name, ParentID: p, CreatedAt: time.Unix(0, 0), UpdatedAt: time.Unix(0, 0)}, nil
}
func (s *ctrlUnitStub) Get(context.Context, int64) (services.SkillView, error) {
	s.called = "Get"
	return services.SkillView{}, nil
}
func (s *ctrlUnitStub) ListRoots(context.Context) ([]services.SkillView, error) {
	s.called = "ListRoots"
	return s.views, nil
}
func (s *ctrlUnitStub) ListAll(context.Context) ([]services.SkillView, error) {
	s.called = "ListAll"
	return s.views, nil
}
func (s *ctrlUnitStub) ListChildren(context.Context, int64) ([]services.SkillView, error) {
	s.called = "ListChildren"
	return s.views, nil
}
func (s *ctrlUnitStub) Update(context.Context, int64, string, *int64) (services.SkillView, error) {
	s.called = "Update"
	return services.SkillView{}, nil
}
func (s *ctrlUnitStub) Delete(context.Context, int64) error {
	s.called = "Delete"
	return nil
}

// ctrlUnitFatalStub fails the test on any service call.
type ctrlUnitFatalStub struct {
	ctrlUnitStub
	t *testing.T
}

func (s *ctrlUnitFatalStub) Create(context.Context, string, *int64) (services.SkillView, error) {
	s.t.Fatal("service.Create must not be called")
	return services.SkillView{}, nil
}
func (s *ctrlUnitFatalStub) Update(context.Context, int64, string, *int64) (services.SkillView, error) {
	s.t.Fatal("service.Update must not be called")
	return services.SkillView{}, nil
}

func ctrlUnitDo(h http.HandlerFunc, method, target, id string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	if id != "" {
		req.SetPathValue("id", id)
	}
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

// ctrlUnitPaddedBody builds a valid JSON body of exactly size bytes.
func ctrlUnitPaddedBody(size int) []byte {
	base := `{"name":"a"}`
	return []byte(base + strings.Repeat(" ", size-len(base)))
}

func ctrlUnitEnvelope(t *testing.T, rec *httptest.ResponseRecorder) map[string]json.RawMessage {
	t.Helper()
	var env map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid envelope %q: %v", rec.Body.String(), err)
	}
	return env
}

func TestCtrlUnit_BodyLimit(t *testing.T) {
	const limit = 1 << 20
	for _, tc := range []struct {
		name string
		size int
		want int
	}{
		{"exactly 1 MiB accepted", limit, http.StatusCreated},
		{"1 MiB plus one byte rejected", limit + 1, http.StatusRequestEntityTooLarge},
	} {
		for _, op := range []string{"create", "update"} {
			t.Run(tc.name+"/"+op, func(t *testing.T) {
				c := controllers.NewSkillsController(&ctrlUnitStub{})
				var rec *httptest.ResponseRecorder
				if op == "create" {
					rec = ctrlUnitDo(c.Create, http.MethodPost, "/api/skills", "", ctrlUnitPaddedBody(tc.size))
				} else {
					rec = ctrlUnitDo(c.Update, http.MethodPut, "/api/skills/1", "1", ctrlUnitPaddedBody(tc.size))
					if tc.want == http.StatusCreated {
						tc.want = http.StatusOK
					}
				}
				if rec.Code != tc.want {
					t.Fatalf("status = %d, want %d; body=%.200s", rec.Code, tc.want, rec.Body.String())
				}
			})
		}
	}
}

func TestCtrlUnit_ValidationFailureSkipsService(t *testing.T) {
	c := controllers.NewSkillsController(&ctrlUnitFatalStub{t: t})
	bodies := map[string]struct {
		body []byte
		want int
	}{
		"malformed":      {[]byte(`{"name":`), http.StatusBadRequest},
		"unknown field":  {[]byte(`{"name":"a","x":1}`), http.StatusBadRequest},
		"missing name":   {[]byte(`{}`), http.StatusUnprocessableEntity},
		"blank name":     {[]byte(`{"name":"   "}`), http.StatusUnprocessableEntity},
		"bad parent":     {[]byte(`{"name":"a","parent_id":0}`), http.StatusUnprocessableEntity},
		"too large body": {ctrlUnitPaddedBody(1<<20 + 1), http.StatusRequestEntityTooLarge},
	}
	for name, tc := range bodies {
		t.Run(name, func(t *testing.T) {
			if rec := ctrlUnitDo(c.Create, http.MethodPost, "/api/skills", "", tc.body); rec.Code != tc.want {
				t.Fatalf("create status = %d, want %d", rec.Code, tc.want)
			}
			if rec := ctrlUnitDo(c.Update, http.MethodPut, "/api/skills/1", "1", tc.body); rec.Code != tc.want {
				t.Fatalf("update status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestCtrlUnit_CreateReturns201(t *testing.T) {
	stub := &ctrlUnitStub{}
	c := controllers.NewSkillsController(stub)
	rec := ctrlUnitDo(c.Create, http.MethodPost, "/api/skills", "", []byte(`{"name":"  Go  ","parent_id":7}`))
	if rec.Code != http.StatusCreated || stub.called != "Create" {
		t.Fatalf("status=%d called=%q", rec.Code, stub.called)
	}
	var data struct {
		Name     string `json:"name"`
		ParentID *int64 `json:"parent_id"`
	}
	if err := json.Unmarshal(ctrlUnitEnvelope(t, rec)["data"], &data); err != nil {
		t.Fatal(err)
	}
	if data.Name != "Go" || data.ParentID == nil || *data.ParentID != 7 {
		t.Fatalf("unexpected data: %+v", data)
	}
}

func TestCtrlUnit_ListDispatch(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  string
	}{
		{"", "ListRoots"},
		{"?all=false", "ListRoots"},
		{"?all=true", "ListAll"},
	} {
		t.Run("query"+tc.query, func(t *testing.T) {
			stub := &ctrlUnitStub{}
			c := controllers.NewSkillsController(stub)
			rec := ctrlUnitDo(c.List, http.MethodGet, "/api/skills"+tc.query, "", nil)
			if rec.Code != http.StatusOK || stub.called != tc.want {
				t.Fatalf("status=%d called=%q, want %q", rec.Code, stub.called, tc.want)
			}
		})
	}
}

func TestCtrlUnit_EmptyListsSerializeAsArray(t *testing.T) {
	cases := map[string]func(c *controllers.SkillsController) *httptest.ResponseRecorder{
		"roots": func(c *controllers.SkillsController) *httptest.ResponseRecorder {
			return ctrlUnitDo(c.List, http.MethodGet, "/api/skills", "", nil)
		},
		"all": func(c *controllers.SkillsController) *httptest.ResponseRecorder {
			return ctrlUnitDo(c.List, http.MethodGet, "/api/skills?all=true", "", nil)
		},
		"children": func(c *controllers.SkillsController) *httptest.ResponseRecorder {
			return ctrlUnitDo(c.ListChildren, http.MethodGet, "/api/skills/1/children", "1", nil)
		},
	}
	for name, do := range cases {
		t.Run(name, func(t *testing.T) {
			// nil views: must still serialize as [] rather than null.
			rec := do(controllers.NewSkillsController(&ctrlUnitStub{views: nil}))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d", rec.Code)
			}
			if got := string(ctrlUnitEnvelope(t, rec)["data"]); got != "[]" {
				t.Fatalf("data = %s, want []", got)
			}
		})
	}
}

func TestCtrlUnit_DeleteReturnsNullData(t *testing.T) {
	stub := &ctrlUnitStub{}
	c := controllers.NewSkillsController(stub)
	rec := ctrlUnitDo(c.Delete, http.MethodDelete, "/api/skills/3", "3", nil)
	if rec.Code != http.StatusOK || stub.called != "Delete" {
		t.Fatalf("status=%d called=%q", rec.Code, stub.called)
	}
	env := ctrlUnitEnvelope(t, rec)
	data, ok := env["data"]
	if !ok || string(data) != "null" {
		t.Fatalf("data = %q (present=%v), want null", data, ok)
	}
}
