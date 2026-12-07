package app

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth"
	skillsrepo "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
)

// fakeSkillsRepo is a minimal in-memory SkillsRepository. Methods other than
// the list operations are unused by the app tests. If panicOnList is set,
// listing panics to exercise the recovery path.
type fakeSkillsRepo struct {
	skills      []skillsrepo.Skill
	panicOnList bool
}

func (f *fakeSkillsRepo) Create(_ context.Context, name string, parentID *int64) (skillsrepo.Skill, error) {
	now := time.Now().UTC()
	s := skillsrepo.Skill{ID: int64(len(f.skills) + 1), Name: name, ParentID: parentID, CreatedAt: now, UpdatedAt: now}
	f.skills = append(f.skills, s)
	return s, nil
}

func (f *fakeSkillsRepo) CreateIfNotExists(ctx context.Context, name string, parentID *int64) (skillsrepo.Skill, bool, error) {
	if s, err := f.GetByName(ctx, name); err == nil {
		return s, false, nil
	}
	s, err := f.Create(ctx, name, parentID)
	return s, err == nil, err
}

func (f *fakeSkillsRepo) Seed(ctx context.Context, in skillsrepo.SeedSkill) (skillsrepo.Skill, bool, error) {
	return f.CreateIfNotExists(ctx, in.Name, in.ParentID)
}
func (f *fakeSkillsRepo) GetByName(_ context.Context, name string) (skillsrepo.Skill, error) {
	for _, s := range f.skills {
		if s.Name == name {
			return s, nil
		}
	}
	return skillsrepo.Skill{}, skillsrepo.ErrNotFound
}

func (f *fakeSkillsRepo) GetByID(_ context.Context, id int64) (skillsrepo.Skill, error) {
	for _, s := range f.skills {
		if s.ID == id {
			return s, nil
		}
	}
	return skillsrepo.Skill{}, skillsrepo.ErrNotFound
}

func (f *fakeSkillsRepo) ListAll(context.Context) ([]skillsrepo.Skill, error) {
	if f.panicOnList {
		panic("boom")
	}
	return append([]skillsrepo.Skill{}, f.skills...), nil
}

func (f *fakeSkillsRepo) ListRoots(context.Context) ([]skillsrepo.Skill, error) {
	if f.panicOnList {
		panic("boom")
	}
	roots := []skillsrepo.Skill{}
	for _, s := range f.skills {
		if s.ParentID == nil {
			roots = append(roots, s)
		}
	}
	return roots, nil
}

func (f *fakeSkillsRepo) ListChildren(_ context.Context, parentID int64) ([]skillsrepo.Skill, error) {
	children := []skillsrepo.Skill{}
	for _, s := range f.skills {
		if s.ParentID != nil && *s.ParentID == parentID {
			children = append(children, s)
		}
	}
	return children, nil
}

func (f *fakeSkillsRepo) Update(_ context.Context, id int64, name string, parentID *int64) (skillsrepo.Skill, error) {
	for i, s := range f.skills {
		if s.ID == id {
			f.skills[i].Name, f.skills[i].ParentID = name, parentID
			return f.skills[i], nil
		}
	}
	return skillsrepo.Skill{}, skillsrepo.ErrNotFound
}

func (f *fakeSkillsRepo) Delete(_ context.Context, id int64) error {
	for i, s := range f.skills {
		if s.ID == id {
			f.skills = append(f.skills[:i], f.skills[i+1:]...)
			return nil
		}
	}
	return skillsrepo.ErrNotFound
}

type testEnvelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// newTestApp builds the handler without opening a database pool, so these
// tests run without Postgres.
func newTestApp(t *testing.T) *App {
	t.Helper()
	return &App{handler: buildHandler(&fakeSkillsRepo{}, nil, testAuthConfig())}
}

// New must fail when Postgres is unreachable (Requirements 2.4, 2.6).
func TestNewFailsWhenDatabaseUnreachable(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("JWT_SECRET", strings.Repeat("k", 32))
	t.Setenv("DATABASE_URL", "postgres://u:secret@127.0.0.1:1/db?sslmode=disable")
	a, err := New(context.Background())
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
	if a != nil {
		t.Error("New() returned non-nil App on error")
	}
	if strings.Contains(err.Error(), "secret") {
		t.Errorf("error leaks credentials: %v", err)
	}
}

func serve(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func decodeEnvelope(t *testing.T, rec *httptest.ResponseRecorder) testEnvelope {
	t.Helper()
	var env testEnvelope
	if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return env
}

func TestStatusEndpointGet(t *testing.T) {
	rec := serve(newTestApp(t).handler, http.MethodGet, "/api/status")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	env := decodeEnvelope(t, rec)
	if !env.Success {
		t.Error("success = false, want true")
	}
	if env.Message != "Server is up and running" {
		t.Errorf("message = %q", env.Message)
	}
	var data struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if data.Status != "ok" {
		t.Errorf("data.status = %q, want ok", data.Status)
	}
}

func TestStatusEndpointNonGetReturns405Envelope(t *testing.T) {
	h := newTestApp(t).handler
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		rec := serve(h, m, "/api/status")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: status = %d, want 405", m, rec.Code)
		}
		if env := decodeEnvelope(t, rec); env.Success {
			t.Errorf("%s: success = true, want false", m)
		}
	}
}

