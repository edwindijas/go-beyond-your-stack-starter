package userskills_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	userskills "github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
)

// HTTP-level tests for every user_skills route, backed by the in-memory
// repository. Requirements 4-8.

const (
	httpBase  = "/api/v1/users/me/skills"
	ownerA    = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	ownerB    = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	missingID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
)

// usersVerifier maps the tokens "tokA" and "tokB" to two different users.
type usersVerifier struct{}

func (usersVerifier) VerifyAccessToken(token string) (string, error) {
	switch token {
	case "tokA":
		return ownerA, nil
	case "tokB":
		return ownerB, nil
	}
	return "", http.ErrNoCookie
}

type httpEnv struct {
	repo *fakerepo.Repo
	mux  *http.ServeMux
}

func newHTTPEnv(t *testing.T) *httpEnv {
	t.Helper()
	repo := fakerepo.New()
	repo.RegisterSkill(1, "Go")
	repo.RegisterSkill(2, "SQL")
	mux := http.NewServeMux()
	userskills.RegisterRepository(repo, usersVerifier{})(mux)
	return &httpEnv{repo: repo, mux: mux}
}

func (e *httpEnv) call(method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}

type itemBody struct {
	ID         string `json:"id"`
	SkillLevel string `json:"skill_level"`
	Locked     bool   `json:"locked"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
	Skill      struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"skill"`
}

type envelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func decodeEnv(t *testing.T, rec *httptest.ResponseRecorder) envelope {
	t.Helper()
	var env envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("response is not an envelope: %v: %s", err, rec.Body)
	}
	return env
}

func decodeItem(t *testing.T, rec *httptest.ResponseRecorder) itemBody {
	t.Helper()
	var it itemBody
	if err := json.Unmarshal(decodeEnv(t, rec).Data, &it); err != nil {
		t.Fatalf("decode item: %v: %s", err, rec.Body)
	}
	return it
}

func (e *httpEnv) create(t *testing.T, token, body string) itemBody {
	t.Helper()
	rec := e.call(http.MethodPost, httpBase, body, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	return decodeItem(t, rec)
}

func TestHTTP_Create(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1,"skill_level":"advanced"}`)
	if it.Skill.ID != 1 || it.Skill.Name != "Go" || it.SkillLevel != "advanced" || it.Locked ||
		it.CreatedAt == "" || it.UpdatedAt == "" {
		t.Fatalf("unexpected item: %+v", it)
	}
	// Omitted level defaults to basic.
	if got := e.create(t, "tokA", `{"skill_id":2}`); got.SkillLevel != "basic" || got.Locked {
		t.Fatalf("default level: %+v", got)
	}
}

func TestHTTP_CreateRejections(t *testing.T) {
	e := newHTTPEnv(t)
	e.create(t, "tokA", `{"skill_id":1,"skill_level":"basic"}`)
	cases := []struct {
		name, body string
		want       int
	}{
		{"body user_id", `{"user_id":"` + ownerB + `","skill_id":2}`, http.StatusUnprocessableEntity},
		{"body locked", `{"skill_id":2,"locked":true}`, http.StatusUnprocessableEntity},
		{"retired field", `{"skill_id":2,"proficiency_level":"basic"}`, http.StatusUnprocessableEntity},
		{"trailing data", `{"skill_id":2} {}`, http.StatusBadRequest},
		{"malformed", `{`, http.StatusBadRequest},
		{"empty body", ``, http.StatusBadRequest},
		{"wrong type", `{"skill_id":"x"}`, http.StatusUnprocessableEntity},
		{"missing skill_id", `{"skill_level":"basic"}`, http.StatusUnprocessableEntity},
		{"zero skill_id", `{"skill_id":0}`, http.StatusUnprocessableEntity},
		{"negative skill_id", `{"skill_id":-1}`, http.StatusUnprocessableEntity},
		{"bad level", `{"skill_id":2,"skill_level":"wizard"}`, http.StatusUnprocessableEntity},
		{"old level", `{"skill_id":2,"skill_level":"expert"}`, http.StatusUnprocessableEntity},
		{"unknown skill", `{"skill_id":99}`, http.StatusNotFound},
		{"duplicate", `{"skill_id":1,"skill_level":"advanced"}`, http.StatusConflict},
		{"too large", `{"skill_level":"` + strings.Repeat("a", 1<<20) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, c := range cases {
		rec := e.call(http.MethodPost, httpBase, c.body, "tokA")
		if rec.Code != c.want {
			t.Errorf("%s: got %d want %d (%.200s)", c.name, rec.Code, c.want, rec.Body)
			continue
		}
		if env := decodeEnv(t, rec); env.Success || env.Message == "" {
			t.Errorf("%s: bad error envelope: %.200s", c.name, rec.Body)
		}
	}
	// Rejections created nothing and the 409 changed nothing.
	rec := e.call(http.MethodGet, httpBase, "", "tokA")
	var list []itemBody
	if err := json.Unmarshal(decodeEnv(t, rec).Data, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].SkillLevel != "basic" {
		t.Fatalf("unexpected list after rejections: %+v", list)
	}
}

func TestHTTP_List(t *testing.T) {
	e := newHTTPEnv(t)
	rec := e.call(http.MethodGet, httpBase, "", "tokA")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":[]`) {
		t.Fatalf("empty list: %d %s", rec.Code, rec.Body)
	}
	e.create(t, "tokA", `{"skill_id":2}`)
	e.create(t, "tokA", `{"skill_id":1,"skill_level":"advanced"}`)
	e.create(t, "tokB", `{"skill_id":1}`)
	rec = e.call(http.MethodGet, httpBase, "", "tokA")
	var list []itemBody
	if err := json.Unmarshal(decodeEnv(t, rec).Data, &list); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || len(list) != 2 || list[0].Skill.Name != "Go" || list[1].Skill.Name != "SQL" {
		t.Fatalf("list not ordered by skill name: %d %+v", rec.Code, list)
	}
	for _, retired := range []string{"proficiency_level", "years_of_experience", "user_id"} {
		if strings.Contains(rec.Body.String(), retired) {
			t.Errorf("response contains retired field %q", retired)
		}
	}
}

