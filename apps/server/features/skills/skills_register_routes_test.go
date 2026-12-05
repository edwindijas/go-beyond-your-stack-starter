package skills_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
)

// regRoutesDo issues a request against h and returns the status and body.
func regRoutesDo(h http.Handler, method, path, body string) (int, []byte) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

// TestRegisterRoutesServesAllSixRoutes validates Requirements 9.2, 10.1.
func TestRegisterRoutesServesAllSixRoutes(t *testing.T) {
	mux := http.NewServeMux()
	skills.RegisterRoutes(fakerepo.New())(mux)

	// POST /api/skills
	code, body := regRoutesDo(mux, http.MethodPost, "/api/skills", `{"name":"parent"}`)
	if code != http.StatusCreated {
		t.Fatalf("POST /api/skills: got %d, body %s", code, body)
	}
	var created struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &created); err != nil || created.Data.ID < 1 {
		t.Fatalf("POST /api/skills: bad body %s (%v)", body, err)
	}
	id := regRoutesIDPath(created.Data.ID)

	steps := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/api/skills", "", http.StatusOK},
		{http.MethodGet, id, "", http.StatusOK},
		{http.MethodPut, id, `{"name":"renamed"}`, http.StatusOK},
		{http.MethodGet, id + "/children", "", http.StatusOK},
		{http.MethodDelete, id, "", http.StatusOK},
		{http.MethodGet, id, "", http.StatusNotFound},
	}
	for _, s := range steps {
		if got, b := regRoutesDo(mux, s.method, s.path, s.body); got != s.want {
			t.Errorf("%s %s: got %d, want %d, body %s", s.method, s.path, got, s.want, b)
		}
	}
}

func regRoutesIDPath(id int64) string {
	b, _ := json.Marshal(id)
	return "/api/skills/" + string(b)
}
