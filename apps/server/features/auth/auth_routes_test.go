package auth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/internal/fakerepo"
)

const (
	rtBase    = "/api/v1/auth/"
	rtPass    = "correct horse"
	rtNewPass = "another battery"
)

// rtClock is a settable clock.
type rtClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *rtClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *rtClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// rtMailer records password reset deliveries.
type rtMailer struct {
	mu   sync.Mutex
	sent []rtMail
}

type rtMail struct{ userID, email, token string }

func (m *rtMailer) SendPasswordReset(_ context.Context, userID, email, tok string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, rtMail{userID, email, tok})
	return nil
}

func (m *rtMailer) all() []rtMail {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]rtMail(nil), m.sent...)
}

// rtAllowAll never limits.
type rtAllowAll struct{}

func (rtAllowAll) Allow(string) (bool, time.Duration) { return true, 0 }

type rtEnv struct {
	mux   *http.ServeMux
	repo  *fakerepo.Repo
	mail  *rtMailer
	clock *rtClock
	feat  auth.Feature
}

// newRTEnv builds the feature with a fake repo, clock and mailer. When
// limited is false the rate limiter allows everything.
func newRTEnv(t *testing.T, limited bool) *rtEnv {
	t.Helper()
	clock := &rtClock{t: time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)}
	repo := fakerepo.New()
	repo.SetClock(clock.Now)
	mail := &rtMailer{}
	deps := auth.Deps{
		Repo:   repo,
		Mailer: mail,
		Clock:  clock.Now,
		Config: auth.Config{
			JWTSecret:       "0123456789abcdef0123456789abcdef",
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: time.Hour,
			ResetTokenTTL:   time.Hour,
			BcryptCost:      4,
		},
	}
	if !limited {
		deps.Limiter = rtAllowAll{}
	}
	f := auth.RegisterRoutes(deps)
	mux := http.NewServeMux()
	f.Register(mux)
	return &rtEnv{mux: mux, repo: repo, mail: mail, clock: clock, feat: f}
}

