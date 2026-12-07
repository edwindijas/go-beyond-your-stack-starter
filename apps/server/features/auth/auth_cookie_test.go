package auth_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
)

// callCookie sends a request that carries the access token only in the
// access_token cookie, with no Authorization header.
func (e *rtEnv) callCookie(method, path, body, accessToken string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, rtBase+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: accessToken})
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}

// expiredAccessCookie returns the Set-Cookie that expires the access cookie.
func expiredAccessCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == middleware.AccessCookieName {
			if c.MaxAge >= 0 && !(c.MaxAge == 0 && !c.Expires.IsZero()) {
				t.Errorf("cookie MaxAge = %d, want negative (expired)", c.MaxAge)
			}
			if c.Value != "" {
				t.Errorf("cookie value = %q, want empty", c.Value)
			}
			return c
		}
	}
	t.Fatalf("no %s Set-Cookie in response; headers %v", middleware.AccessCookieName, rec.Header())
	return nil
}

// Requirement 2.1.
func TestRTCookieOnlyMe(t *testing.T) {
	e := newRTEnv(t, false)
	a := e.signup(t)
	rec := e.callCookie("GET", "me", "", a.Access)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), a.UserID) {
		t.Errorf("body does not contain user id %q: %s", a.UserID, rec.Body.String())
	}
}

// Requirements 3.2 and 3.3.
func TestRTCookieOnlySignout(t *testing.T) {
	t.Run("revokes the refresh token family and expires the cookie", func(t *testing.T) {
		e := newRTEnv(t, false)
		a := e.signup(t)
		b := e.signup2(t)
		rec := e.callCookie("POST", "signout", rtJSON("refresh_token", a.Refresh), a.Access)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
		}
		expiredAccessCookie(t, rec)
		e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", a.Refresh), ""), http.StatusUnauthorized)
		e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", b.Refresh), ""), http.StatusOK)
	})

	t.Run("without refresh_token returns 200 and expires the cookie", func(t *testing.T) {
		for name, body := range map[string]string{
			"absent": `{}`,
			"empty":  `{"refresh_token":""}`,
		} {
			e := newRTEnv(t, false)
			a := e.signup(t)
			rec := e.callCookie("POST", "signout", body, a.Access)
			if rec.Code != http.StatusOK {
				t.Fatalf("%s: status = %d, want 200; body %s", name, rec.Code, rec.Body.String())
			}
			expiredAccessCookie(t, rec)
			// The refresh token is untouched.
			e.want(t, e.call(t, "POST", "refresh", rtJSON("refresh_token", a.Refresh), ""), http.StatusOK)
		}
	})
}
