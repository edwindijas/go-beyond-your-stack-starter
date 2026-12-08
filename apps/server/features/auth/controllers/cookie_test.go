package controllers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/services"
)

// cookieStubService implements AuthServicer. Only SignOut is exercised.
type cookieStubService struct{ signOutErr error }

func (cookieStubService) SignUp(context.Context, services.SignUpInput) (services.AuthResult, error) {
	return services.AuthResult{}, nil
}

func (cookieStubService) SignIn(context.Context, services.SignInInput) (services.AuthResult, error) {
	return services.AuthResult{}, nil
}

func (cookieStubService) Refresh(context.Context, string) (services.AuthResult, error) {
	return services.AuthResult{}, nil
}

func (s cookieStubService) SignOut(context.Context, string, string, bool) error { return s.signOutErr }

func (cookieStubService) Me(context.Context, string) (repositories.User, error) {
	return repositories.User{}, nil
}
func (cookieStubService) ForgotPassword(context.Context, string) error        { return nil }
func (cookieStubService) ResetPassword(context.Context, string, string) error { return nil }
func (cookieStubService) ChangePassword(context.Context, string, string, string) (services.AuthResult, error) {
	return services.AuthResult{}, nil
}

type cookieStubVerifier struct{}

func (cookieStubVerifier) VerifyAccessToken(string) (string, error) { return "user-1", nil }

func cookieFromRecorder(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	var found *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == middleware.AccessCookieName {
			if found != nil {
				t.Fatalf("more than one %s cookie set", middleware.AccessCookieName)
			}
			found = c
		}
	}
	if found == nil {
		t.Fatalf("no %s cookie in response", middleware.AccessCookieName)
	}
	return found
}

func TestCookieSetAccessCookieAttributes(t *testing.T) {
	for _, secure := range []bool{true, false} {
		rec := httptest.NewRecorder()
		setAccessCookie(rec, "tok", 30*time.Minute, secure)
		c := cookieFromRecorder(t, rec)

		if c.Value != "tok" {
			t.Errorf("secure=%v: value = %q, want tok", secure, c.Value)
		}
		if !c.HttpOnly {
			t.Errorf("secure=%v: HttpOnly = false", secure)
		}
		if c.SameSite != http.SameSiteLaxMode {
			t.Errorf("secure=%v: SameSite = %v, want Lax", secure, c.SameSite)
		}
		if c.Path != "/" {
			t.Errorf("secure=%v: Path = %q, want /", secure, c.Path)
		}
		if c.Secure != secure {
			t.Errorf("Secure = %v, want %v", c.Secure, secure)
		}
		if c.MaxAge != 1800 {
			t.Errorf("secure=%v: MaxAge = %d, want 1800", secure, c.MaxAge)
		}
	}
}

func TestCookieSetAccessCookieSecureFlagInHeader(t *testing.T) {
	for _, secure := range []bool{true, false} {
		rec := httptest.NewRecorder()
		setAccessCookie(rec, "tok", time.Hour, secure)
		got := strings.Contains(rec.Header().Get("Set-Cookie"), "; Secure")
		if got != secure {
			t.Errorf("secure=%v: header %q Secure present = %v", secure, rec.Header().Get("Set-Cookie"), got)
		}
	}
}

func TestCookieClearAccessCookieAttributes(t *testing.T) {
	for _, secure := range []bool{true, false} {
		rec := httptest.NewRecorder()
		clearAccessCookie(rec, secure)
		c := cookieFromRecorder(t, rec)

		if c.Value != "" {
			t.Errorf("secure=%v: value = %q, want empty", secure, c.Value)
		}
		if c.MaxAge >= 0 {
			t.Errorf("secure=%v: MaxAge = %d, want < 0", secure, c.MaxAge)
		}
		if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Secure != secure {
			t.Errorf("secure=%v: attributes = %+v", secure, c)
		}
	}
}

func TestCookieSignOutClearsAccessCookie(t *testing.T) {
	for _, secure := range []bool{true, false} {
		ctrl := NewAuthController(cookieStubService{}, secure, time.Hour)
		h := middleware.Authenticate(cookieStubVerifier{})(http.HandlerFunc(ctrl.SignOut))

		req := httptest.NewRequest(http.MethodPost, "/auth/signout", strings.NewReader(`{}`))
		req.Header.Set("Authorization", "Bearer abc")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("secure=%v: status = %d, body %s", secure, rec.Code, rec.Body)
		}
		c := cookieFromRecorder(t, rec)
		if c.MaxAge >= 0 {
			t.Errorf("secure=%v: MaxAge = %d, want < 0", secure, c.MaxAge)
		}
		if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Secure != secure {
			t.Errorf("secure=%v: attributes = %+v", secure, c)
		}
	}
}

func TestCookieSignOutFailureDoesNotClearCookie(t *testing.T) {
	ctrl := NewAuthController(cookieStubService{signOutErr: services.ErrInvalidToken}, false, time.Hour)
	h := middleware.Authenticate(cookieStubVerifier{})(http.HandlerFunc(ctrl.SignOut))

	req := httptest.NewRequest(http.MethodPost, "/auth/signout", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer abc")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if got := rec.Header().Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("unexpected Set-Cookie on failed signout: %v", got)
	}
}
