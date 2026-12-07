package profile_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/repositories"
)

// HTTP-level tests for the profile route, backed by the in-memory repository.
// Requirements 2.1, 2.4, 2.6, 3.1, 3.5, 3.6, 3.7, 3.9.

const phxPath = "/api/v1/users/me/profile"

type phxVerifier struct{ ids map[string]string }

func (v phxVerifier) VerifyAccessToken(token string) (string, error) {
	if id, ok := v.ids[token]; ok {
		return id, nil
	}
	return "", http.ErrNoCookie
}

type phxEnv struct {
	repo *fakerepo.Repo
	mux  *http.ServeMux
	idA  string
}

func newPhxEnv(t *testing.T) *phxEnv {
	t.Helper()
	repo := fakerepo.New()
	taken := "Taken"
	idA := repo.AddUser("Ada", "Lovelace", nil, "ada@example.com")
	idB := repo.AddUser("Bob", "Builder", &taken, "bob@example.com")
	mux := http.NewServeMux()
	profile.RegisterRepository(repo, phxVerifier{ids: map[string]string{"tokA": idA, "tokB": idB}})(mux)
	return &phxEnv{repo: repo, mux: mux, idA: idA}
}

func (e *phxEnv) do(req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}

// call sends a request with a Bearer token and JSON body.
func (e *phxEnv) call(method, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, phxPath, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return e.do(req)
}

type phxEnvelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type phxProfile struct {
	FirstName string            `json:"first_name"`
	LastName  string            `json:"last_name"`
	Username  *string           `json:"username"`
	Email     string            `json:"email"`
	Skills    []json.RawMessage `json:"skills"`
}

func phxDecode(t *testing.T, rec *httptest.ResponseRecorder) phxEnvelope {
	t.Helper()
	var env phxEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("response is not an envelope: %v: %s", err, rec.Body)
	}
	return env
}

func phxDecodeProfile(t *testing.T, rec *httptest.ResponseRecorder) phxProfile {
	t.Helper()
	var p phxProfile
	if err := json.Unmarshal(phxDecode(t, rec).Data, &p); err != nil {
		t.Fatalf("decode profile: %v: %s", err, rec.Body)
	}
	return p
}

func TestPhx_GetEmptySkills(t *testing.T) {
	e := newPhxEnv(t)
	rec := e.call(http.MethodGet, "", "tokA")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	env := phxDecode(t, rec)
	if !env.Success {
		t.Fatalf("success=false: %s", rec.Body)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(env.Data, &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw["skills"]) != "[]" {
		t.Fatalf("skills = %s, want []", raw["skills"])
	}
	p := phxDecodeProfile(t, rec)
	if p.FirstName != "Ada" || p.LastName != "Lovelace" || p.Email != "ada@example.com" || p.Username != nil {
		t.Fatalf("unexpected profile: %+v", p)
	}
}

func TestPhx_GetWithSkills(t *testing.T) {
	e := newPhxEnv(t)
	e.repo.AddSkill(e.idA, repositories.SkillRef{ID: 1, Name: "Go", Type: "language"}, "basic", true)
	rec := e.call(http.MethodGet, "", "tokA")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if p := phxDecodeProfile(t, rec); len(p.Skills) != 1 {
		t.Fatalf("skills = %d, want 1", len(p.Skills))
	}
}

func TestPhx_Unauthorized(t *testing.T) {
	e := newPhxEnv(t)
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		for name, token := range map[string]string{"no token": "", "bad token": "nope"} {
			rec := e.call(method, `{"first_name":"A","last_name":"B"}`, token)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("%s %s: status %d, want 401", method, name, rec.Code)
			}
			if phxDecode(t, rec).Success {
				t.Errorf("%s %s: success=true", method, name)
			}
		}
	}
}

func TestPhx_MethodNotAllowed(t *testing.T) {
	e := newPhxEnv(t)
	for _, method := range []string{http.MethodPost, http.MethodPatch, http.MethodDelete} {
		rec := e.call(method, `{}`, "tokA")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: status %d, want 405", method, rec.Code)
		}
		if rec.Header().Get("Allow") != "GET, PUT" {
			t.Errorf("%s: Allow = %q", method, rec.Header().Get("Allow"))
		}
		phxDecode(t, rec)
	}
}

func TestPhx_UnsupportedContentTypeViaCookie(t *testing.T) {
	e := newPhxEnv(t)
	body := `{"first_name":"New","last_name":"Name"}`

	req := httptest.NewRequest(http.MethodPut, phxPath, strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "tokA"})
	req.Header.Set("Content-Type", "text/plain")
	if rec := e.do(req); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status %d, want 415: %s", rec.Code, rec.Body)
	}
	if p := phxDecodeProfile(t, e.call(http.MethodGet, "", "tokA")); p.FirstName != "Ada" {
		t.Fatalf("profile changed after 415: %+v", p)
	}

	req = httptest.NewRequest(http.MethodPut, phxPath, strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "tokA"})
	req.Header.Set("Content-Type", "application/json")
	if rec := e.do(req); rec.Code != http.StatusOK {
		t.Fatalf("json via cookie: status %d: %s", rec.Code, rec.Body)
	}
}

