package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"pgregory.net/rapid"
)

// bearerWinsVerifier accepts only the tokens in its map.
type bearerWinsVerifier map[string]string

func (v bearerWinsVerifier) VerifyAccessToken(token string) (string, error) {
	if id, ok := v[token]; ok {
		return id, nil
	}
	return "", errors.New("unknown token")
}

// Property 3: Bearer always wins over cookie.
//
// **Validates: Requirements 2.2**
func TestPropBearerAlwaysWinsOverCookie(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		tokenGen := rapid.StringMatching(`[A-Za-z0-9_-]{8,64}`)
		userGen := rapid.StringMatching(`[a-z0-9-]{1,36}`)
		tokenA := tokenGen.Draw(t, "tokenA")
		tokenB := tokenGen.Filter(func(s string) bool { return s != tokenA }).Draw(t, "tokenB")
		userX := userGen.Draw(t, "userX")
		userY := userGen.Filter(func(s string) bool { return s != userX }).Draw(t, "userY")

		verifier := bearerWinsVerifier{tokenA: userX, tokenB: userY}

		var gotUser string
		var gotOK, viaCookie bool
		h := Authenticate(verifier)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotUser, gotOK = UserIDFromContext(r.Context())
			viaCookie = AuthenticatedViaCookie(r.Context())
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+tokenA)
		req.AddCookie(&http.Cookie{Name: AccessCookieName, Value: tokenB})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if !gotOK || gotUser != userX {
			t.Fatalf("user = %q (ok=%v), want %q", gotUser, gotOK, userX)
		}
		if viaCookie {
			t.Fatal("request marked as authenticated via cookie, want Bearer")
		}
	})
}