type rtResp struct {
	*httptest.ResponseRecorder
	env struct {
		Success bool            `json:"success"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
}

// call sends a request and checks that the body is an Envelope with exactly
// the keys success, message and data.
func (e *rtEnv) call(t *testing.T, method, path, body, bearer string) *rtResp {
	t.Helper()
	req := httptest.NewRequest(method, rtBase+path, strings.NewReader(body))
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	r := &rtResp{ResponseRecorder: rec}

	var keys map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &keys); err != nil {
		t.Fatalf("%s %s: body is not a JSON object: %v: %q", method, path, err, rec.Body.String())
	}
	if len(keys) != 3 {
		t.Errorf("%s %s: envelope keys = %v, want success, message, data", method, path, keys)
	}
	for _, k := range []string{"success", "message", "data"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("%s %s: envelope missing %q", method, path, k)
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &r.env); err != nil {
		t.Fatalf("%s %s: decode envelope: %v", method, path, err)
	}
	if want := rec.Code < 400; r.env.Success != want {
		t.Errorf("%s %s: success=%v for status %d", method, path, r.env.Success, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("%s %s: Content-Type = %q", method, path, ct)
	}
	return r
}

func (e *rtEnv) want(t *testing.T, r *rtResp, status int) {
	t.Helper()
	if r.Code != status {
		t.Fatalf("status = %d, want %d; body %s", r.Code, status, r.Body.String())
	}
}

type rtSession struct {
	UserID  string
	Access  string
	Refresh string
}

func rtSessionOf(t *testing.T, r *rtResp) rtSession {
	t.Helper()
	var d struct {
		User         struct{ ID string } `json:"user"`
		AccessToken  string              `json:"access_token"`
		RefreshToken string              `json:"refresh_token"`
		TokenType    string              `json:"token_type"`
	}
	if err := json.Unmarshal(r.env.Data, &d); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if d.AccessToken == "" || d.RefreshToken == "" || d.TokenType != "Bearer" {
		t.Fatalf("incomplete session: %s", r.env.Data)
	}
	return rtSession{UserID: d.User.ID, Access: d.AccessToken, Refresh: d.RefreshToken}
}

func rtSignupBody(mut func(m map[string]any)) string {
	m := map[string]any{
		"first_name": "Ada",
		"last_name":  "Lovelace",
		"username":   "ada",
		"email":      "ada@example.com",
		"password":   rtPass,
	}
	if mut != nil {
		mut(m)
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func (e *rtEnv) signup(t *testing.T) rtSession {
	t.Helper()
	r := e.call(t, "POST", "signup", rtSignupBody(nil), "")
	e.want(t, r, http.StatusCreated)
	return rtSessionOf(t, r)
}

func rtJSON(kv ...string) string {
	m := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func TestRTSignup(t *testing.T) {
	t.Run("201 with tokens and safe profile", func(t *testing.T) {
		e := newRTEnv(t, false)
		r := e.call(t, "POST", "signup", rtSignupBody(func(m map[string]any) {
			m["email"] = "  Ada@Example.COM "
		}), "")
		e.want(t, r, http.StatusCreated)
		rtSessionOf(t, r)
		var d struct {
			User map[string]any `json:"user"`
		}
		if err := json.Unmarshal(r.env.Data, &d); err != nil {
			t.Fatal(err)
		}
		if d.User["email"] != "ada@example.com" {
			t.Errorf("email = %v, want normalised", d.User["email"])
		}
		for k := range d.User {
			if strings.Contains(k, "password") {
				t.Errorf("profile exposes %q", k)
			}
		}
		if strings.Contains(r.Body.String(), rtPass) {
			t.Error("body contains the password")
		}
	})

	t.Run("400 malformed, unknown field, trailing data", func(t *testing.T) {
		e := newRTEnv(t, false)
		for name, body := range map[string]string{
			"malformed":     `{"first_name":`,
			"empty":         ``,
			"unknown field": rtSignupBody(func(m map[string]any) { m["is_admin"] = true }),
			"wrong type":    rtSignupBody(func(m map[string]any) { m["first_name"] = 5 }),
			"trailing":      rtSignupBody(nil) + `{}`,
		} {
			e.want(t, e.call(t, "POST", "signup", body, ""), http.StatusBadRequest)
			if e.repo.UserCount() != 0 {
				t.Fatalf("%s: user created", name)
			}
		}
	})

	t.Run("422 for each rule", func(t *testing.T) {
		e := newRTEnv(t, false)
		long := strings.Repeat("a", 101)
		cases := map[string]func(m map[string]any){
			"blank first name": func(m map[string]any) { m["first_name"] = "   " },
			"long first name":  func(m map[string]any) { m["first_name"] = long },
			"blank last name":  func(m map[string]any) { m["last_name"] = "" },
			"long last name":   func(m map[string]any) { m["last_name"] = long },
			"empty email":      func(m map[string]any) { m["email"] = "" },
			"bad email":        func(m map[string]any) { m["email"] = "not-an-email" },
			"long email":       func(m map[string]any) { m["email"] = strings.Repeat("a", 251) + "@x.io" },
			"short username":   func(m map[string]any) { m["username"] = "ab" },
			"bad username":     func(m map[string]any) { m["username"] = "has space" },
			"short password":   func(m map[string]any) { m["password"] = "short" },
			"long password":    func(m map[string]any) { m["password"] = strings.Repeat("p", 73) },
		}
		for name, mut := range cases {
			r := e.call(t, "POST", "signup", rtSignupBody(mut), "")
			if r.Code != http.StatusUnprocessableEntity {
				t.Errorf("%s: status = %d, want 422", name, r.Code)
			}
		}
		if e.repo.UserCount() != 0 {
			t.Error("invalid signup created a user")
		}
	})

	t.Run("409 email and username, case-insensitive", func(t *testing.T) {
		e := newRTEnv(t, false)
		e.signup(t)
		r := e.call(t, "POST", "signup", rtSignupBody(func(m map[string]any) {
			m["username"] = "other"
			m["email"] = "ADA@example.com"
		}), "")
		e.want(t, r, http.StatusConflict)
		r = e.call(t, "POST", "signup", rtSignupBody(func(m map[string]any) {
			m["email"] = "other@example.com"
			m["username"] = "ADA"
		}), "")
		e.want(t, r, http.StatusConflict)
		if e.repo.UserCount() != 1 {
			t.Errorf("users = %d, want 1", e.repo.UserCount())
		}
	})

	t.Run("413 oversize body", func(t *testing.T) {
		e := newRTEnv(t, false)
		body := rtSignupBody(func(m map[string]any) { m["first_name"] = strings.Repeat("x", 1<<20+10) })
		e.want(t, e.call(t, "POST", "signup", body, ""), http.StatusRequestEntityTooLarge)
	})
}

func TestRTSignin(t *testing.T) {
	e := newRTEnv(t, false)
	e.signup(t)

	r := e.call(t, "POST", "signin", rtJSON("email", "ADA@example.com", "password", rtPass), "")
	e.want(t, r, http.StatusOK)
	rtSessionOf(t, r)

	wrong := e.call(t, "POST", "signin", rtJSON("email", "ada@example.com", "password", "wrong password"), "")
	unknown := e.call(t, "POST", "signin", rtJSON("email", "nobody@example.com", "password", rtPass), "")
	e.want(t, wrong, http.StatusUnauthorized)
	e.want(t, unknown, http.StatusUnauthorized)
	if wrong.Body.String() != unknown.Body.String() {
		t.Errorf("non-uniform 401: %q vs %q", wrong.Body.String(), unknown.Body.String())
	}

	e.want(t, e.call(t, "POST", "signin", rtJSON("email", "", "password", ""), ""), http.StatusUnprocessableEntity)
	e.want(t, e.call(t, "POST", "signin", rtJSON("email", "ada@example.com", "password", ""), ""), http.StatusUnprocessableEntity)
	e.want(t, e.call(t, "POST", "signin", `{"email":`, ""), http.StatusBadRequest)
}

func TestRTRefresh(t *testing.T) {
	e := newRTEnv(t, false)
	s := e.signup(t)

	r := e.call(t, "POST", "refresh", rtJSON("refresh_token", s.Refresh), "")
	e.want(t, r, http.StatusOK)
	s2 := rtSessionOf(t, r)
	if s2.Refresh == s.Refresh {
		t.Error("refresh token was not rotated")
	}

	// Reuse of the old token fails and revokes the family.
	e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", s.Refresh), ""), http.StatusUnauthorized)
	e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", s2.Refresh), ""), http.StatusUnauthorized)

	for _, tok := range []string{"", "garbage", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"} {
		e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", tok), ""), http.StatusUnauthorized)
	}

	// Expired token.
	s3 := e.signup2(t)
	e.clock.Advance(2 * time.Hour)
	e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", s3.Refresh), ""), http.StatusUnauthorized)
}

// signup2 signs in the existing "ada" user again to get a fresh session.
func (e *rtEnv) signup2(t *testing.T) rtSession {
	t.Helper()
	r := e.call(t, "POST", "signin", rtJSON("email", "ada@example.com", "password", rtPass), "")
	e.want(t, r, http.StatusOK)
	return rtSessionOf(t, r)
}

func TestRTSignout(t *testing.T) {
	t.Run("single family", func(t *testing.T) {
		e := newRTEnv(t, false)
		a := e.signup(t)
		b := e.signup2(t)
		r := e.call(t, "POST", "signout", rtJSON("refresh_token", a.Refresh), a.Access)
		e.want(t, r, http.StatusOK)
		if string(r.env.Data) != "null" {
			t.Errorf("data = %s, want null", r.env.Data)
		}
		e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", a.Refresh), ""), http.StatusUnauthorized)
		e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", b.Refresh), ""), http.StatusOK)
	})

	t.Run("all", func(t *testing.T) {
		e := newRTEnv(t, false)
		a := e.signup(t)
		b := e.signup2(t)
		e.want(t, e.call(t, "POST", "signout", `{"all":true}`, a.Access), http.StatusOK)
		e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", a.Refresh), ""), http.StatusUnauthorized)
		e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", b.Refresh), ""), http.StatusUnauthorized)
	})

	t.Run("unknown token still 200", func(t *testing.T) {
		e := newRTEnv(t, false)
		a := e.signup(t)
		e.want(t, e.call(t, "POST", "signout", rtJSON("refresh_token", "unknown-token"), a.Access), http.StatusOK)
		e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", a.Refresh), ""), http.StatusOK)
	})

	t.Run("401 without or with bad bearer", func(t *testing.T) {
		e := newRTEnv(t, false)
		a := e.signup(t)
		e.want(t, e.call(t, "POST", "signout", rtJSON("refresh_token", a.Refresh), ""), http.StatusUnauthorized)
		e.want(t, e.call(t, "POST", "signout", rtJSON("refresh_token", a.Refresh), "bad.token.value"), http.StatusUnauthorized)
		e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", a.Refresh), ""), http.StatusOK)
	})

	t.Run("400 malformed body", func(t *testing.T) {
		e := newRTEnv(t, false)
		a := e.signup(t)
		e.want(t, e.call(t, "POST", "signout", `{"x":1}`, a.Access), http.StatusBadRequest)
	})
}

func TestRTMe(t *testing.T) {
	e := newRTEnv(t, false)
	a := e.signup(t)

	r := e.call(t, "GET", "me", "", a.Access)
	e.want(t, r, http.StatusOK)
	var u map[string]any
	if err := json.Unmarshal(r.env.Data, &u); err != nil {
		t.Fatal(err)
	}
	if u["id"] != a.UserID || u["email"] != "ada@example.com" {
		t.Errorf("profile = %v", u)
	}
	if _, ok := u["password_hash"]; ok {
		t.Error("profile exposes password_hash")
	}

	e.want(t, e.call(t, "GET", "me", "", ""), http.StatusUnauthorized)
	e.want(t, e.call(t, "GET", "me", "", "junk"), http.StatusUnauthorized)

	// Expired access token.
	e.clock.Advance(16 * time.Minute)
	e.want(t, e.call(t, "GET", "me", "", a.Access), http.StatusUnauthorized)
	e.clock.Advance(-16 * time.Minute)

	// Deactivated user.
	if err := e.repo.Deactivate(context.Background(), a.UserID); err != nil {
		t.Fatal(err)
	}
	e.want(t, e.call(t, "GET", "me", "", a.Access), http.StatusUnauthorized)
}

func TestRTForgotAndResetPassword(t *testing.T) {
	t.Run("forgot 202 uniform, mailer gets token", func(t *testing.T) {
		e := newRTEnv(t, false)
		e.signup(t)
		known := e.call(t, "POST", "forgot-password", rtJSON("email", "ada@example.com"), "")
		unknown := e.call(t, "POST", "forgot-password", rtJSON("email", "nobody@example.com"), "")
		e.want(t, known, http.StatusAccepted)
		e.want(t, unknown, http.StatusAccepted)
		if known.Body.String() != unknown.Body.String() {
			t.Errorf("non-uniform: %q vs %q", known.Body.String(), unknown.Body.String())
		}
		sent := e.mail.all()
		if len(sent) != 1 || sent[0].token == "" || sent[0].email != "ada@example.com" {
			t.Fatalf("mailer got %+v, want one mail with token", sent)
		}
		if strings.Contains(known.Body.String(), sent[0].token) {
			t.Error("response leaks the reset token")
		}
	})

	t.Run("forgot 422 and 400", func(t *testing.T) {
		e := newRTEnv(t, false)
		for _, em := range []string{"", "nope", "a@"} {
			e.want(t, e.call(t, "POST", "forgot-password", rtJSON("email", em), ""), http.StatusUnprocessableEntity)
		}
		e.want(t, e.call(t, "POST", "forgot-password", `{"email":1}`, ""), http.StatusBadRequest)
		if n := len(e.mail.all()); n != 0 {
			t.Errorf("mails sent = %d", n)
		}
	})

	t.Run("reset 200, new password works, token single use", func(t *testing.T) {
		e := newRTEnv(t, false)
		s := e.signup(t)
		e.want(t, e.call(t, "POST", "forgot-password", rtJSON("email", "ada@example.com"), ""), http.StatusAccepted)
		tok := e.mail.all()[0].token

		e.want(t, e.call(t, "POST", "reset-password", rtJSON("token", tok, "new_password", rtNewPass), ""), http.StatusOK)
		e.want(t, e.call(t, "POST", "signin", rtJSON("email", "ada@example.com", "password", rtNewPass), ""), http.StatusOK)
		e.want(t, e.call(t, "POST", "signin", rtJSON("email", "ada@example.com", "password", rtPass), ""), http.StatusUnauthorized)
		// Existing sessions are revoked.
		e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", s.Refresh), ""), http.StatusUnauthorized)
		// Used token.
		e.want(t, e.call(t, "POST", "reset-password", rtJSON("token", tok, "new_password", "yet another one"), ""), http.StatusBadRequest)
	})

	t.Run("reset 400 invalid and expired token", func(t *testing.T) {
		e := newRTEnv(t, false)
		e.signup(t)
		e.want(t, e.call(t, "POST", "reset-password", rtJSON("token", "bogus", "new_password", rtNewPass), ""), http.StatusBadRequest)
		e.want(t, e.call(t, "POST", "reset-password", rtJSON("token", "", "new_password", rtNewPass), ""), http.StatusBadRequest)

		e.want(t, e.call(t, "POST", "forgot-password", rtJSON("email", "ada@example.com"), ""), http.StatusAccepted)
		tok := e.mail.all()[0].token
		e.clock.Advance(2 * time.Hour)
		e.want(t, e.call(t, "POST", "reset-password", rtJSON("token", tok, "new_password", rtNewPass), ""), http.StatusBadRequest)
	})

	t.Run("reset 422 short password keeps token usable", func(t *testing.T) {
		e := newRTEnv(t, false)
		e.signup(t)
		e.want(t, e.call(t, "POST", "forgot-password", rtJSON("email", "ada@example.com"), ""), http.StatusAccepted)
		tok := e.mail.all()[0].token

		e.want(t, e.call(t, "POST", "reset-password", rtJSON("token", tok, "new_password", "short"), ""), http.StatusUnprocessableEntity)
		e.want(t, e.call(t, "POST", "reset-password", rtJSON("token", tok, "new_password", rtNewPass), ""), http.StatusOK)
	})
}

func TestRTMethodNotAllowed(t *testing.T) {
	e := newRTEnv(t, false)
	a := e.signup(t)
	cases := []struct {
		method, path, bearer, allow string
	}{
		{"GET", "signup", "", "POST"},
		{"PUT", "signin", "", "POST"},
		{"DELETE", "refresh", "", "POST"},
		{"GET", "signout", a.Access, "POST"},
		{"POST", "me", a.Access, "GET"},
		{"GET", "forgot-password", "", "POST"},
		{"PATCH", "reset-password", "", "POST"},
	}
	for _, c := range cases {
		r := e.call(t, c.method, c.path, "", c.bearer)
		if r.Code != http.StatusMethodNotAllowed || r.Header().Get("Allow") != c.allow {
			t.Errorf("%s %s: got %d Allow=%q, want 405 Allow=%q", c.method, c.path, r.Code, r.Header().Get("Allow"), c.allow)
		}
	}
}

func TestRTRateLimit(t *testing.T) {
	e := newRTEnv(t, true)
	var last *rtResp
	for i := 0; i < 6; i++ {
		last = e.call(t, "POST", "signin", rtJSON("email", "x@example.com", "password", rtPass), "")
		if i < 5 && last.Code == http.StatusTooManyRequests {
			t.Fatalf("request %d limited early", i+1)
		}
	}
	e.want(t, last, http.StatusTooManyRequests)
	if ra := last.Header().Get("Retry-After"); ra == "" || ra == "0" {
		t.Errorf("Retry-After = %q, want positive seconds", ra)
	}
	// The limit is shared across the public routes.
	e.want(t, e.call(t, "POST", "forgot-password", rtJSON("email", "x@example.com"), ""), http.StatusTooManyRequests)

	// After time passes, requests are allowed again.
	e.clock.Advance(time.Minute)
	if r := e.call(t, "POST", "signin", rtJSON("email", "x@example.com", "password", rtPass), ""); r.Code == http.StatusTooManyRequests {
		t.Error("still limited after waiting")
	}
}

func TestRTChangePassword(t *testing.T) {
	const newPass = "battery staple"
	t.Run("changes password and starts new session", func(t *testing.T) {
		e := newRTEnv(t, false)
		a := e.signup(t)
		r := e.call(t, "POST", "change-password", rtJSON("current_password", rtPass, "new_password", newPass), a.Access)
		e.want(t, r, http.StatusOK)
		if strings.Contains(string(r.env.Data), "password_hash") {
			t.Error("response exposes a password hash")
		}
		e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", a.Refresh), ""), http.StatusUnauthorized)
		e.want(t, e.call(t, "POST", "signin", rtJSON("email", "ada@example.com", "password", rtPass), ""), http.StatusUnauthorized)
		e.want(t, e.call(t, "POST", "signin", rtJSON("email", "ada@example.com", "password", newPass), ""), http.StatusOK)
	})
	t.Run("wrong current password is 422", func(t *testing.T) {
		e := newRTEnv(t, false)
		a := e.signup(t)
		e.want(t, e.call(t, "POST", "change-password", rtJSON("current_password", "nope nope nope", "new_password", newPass), a.Access), http.StatusUnprocessableEntity)
	})
	t.Run("weak new password is 422", func(t *testing.T) {
		e := newRTEnv(t, false)
		a := e.signup(t)
		e.want(t, e.call(t, "POST", "change-password", rtJSON("current_password", rtPass, "new_password", "short"), a.Access), http.StatusUnprocessableEntity)
	})
	t.Run("requires authentication", func(t *testing.T) {
		e := newRTEnv(t, false)
		e.signup(t)
		e.want(t, e.call(t, "POST", "change-password", rtJSON("current_password", rtPass, "new_password", newPass), ""), http.StatusUnauthorized)
	})
}
