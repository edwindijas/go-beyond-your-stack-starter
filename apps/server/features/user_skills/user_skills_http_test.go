package userskills_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	userskills "github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
)

// HTTP-level tests for every user_skills route, backed by the in-memory
// repository. Requirements 16-19, 22.5.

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
	ID                string   `json:"id"`
	UserID            string   `json:"user_id"`
	ProficiencyLevel  string   `json:"proficiency_level"`
	YearsOfExperience *float64 `json:"years_of_experience"`
	CreatedAt         string   `json:"created_at"`
	UpdatedAt         string   `json:"updated_at"`
	Skill             struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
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

	it := e.create(t, "tokA", `{"skill_id":1,"proficiency_level":"advanced","years_of_experience":3.5}`)
	if it.UserID != ownerA || it.Skill.ID != 1 || it.Skill.Name != "Go" || it.ProficiencyLevel != "advanced" ||
		it.YearsOfExperience == nil || *it.YearsOfExperience != 3.5 || it.CreatedAt == "" || it.UpdatedAt == "" {
		t.Fatalf("unexpected item: %+v", it)
	}

	// Omitted years is stored and returned as null.
	rec := e.call(http.MethodPost, httpBase, `{"skill_id":2,"proficiency_level":"beginner"}`, "tokA")
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"years_of_experience":null`) {
		t.Fatalf("create without years: %d %s", rec.Code, rec.Body)
	}
	if got := decodeItem(t, rec); got.YearsOfExperience != nil {
		t.Fatalf("years = %v, want nil", *got.YearsOfExperience)
	}
}

func TestHTTP_CreateRejections(t *testing.T) {
	e := newHTTPEnv(t)
	e.create(t, "tokA", `{"skill_id":1,"proficiency_level":"beginner","years_of_experience":1}`)

	cases := []struct {
		name, body string
		want       int
	}{
		{"body user_id", `{"user_id":"` + ownerB + `","skill_id":2,"proficiency_level":"beginner"}`, http.StatusBadRequest},
		{"trailing data", `{"skill_id":2,"proficiency_level":"beginner"} {}`, http.StatusBadRequest},
		{"empty body", ``, http.StatusBadRequest},
		{"wrong type", `{"skill_id":"x","proficiency_level":"beginner"}`, http.StatusUnprocessableEntity},
		{"missing skill_id", `{"proficiency_level":"beginner"}`, http.StatusUnprocessableEntity},
		{"zero skill_id", `{"skill_id":0,"proficiency_level":"beginner"}`, http.StatusUnprocessableEntity},
		{"negative skill_id", `{"skill_id":-1,"proficiency_level":"beginner"}`, http.StatusUnprocessableEntity},
		{"missing level", `{"skill_id":2}`, http.StatusUnprocessableEntity},
		{"bad level", `{"skill_id":2,"proficiency_level":"wizard"}`, http.StatusUnprocessableEntity},
		{"negative years", `{"skill_id":2,"proficiency_level":"beginner","years_of_experience":-0.5}`, http.StatusUnprocessableEntity},
		{"years over 80", `{"skill_id":2,"proficiency_level":"beginner","years_of_experience":80.5}`, http.StatusUnprocessableEntity},
		{"unknown skill", `{"skill_id":99,"proficiency_level":"beginner"}`, http.StatusNotFound},
		{"duplicate", `{"skill_id":1,"proficiency_level":"expert"}`, http.StatusConflict},
		{"too large", `{"proficiency_level":"` + strings.Repeat("a", 1<<20) + `"}`, http.StatusRequestEntityTooLarge},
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

	// The existing row is unchanged by the 409 and no row was added by rejections.
	rec := e.call(http.MethodGet, httpBase, "", "tokA")
	var list []itemBody
	if err := json.Unmarshal(decodeEnv(t, rec).Data, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ProficiencyLevel != "beginner" {
		t.Fatalf("unexpected list after rejections: %+v", list)
	}
}

func TestHTTP_List(t *testing.T) {
	e := newHTTPEnv(t)

	rec := e.call(http.MethodGet, httpBase, "", "tokA")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":[]`) {
		t.Fatalf("empty list: %d %s", rec.Code, rec.Body)
	}

	e.create(t, "tokA", `{"skill_id":2,"proficiency_level":"beginner"}`)
	e.create(t, "tokA", `{"skill_id":1,"proficiency_level":"expert"}`)
	e.create(t, "tokB", `{"skill_id":1,"proficiency_level":"beginner"}`)

	rec = e.call(http.MethodGet, httpBase, "", "tokA")
	var list []itemBody
	if err := json.Unmarshal(decodeEnv(t, rec).Data, &list); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || len(list) != 2 || list[0].Skill.Name != "Go" || list[1].Skill.Name != "SQL" {
		t.Fatalf("list not ordered by skill name: %d %+v", rec.Code, list)
	}
	for _, it := range list {
		if it.UserID != ownerA {
			t.Errorf("list leaked user %s", it.UserID)
		}
	}
}