func TestPhx_UpdateSuccessAndTrim(t *testing.T) {
	e := newPhxEnv(t)
	rec := e.call(http.MethodPut, `{"first_name":"  Grace ","last_name":" Hopper","username":" grace_h "}`, "tokA")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	p := phxDecodeProfile(t, rec)
	if p.FirstName != "Grace" || p.LastName != "Hopper" || p.Username == nil || *p.Username != "grace_h" {
		t.Fatalf("unexpected profile: %+v", p)
	}
	// Immutable fields are unchanged and the change is persisted.
	if p.Email != "ada@example.com" {
		t.Fatalf("email changed: %q", p.Email)
	}
	if got := phxDecodeProfile(t, e.call(http.MethodGet, "", "tokA")); got.FirstName != "Grace" || got.Email != "ada@example.com" {
		t.Fatalf("not persisted: %+v", got)
	}
}

func TestPhx_EmptyUsernameClears(t *testing.T) {
	e := newPhxEnv(t)
	e.call(http.MethodPut, `{"first_name":"A","last_name":"B","username":"someone"}`, "tokA")
	rec := e.call(http.MethodPut, `{"first_name":"A","last_name":"B","username":"   "}`, "tokA")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if p := phxDecodeProfile(t, rec); p.Username != nil {
		t.Fatalf("username = %q, want null", *p.Username)
	}
	// Omitting the username also stores none.
	rec = e.call(http.MethodPut, `{"first_name":"A","last_name":"B"}`, "tokA")
	if rec.Code != http.StatusOK || phxDecodeProfile(t, rec).Username != nil {
		t.Fatalf("omitted username: %d %s", rec.Code, rec.Body)
	}
}

func TestPhx_UsernameConflictIgnoringCase(t *testing.T) {
	e := newPhxEnv(t)
	rec := e.call(http.MethodPut, `{"first_name":"New","last_name":"Name","username":"tAkEn"}`, "tokA")
	if rec.Code != http.StatusConflict {
		t.Fatalf("status %d, want 409: %s", rec.Code, rec.Body)
	}
	p := phxDecodeProfile(t, e.call(http.MethodGet, "", "tokA"))
	if p.FirstName != "Ada" || p.Username != nil {
		t.Fatalf("profile changed after 409: %+v", p)
	}
}

func TestPhx_Rejections(t *testing.T) {
	e := newPhxEnv(t)
	long := strings.Repeat("x", 101)
	cases := []struct{ name, body string }{
		{"empty first name", `{"first_name":"  ","last_name":"B"}`},
		{"empty last name", `{"first_name":"A","last_name":""}`},
		{"long first name", `{"first_name":"` + long + `","last_name":"B"}`},
		{"long last name", `{"first_name":"A","last_name":"` + long + `"}`},
		{"short username", `{"first_name":"A","last_name":"B","username":"ab"}`},
		{"long username", `{"first_name":"A","last_name":"B","username":"` + long + `"}`},
		{"bad username chars", `{"first_name":"A","last_name":"B","username":"a b!"}`},
		{"unknown email", `{"first_name":"A","last_name":"B","email":"x@y.z"}`},
		{"unknown id", `{"first_name":"A","last_name":"B","id":"1"}`},
		{"unknown is_active", `{"first_name":"A","last_name":"B","is_active":false}`},
		{"unknown skills", `{"first_name":"A","last_name":"B","skills":[]}`},
		{"wrong type", `{"first_name":1,"last_name":"B"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := e.call(http.MethodPut, tc.body, "tokA")
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status %d, want 422: %s", rec.Code, rec.Body)
			}
			if phxDecode(t, rec).Success {
				t.Fatalf("success=true: %s", rec.Body)
			}
			p := phxDecodeProfile(t, e.call(http.MethodGet, "", "tokA"))
			if p.FirstName != "Ada" || p.LastName != "Lovelace" || p.Username != nil || p.Email != "ada@example.com" {
				t.Fatalf("profile changed after rejection: %+v", p)
			}
		})
	}
}

func TestPhx_NoPasswordHash(t *testing.T) {
	e := newPhxEnv(t)
	for _, rec := range []*httptest.ResponseRecorder{
		e.call(http.MethodGet, "", "tokA"),
		e.call(http.MethodPut, `{"first_name":"A","last_name":"B"}`, "tokA"),
		e.call(http.MethodPut, `{"first_name":"A","last_name":"B","password_hash":"x"}`, "tokA"),
		e.call(http.MethodGet, "", ""),
	} {
		if strings.Contains(strings.ToLower(rec.Body.String()), "password") {
			t.Errorf("response mentions password: %s", rec.Body)
		}
	}
}