func TestUnknownRouteReturns404Envelope(t *testing.T) {
	rec := serve(newTestApp(t).handler, http.MethodGet, "/does-not-exist")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	env := decodeEnvelope(t, rec)
	if env.Success {
		t.Error("success = true, want false")
	}
	if env.Message != "Route not found" {
		t.Errorf("message = %q", env.Message)
	}
}

func TestPanickingRouteReturns500Envelope(t *testing.T) {
	router := routes.NewRouter(func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/boom", func(http.ResponseWriter, *http.Request) {
			panic("boom")
		})
	})
	h := middleware.Chain(router, middleware.Recovery, middleware.Logging)

	rec := serve(h, http.MethodGet, "/api/boom")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if env := decodeEnvelope(t, rec); env.Success {
		t.Error("success = true, want false")
	}
}

// GET /api/skills succeeds through the full middleware chain without a
// database (Requirements 10.2, 10.5).
func TestSkillsEndpointGetThroughFullChain(t *testing.T) {
	repo := &fakeSkillsRepo{}
	if _, err := repo.Create(context.Background(), "Go", nil); err != nil {
		t.Fatal(err)
	}
	rec := serve(buildHandler(repo, nil, testAuthConfig()), http.MethodGet, "/api/skills")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	env := decodeEnvelope(t, rec)
	if !env.Success {
		t.Error("success = false, want true")
	}
	var data []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if len(data) != 1 || data[0].Name != "Go" {
		t.Errorf("data = %+v, want one skill named Go", data)
	}
}

// Unmatched paths still return the 404 envelope with skills registered
// (Requirement 10.4).
func TestUnmatchedPathStillReturns404WithSkillsRegistered(t *testing.T) {
	rec := serve(newTestApp(t).handler, http.MethodGet, "/api/skills/1/nope/extra")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	env := decodeEnvelope(t, rec)
	if env.Success || env.Message != "Route not found" {
		t.Errorf("envelope = %+v, want failure with %q", env, "Route not found")
	}
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	origOut, origFlags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(origOut)
		log.SetFlags(origFlags)
	})
	return &buf
}

// logLines runs a request and returns the log output after it completes.
func logLinesFor(t *testing.T, h http.Handler, path string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	buf := captureLog(t)
	rec := serve(h, http.MethodGet, path)
	return rec, buf.String()
}

// A panic in a skills handler is recovered and logged in the same order as
// a panic on the status route (Requirement 10.5).
func TestSkillsPanicRecoveredAndLoggedLikeStatusRoute(t *testing.T) {
	statusRouter := routes.NewRouter(func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/status", func(http.ResponseWriter, *http.Request) { panic("boom") })
	})
	statusH := middleware.Chain(statusRouter, middleware.Recovery, middleware.Logging)
	skillsH := buildHandler(&fakeSkillsRepo{panicOnList: true}, nil, testAuthConfig())

	statusRec, statusLog := logLinesFor(t, statusH, "/api/status")
	skillsRec, skillsLog := logLinesFor(t, skillsH, "/api/skills")

	if skillsRec.Code != http.StatusInternalServerError || statusRec.Code != skillsRec.Code {
		t.Fatalf("skills status = %d, status-route status = %d, want both 500", skillsRec.Code, statusRec.Code)
	}
	if env := decodeEnvelope(t, skillsRec); env.Success || env.Message != "Internal server error" {
		t.Errorf("envelope = %+v, want failure with generic message", env)
	}

	order := func(l string) (panicIdx, accessIdx int) {
		return strings.Index(l, "panic recovered: boom"), strings.Index(l, " 500 ")
	}
	sp, sa := order(statusLog)
	kp, ka := order(skillsLog)
	if kp < 0 || ka < 0 {
		t.Fatalf("skills log missing panic or access line: %q", skillsLog)
	}
	if (sp < sa) != (kp < ka) {
		t.Errorf("log order differs: status %q, skills %q", statusLog, skillsLog)
	}
	if !strings.Contains(skillsLog, "GET /api/skills 500") {
		t.Errorf("access log = %q, want GET /api/skills 500", skillsLog)
	}
}

func testAuthConfig() auth.Config {
	return auth.Config{
		JWTSecret:       strings.Repeat("k", 32),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 168 * time.Hour,
		ResetTokenTTL:   30 * time.Minute,
		BcryptCost:      10,
	}
}

// The auth and user_skills routes are registered: a protected route without
// a token returns the 401 envelope, and a malformed sign-in body is rejected
// by validation rather than falling through to 404.
func TestAuthAndUserSkillsRoutesRegistered(t *testing.T) {
	h := newTestApp(t).handler

	rec := serve(h, http.MethodGet, "/api/v1/users/me/skills")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/v1/users/me/skills status = %d, want 401", rec.Code)
	}
	if env := decodeEnvelope(t, rec); env.Success {
		t.Error("success = true, want false")
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/signin", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("POST /api/v1/auth/signin status = %d, want 400 or 422", rec.Code)
	}
	if env := decodeEnvelope(t, rec); env.Success {
		t.Error("success = true, want false")
	}
}