func TestHTTP_Get(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1,"skill_level":"intermediate"}`)
	rec := e.call(http.MethodGet, httpBase+"/"+it.ID, "", "tokA")
	if got := decodeItem(t, rec); rec.Code != http.StatusOK || got.ID != it.ID || got.Skill.Name != "Go" {
		t.Fatalf("get: %d %s", rec.Code, rec.Body)
	}
	// Cross-user and missing ids give the same 404 message.
	other := e.call(http.MethodGet, httpBase+"/"+it.ID, "", "tokB")
	missing := e.call(http.MethodGet, httpBase+"/"+missingID, "", "tokA")
	if other.Code != http.StatusNotFound || missing.Code != http.StatusNotFound {
		t.Fatalf("got %d and %d, want 404", other.Code, missing.Code)
	}
	if decodeEnv(t, other).Message != decodeEnv(t, missing).Message {
		t.Errorf("404 messages differ")
	}
	if rec := e.call(http.MethodGet, httpBase+"/not-a-uuid", "", "tokA"); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("bad id: got %d, want 422", rec.Code)
	}
}

func TestHTTP_Available(t *testing.T) {
	e := newHTTPEnv(t)
	type avail struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		Type string `json:"type"`
	}
	read := func(token string) []avail {
		t.Helper()
		rec := e.call(http.MethodGet, httpBase+"/available", "", token)
		if rec.Code != http.StatusOK {
			t.Fatalf("available: %d %s", rec.Code, rec.Body)
		}
		var list []avail
		if err := json.Unmarshal(decodeEnv(t, rec).Data, &list); err != nil {
			t.Fatal(err)
		}
		return list
	}
	if got := read("tokA"); len(got) != 2 || got[0].Name != "Go" || got[1].Name != "SQL" {
		t.Fatalf("before add: %+v", got)
	}
	e.create(t, "tokA", `{"skill_id":1}`)
	if got := read("tokA"); len(got) != 1 || got[0].ID != 2 {
		t.Fatalf("after add: %+v", got)
	}
	if got := read("tokB"); len(got) != 2 {
		t.Fatalf("other user affected: %+v", got)
	}
	// With every skill held the list is an empty array, not null.
	e.create(t, "tokA", `{"skill_id":2}`)
	rec := e.call(http.MethodGet, httpBase+"/available", "", "tokA")
	if !strings.Contains(rec.Body.String(), `"data":[]`) {
		t.Errorf("empty available: %s", rec.Body)
	}
	if rec := e.call(http.MethodGet, httpBase+"/available", "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("no token: %d", rec.Code)
	}
	rec = e.call(http.MethodPost, httpBase+"/available", "", "tokA")
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") == "" {
		t.Errorf("POST available: %d Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestHTTP_Update(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1}`)
	item := httpBase + "/" + it.ID
	rec := e.call(http.MethodPut, item, `{"skill_level":"advanced"}`, "tokA")
	got := decodeItem(t, rec)
	if rec.Code != http.StatusOK || got.SkillLevel != "advanced" || got.Skill.ID != 1 || got.ID != it.ID || got.Locked {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}
	if got.CreatedAt != it.CreatedAt {
		t.Errorf("created_at changed: %s -> %s", it.CreatedAt, got.CreatedAt)
	}
}