func TestHTTP_Get(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1,"proficiency_level":"intermediate","years_of_experience":2}`)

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
		t.Errorf("404 messages differ: %q vs %q", decodeEnv(t, other).Message, decodeEnv(t, missing).Message)
	}

	if rec := e.call(http.MethodGet, httpBase+"/not-a-uuid", "", "tokA"); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("bad id: got %d, want 422", rec.Code)
	}
}

func TestHTTP_Update(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1,"proficiency_level":"beginner","years_of_experience":4}`)
	item := httpBase + "/" + it.ID

	created, err := time.Parse(time.RFC3339Nano, it.UpdatedAt)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)

	rec := e.call(http.MethodPut, item, `{"proficiency_level":"advanced","years_of_experience":6.5}`, "tokA")
	got := decodeItem(t, rec)
	if rec.Code != http.StatusOK || got.ProficiencyLevel != "advanced" || got.YearsOfExperience == nil || *got.YearsOfExperience != 6.5 {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}
	if got.Skill.ID != 1 || got.UserID != ownerA || got.ID != it.ID {
		t.Errorf("identity fields changed: %+v", got)
	}
	updated, err := time.Parse(time.RFC3339Nano, got.UpdatedAt)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.After(created) {
		t.Errorf("updated_at did not advance: %s -> %s", it.UpdatedAt, got.UpdatedAt)
	}
	if got.CreatedAt != it.CreatedAt {
		t.Errorf("created_at changed: %s -> %s", it.CreatedAt, got.CreatedAt)
	}

	// Omitting years sets it to NULL.
	rec = e.call(http.MethodPut, item, `{"proficiency_level":"expert"}`, "tokA")
	if rec.Code != http.StatusOK || decodeItem(t, rec).YearsOfExperience != nil {
		t.Fatalf("put without years: %d %s", rec.Code, rec.Body)
	}
}

func TestHTTP_UpdateRejections(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1,"proficiency_level":"beginner","years_of_experience":4}`)
	item := httpBase + "/" + it.ID

	cases := []struct {
		name, path, body, token string
		want                    int
	}{
		{"body user_id", item, `{"user_id":"` + ownerB + `","proficiency_level":"expert"}`, "tokA", http.StatusBadRequest},
		{"body skill_id", item, `{"skill_id":2,"proficiency_level":"expert"}`, "tokA", http.StatusBadRequest},
		{"malformed", item, `{`, "tokA", http.StatusBadRequest},
		{"bad level", item, `{"proficiency_level":"wizard"}`, "tokA", http.StatusUnprocessableEntity},
		{"negative years", item, `{"proficiency_level":"expert","years_of_experience":-1}`, "tokA", http.StatusUnprocessableEntity},
		{"years over 80", item, `{"proficiency_level":"expert","years_of_experience":81}`, "tokA", http.StatusUnprocessableEntity},
		{"too large", item, `{"proficiency_level":"` + strings.Repeat("a", 1<<20) + `"}`, "tokA", http.StatusRequestEntityTooLarge},
		{"cross user", item, `{"proficiency_level":"expert"}`, "tokB", http.StatusNotFound},
		{"missing", httpBase + "/" + missingID, `{"proficiency_level":"expert"}`, "tokA", http.StatusNotFound},
		{"no token", item, `{"proficiency_level":"expert"}`, "", http.StatusUnauthorized},
		{"bad token", item, `{"proficiency_level":"expert"}`, "nope", http.StatusUnauthorized},
	}
	for _, c := range cases {
		if rec := e.call(http.MethodPut, c.path, c.body, c.token); rec.Code != c.want {
			t.Errorf("%s: got %d want %d (%.200s)", c.name, rec.Code, c.want, rec.Body)
		}
	}
	if rec := e.call(http.MethodPut, httpBase+"/not-a-uuid", `{"proficiency_level":"expert"}`, "tokA"); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("bad id: got %d, want 422", rec.Code)
	}

	// No rejected request modified the row.
	rec := e.call(http.MethodGet, item, "", "tokA")
	got := decodeItem(t, rec)
	if got.ProficiencyLevel != "beginner" || got.YearsOfExperience == nil || *got.YearsOfExperience != 4 || got.UpdatedAt != it.UpdatedAt {
		t.Fatalf("row modified by rejected requests: %+v", got)
	}
}

func TestHTTP_Delete(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1,"proficiency_level":"beginner"}`)
	item := httpBase + "/" + it.ID

	// Cross-user delete is a 404 and leaves the row alone.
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
	// The skill can be added again after removal.
	e.create(t, "tokA", `{"skill_id":1,"proficiency_level":"beginner"}`)
}

func TestHTTP_AuthAndMethods(t *testing.T) {
	e := newHTTPEnv(t)
	it := e.create(t, "tokA", `{"skill_id":1,"proficiency_level":"beginner"}`)
	item := httpBase + "/" + it.ID

	for _, m := range []string{http.MethodGet, http.MethodPost} {
		if rec := e.call(m, httpBase, `{}`, ""); rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), `"success":false`) {
			t.Errorf("%s %s without token: %d %s", m, httpBase, rec.Code, rec.Body)
		}
	}
	if rec := e.call(http.MethodGet, item, "", "nope"); rec.Code != http.StatusUnauthorized {
		t.Errorf("invalid token: %d", rec.Code)
	}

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
