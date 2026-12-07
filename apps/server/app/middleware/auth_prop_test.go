package middleware

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

const authPropSecret = "test-secret-for-property-four"

var authPropEnc = base64.RawURLEncoding

// authPropVerifier mirrors the HS256 rules of the real token package: three
// segments, header alg exactly HS256, valid HMAC signature, non-empty sub.
type authPropVerifier struct{ secret []byte }

func (v authPropVerifier) VerifyAccessToken(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", errors.New("malformed")
	}
	hdrRaw, err := authPropEnc.DecodeString(parts[0])
	if err != nil {
		return "", err
	}
	var hdr struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(hdrRaw, &hdr); err != nil || hdr.Alg != "HS256" {
		return "", errors.New("bad alg")
	}
	sig, err := authPropEnc.DecodeString(parts[2])
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, v.secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return "", errors.New("bad signature")
	}
	claimsRaw, err := authPropEnc.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	var claims struct {
		Sub string `json:"sub"`
	}
	if err := json.Unmarshal(claimsRaw, &claims); err != nil || claims.Sub == "" {
		return "", errors.New("bad sub")
	}
	return claims.Sub, nil
}

func authPropSign(secret, header, payload string) string {
	signing := authPropEnc.EncodeToString([]byte(header)) + "." + authPropEnc.EncodeToString([]byte(payload))
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signing))
	return signing + "." + authPropEnc.EncodeToString(mac.Sum(nil))
}

func authPropClaims(sub string) string {
	b, _ := json.Marshal(map[string]any{"sub": sub, "exp": 4102444800})
	return string(b)
}

const authPropHS256 = `{"alg":"HS256","typ":"JWT"}`

// Sanity check that the test verifier accepts a well-formed token, so the
// rejection property below is not vacuous.
func TestAuthPropVerifierAcceptsValidToken(t *testing.T) {
	tok := authPropSign(authPropSecret, authPropHS256, authPropClaims("user-1"))
	called := false
	h := Authenticate(authPropVerifier{[]byte(authPropSecret)})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	h.ServeHTTP(httptest.NewRecorder(), req)
	if !called {
		t.Fatal("valid token was rejected")
	}
}

// Feature: user-auth-and-skills, Property 4: Invalid access tokens are rejected
// Validates: Requirements 10.4
func TestPropAuthenticateRejectsInvalidTokens(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		sub := rapid.StringMatching(`[a-f0-9]{8}-[a-f0-9]{4}`).Draw(t, "sub")
		var authHeader string
		set := true

		switch rapid.IntRange(0, 9).Draw(t, "kind") {
		case 0: // missing header
			set = false
		case 1: // wrong scheme with a otherwise valid token
			scheme := rapid.SampledFrom([]string{"Basic", "Token", "Bearer:", "JWT", ""}).Draw(t, "scheme")
			authHeader = scheme + " " + authPropSign(authPropSecret, authPropHS256, authPropClaims(sub))
			if scheme == "" {
				authHeader = authPropSign(authPropSecret, authPropHS256, authPropClaims(sub))
			}
		case 2: // empty bearer token
			authHeader = rapid.SampledFrom([]string{"Bearer", "Bearer ", "Bearer    "}).Draw(t, "empty")
		case 3: // garbage token
			authHeader = "Bearer " + rapid.StringMatching(`[A-Za-z0-9._~+/=-]{1,80}`).Draw(t, "garbage")
			if tok := strings.TrimPrefix(authHeader, "Bearer "); strings.Count(tok, ".") == 2 {
				authHeader = "Bearer " + strings.ReplaceAll(tok, ".", "x")
			}
		case 4: // modified payload, original signature
			valid := strings.Split(authPropSign(authPropSecret, authPropHS256, authPropClaims(sub)), ".")
			other := rapid.StringMatching(`[a-f0-9]{8}-[a-f0-9]{4}`).Filter(func(s string) bool { return s != sub }).Draw(t, "other")
			valid[1] = authPropEnc.EncodeToString([]byte(authPropClaims(other)))
			authHeader = "Bearer " + strings.Join(valid, ".")
		case 5: // modified signature
			valid := strings.Split(authPropSign(authPropSecret, authPropHS256, authPropClaims(sub)), ".")
			orig, _ := authPropEnc.DecodeString(valid[2])
			forged := rapid.SliceOfN(rapid.Byte(), 32, 32).
				Filter(func(b []byte) bool { return !bytes.Equal(b, orig) }).Draw(t, "sig")
			valid[2] = authPropEnc.EncodeToString(forged)
			authHeader = "Bearer " + strings.Join(valid, ".")
		case 6: // wrong secret
			secret := rapid.StringMatching(`[a-z0-9]{8,40}`).
				Filter(func(s string) bool { return s != authPropSecret }).Draw(t, "secret")
			authHeader = "Bearer " + authPropSign(secret, authPropHS256, authPropClaims(sub))
		case 7: // algorithm other than HS256, including none
			alg := rapid.SampledFrom([]string{"none", "None", "HS384", "HS512", "RS256", "ES256", "hs256", ""}).Draw(t, "alg")
			hdr := `{"alg":"` + alg + `","typ":"JWT"}`
			tok := authPropSign(authPropSecret, hdr, authPropClaims(sub))
			if alg == "none" || alg == "None" {
				if rapid.Bool().Draw(t, "emptySig") {
					tok = tok[:strings.LastIndex(tok, ".")+1]
				}
			}
			authHeader = "Bearer " + tok
		case 8: // validly signed but missing or empty sub
			payload := rapid.SampledFrom([]string{
				`{"sub":""}`, `{}`, `{"exp":4102444800}`, `{"sub":null}`, `{"sub":123}`, `[]`, `not-json`,
			}).Draw(t, "payload")
			authHeader = "Bearer " + authPropSign(authPropSecret, authPropHS256, payload)
		case 9: // wrong segment count
			tok := authPropSign(authPropSecret, authPropHS256, authPropClaims(sub))
			parts := strings.Split(tok, ".")
			if rapid.Bool().Draw(t, "dropLast") {
				tok = strings.Join(parts[:2], ".")
			} else {
				tok += ".extra"
			}
			authHeader = "Bearer " + tok
		}

		called := false
		h := Authenticate(authPropVerifier{[]byte(authPropSecret)})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
		}))
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		if set {
			req.Header.Set("Authorization", authHeader)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if called {
			t.Fatalf("next handler called for header %q", authHeader)
		}
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401 for header %q", rec.Code, authHeader)
		}
	})
}
