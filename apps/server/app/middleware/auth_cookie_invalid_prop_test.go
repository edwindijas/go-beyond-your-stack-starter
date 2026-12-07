package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"
)

const cookieInvalidSecret = "cookie-invalid-property-secret"

var cookieInvalidEnc = base64.RawURLEncoding

// cookieInvalidVerifier accepts only HS256 tokens with a valid HMAC, a
// non-empty sub and an exp in the future.
type cookieInvalidVerifier struct{ secret []byte }

func (v cookieInvalidVerifier) VerifyAccessToken(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", errors.New("malformed")
	}
	sig, err := cookieInvalidEnc.DecodeString(parts[2])
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, v.secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return "", errors.New("bad signature")
	}
	raw, err := cookieInvalidEnc.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	var claims struct {
		Sub string `json:"sub"`
		Exp int64  `json:"exp"`
	}
	if err := json.Unmarshal(raw, &claims); err != nil || claims.Sub == "" {
		return "", errors.New("bad claims")
	}
	if time.Now().Unix() >= claims.Exp {
		return "", errors.New("expired")
	}
	return claims.Sub, nil
}

func cookieInvalidToken(secret, sub string, exp int64) string {
	hdr, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	body, _ := json.Marshal(map[string]any{"sub": sub, "exp": exp})
	signing := cookieInvalidEnc.EncodeToString(hdr) + "." + cookieInvalidEnc.EncodeToString(body)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signing))
	return signing + "." + cookieInvalidEnc.EncodeToString(mac.Sum(nil))
}

func cookieInvalidServe(token string) (called bool, code int) {
	h := Authenticate(cookieInvalidVerifier{[]byte(cookieInvalidSecret)})(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: AccessCookieName, Value: token})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return called, rec.Code
}

// Sanity check so the rejection property is not vacuous.
func TestCookieInvalidVerifierAcceptsValidCookie(t *testing.T) {
	tok := cookieInvalidToken(cookieInvalidSecret, "user-1", time.Now().Add(time.Hour).Unix())
	if called, code := cookieInvalidServe(tok); !called || code != http.StatusOK {
		t.Fatalf("valid cookie token rejected: called=%v code=%d", called, code)
	}
}

// Feature: client-auth, Property 4: Invalid cookie token always yields 401
// **Validates: Requirements 2.3**
func TestPropAuthenticateRejectsInvalidCookieToken(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		sub := rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "sub")
		var token string

		switch rapid.IntRange(0, 3).Draw(t, "kind") {
		case 0: // malformed: arbitrary cookie-safe text, never three dotted segments
			token = rapid.StringMatching(`[A-Za-z0-9._~+/=-]{1,80}`).Draw(t, "garbage")
			if strings.Count(token, ".") == 2 {
				token = strings.ReplaceAll(token, ".", "x")
			}
		case 1: // signed with another key
			secret := rapid.StringMatching(`[a-z0-9]{8,40}`).
				Filter(func(s string) bool { return s != cookieInvalidSecret }).Draw(t, "secret")
			token = cookieInvalidToken(secret, sub, time.Now().Add(time.Hour).Unix())
		case 2: // correctly signed but expired
			ago := rapid.Int64Range(1, 10*365*24*3600).Draw(t, "ago")
			token = cookieInvalidToken(cookieInvalidSecret, sub, time.Now().Unix()-ago)
		case 3: // valid token with tampered signature
			parts := strings.Split(cookieInvalidToken(cookieInvalidSecret, sub, time.Now().Add(time.Hour).Unix()), ".")
			forged := rapid.SliceOfN(rapid.Byte(), 32, 32).Draw(t, "sig")
			sig := cookieInvalidEnc.EncodeToString(forged)
			if sig == parts[2] {
				sig = cookieInvalidEnc.EncodeToString(make([]byte, 31))
			}
			token = parts[0] + "." + parts[1] + "." + sig
		}

		called, code := cookieInvalidServe(token)
		if called {
			t.Fatalf("next handler called for cookie %q", token)
		}
		if code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401 for cookie %q", code, token)
		}
	})
}