func TestHTTP_UpdateRejections(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1}`)
	item := httpBase + "/" + it.ID
	locked, err := e.repo.SeedLocked(ownerA, 2, "advanced")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, path, body, token string
		want                    int
	}{
		{"body user_id", item, `{"user_id":"` + ownerB + `","skill_level":"advanced"}`, "tokA", http.StatusUnprocessableEntity},
		{"body skill_id", item, `{"skill_id":2,"skill_level":"advanced"}`, "tokA", http.StatusUnprocessableEntity},
		{"body locked", item, `{"locked":false,"skill_level":"advanced"}`, "tokA", http.StatusUnprocessableEntity},
		{"retired field", item, `{"skill_level":"advanced","years_of_experience":2}`, "tokA", http.StatusUnprocessableEntity},
		{"malformed", item, `{`, "tokA", http.StatusBadRequest},
		{"bad level", item, `{"skill_level":"wizard"}`, "tokA", http.StatusUnprocessableEntity},
		{"missing level", item, `{}`, "tokA", http.StatusUnprocessableEntity},
		{"bad id", httpBase + "/not-a-uuid", `{"skill_level":"advanced"}`, "tokA", http.StatusUnprocessableEntity},
		{"too large", item, `{"skill_level":"` + strings.Repeat("a", 1<<20) + `"}`, "tokA", http.StatusRequestEntityTooLarge},
		{"cross user", item, `{"skill_level":"advanced"}`, "tokB", http.StatusNotFound},
		{"missing", httpBase + "/" + missingID, `{"skill_level":"advanced"}`, "tokA", http.StatusNotFound},
		{"locked", httpBase + "/" + locked.ID, `{"skill_level":"basic"}`, "tokA", http.StatusConflict},
		{"no token", item, `{"skill_level":"advanced"}`, "", http.StatusUnauthorized},
		{"bad token", item, `{"skill_level":"advanced"}`, "nope", http.StatusUnauthorized},
	}
	for _, c := range cases {
		if rec := e.call(http.MethodPut, c.path, c.body, c.token); rec.Code != c.want {
			t.Errorf("%s: got %d want %d (%.200s)", c.name, rec.Code, c.want, rec.Body)
		}
	}
	// No rejected request modified either row.
	got := decodeItem(t, e.call(http.MethodGet, item, "", "tokA"))
	if got.SkillLevel != "basic" || got.UpdatedAt != it.UpdatedAt {
		t.Fatalf("row modified by rejected requests: %+v", got)
	}
	got = decodeItem(t, e.call(http.MethodGet, httpBase+"/"+locked.ID, "", "tokA"))
	if got.SkillLevel != "advanced" || !got.Locked {
		t.Fatalf("locked row modified: %+v", got)
	}
}

func TestHTTP_Delete(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1}`)
	item := httpBase + "/" + it.ID
	if rec := e.call(http.MethodDelete, item, "", "tokB"); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-user delete: %d %s", rec.Code, rec.Body)
	}
	if rec := e.call(http.MethodGet, item, "", "tokA"); rec.Code != http.StatusOK {
		t.Fatalf("row gone after cross-user delete: %d", rec.Code)
	}
	if rec := e.call(http.MethodDelete, item, "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("no token: %d", rec.Code)
	}
	if rec := e.call(http.MethodDelete, httpBase+"/not-a-uuid", "", "tokA"); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("bad id: got %d, want 422", rec.Code)
	}
	rec := e.call(http.MethodDelete, item, "", "tokA")
	if rec.Code != http.StatusOK || !decodeEnv(t, rec).Success {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if rec := e.call(http.MethodDelete, item, "", "tokA"); rec.Code != http.StatusNotFound {
		t.Errorf("second delete: %d", rec.Code)
	}
	e.create(t, "tokA", `{"skill_id":1}`)
}

func TestHTTP_DeleteLocked(t *testing.T) {
	e := newHTTPEnv(t)
	row, err := e.repo.SeedLocked(ownerA, 1, "advanced")
	if err != nil {
		t.Fatal(err)
	}
	item := httpBase + "/" + row.ID
	rec := e.call(http.MethodDelete, item, "", "tokA")
	if rec.Code != http.StatusConflict || !strings.Contains(strings.ToLower(decodeEnv(t, rec).Message), "locked") {
		t.Fatalf("delete locked: %d %s", rec.Code, rec.Body)
	}
	if got := decodeItem(t, e.call(http.MethodGet, item, "", "tokA")); !got.Locked || got.SkillLevel != "advanced" {
		t.Fatalf("locked row changed: %+v", got)
	}
}

func TestHTTP_AuthRequiredOnEveryRoute(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1}`)
	item := httpBase + "/" + it.ID
	routes := []struct{ method, path, body string }{
		{http.MethodGet, httpBase, ""},
		{http.MethodPost, httpBase, `{"skill_id":2}`},
		{http.MethodGet, httpBase + "/available", ""},
		{http.MethodGet, item, ""},
		{http.MethodPut, item, `{"skill_level":"advanced"}`},
		{http.MethodDelete, item, ""},
	}
	for _, r := range routes {
		for _, token := range []string{"", "nope"} {
			rec := e.call(r.method, r.path, r.body, token)
			if rec.Code != http.StatusUnauthorized || decodeEnv(t, rec).Success {
				t.Errorf("%s %s token=%q: %d %s", r.method, r.path, token, rec.Code, rec.Body)
			}
		}
	}
}

func TestHTTP_InternalErrorsAreHidden(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1}`)
	e.repo.SetError(errors.New("secret pgx detail: relation user_skills"))
	routes := []struct{ method, path, body string }{
		{http.MethodGet, httpBase, ""},
		{http.MethodPost, httpBase, `{"skill_id":2}`},
		{http.MethodGet, httpBase + "/available", ""},
		{http.MethodGet, httpBase + "/" + it.ID, ""},
		{http.MethodPut, httpBase + "/" + it.ID, `{"skill_level":"advanced"}`},
		{http.MethodDelete, httpBase + "/" + it.ID, ""},
	}
	for _, r := range routes {
		rec := e.call(r.method, r.path, r.body, "tokA")
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s %s: got %d, want 500", r.method, r.path, rec.Code)
			continue
		}
		if strings.Contains(rec.Body.String(), "secret") || strings.Contains(rec.Body.String(), "pgx") {
			t.Errorf("%s %s leaked internals: %s", r.method, r.path, rec.Body)
		}
	}
}

func TestHTTP_Methods(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1}`)
	item := httpBase + "/" + it.ID
	methodCases := []struct {
		path, method, allow string
	}{
		{httpBase, http.MethodPut, "GET, POST"},
		{httpBase, http.MethodDelete, "GET, POST"},
		{item, http.MethodPost, "GET, PUT, DELETE"},
		{item, http.MethodPatch, "GET, PUT, DELETE"},
	}
	for _, c := range methodCases {
		rec := e.call(c.method, c.path, "", "tokA")
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != c.allow {
			t.Errorf("%s %s: %d Allow=%q", c.method, c.path, rec.Code, rec.Header().Get("Allow"))
		}
		if env := decodeEnv(t, rec); env.Success {
			t.Errorf("%s %s: 405 envelope marked success", c.method, c.path)
		}
	}
}
