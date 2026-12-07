package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

const ctPropToken = "cookie-token-1234"

// ctPropChain builds Authenticate + RequireJSONContentType around a handler
// that records whether it was called.
func ctPropChain(called *bool) http.Handler {
	verifier := bearerWinsVerifier{ctPropToken: "user-1"}
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*called = true
		w.WriteHeader(http.StatusOK)
	})
	return Authenticate(verifier)(RequireJSONContentType()(inner))
}

func ctPropRequest(method, contentType string) *http.Request {
	req := httptest.NewRequest(method, "/", nil)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.AddCookie(&http.Cookie{Name: AccessCookieName, Value: ctPropToken})
	return req
}

// ctPropBase returns the media type with any "; ..." suffix removed.
func ctPropBase(v string) string {
	base, _, _ := strings.Cut(v, ";")
	return strings.TrimSpace(base)
}

func ctPropMethod() *rapid.Generator[string] {
	return rapid.SampledFrom([]string{http.MethodPost, http.MethodPut, http.MethodDelete})
}

// ctPropCharset yields "" or a "; charset=..." suffix.
func ctPropCharset() *rapid.Generator[string] {
	return rapid.OneOf(
		rapid.Just(""),
		rapid.StringMatching(`; charset=[A-Za-z0-9-]{1,10}`),
	)
}

// Property 5: Non-JSON content type on a cookie-authenticated write always
// yields 415.
//
// **Validates: Requirements 17.1**
func TestPropNonJSONContentTypeYields415(t *testing.T) {
	notJSON := func(s string) bool {
		return !strings.EqualFold(ctPropBase(s), "application/json")
	}
	ctGen := rapid.OneOf(
		rapid.Just(""),
		rapid.StringMatching(`[a-z]{1,10}/[a-z0-9.+-]{1,10}`).Filter(notJSON),
		rapid.SampledFrom([]string{
			"application/json5", "application/jsonx", "text/json",
			"application/x-www-form-urlencoded", "multipart/form-data",
			"text/plain", "application/xml", "json", "application/",
		}),
		rapid.String().Filter(notJSON),
	)

	rapid.Check(t, func(t *rapid.T) {
		method := ctPropMethod().Draw(t, "method")
		ct := ctGen.Draw(t, "contentType") + ctPropCharset().Draw(t, "charset")

		var called bool
		rec := httptest.NewRecorder()
		ctPropChain(&called).ServeHTTP(rec, ctPropRequest(method, ct))

		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("%s %q: status = %d, want 415", method, ct, rec.Code)
		}
		if called {
			t.Fatalf("%s %q: handler called, want not called", method, ct)
		}
	})
}

// application/json, with or without a charset suffix, passes through.
//
// **Validates: Requirements 17.1**
func TestPropJSONContentTypePasses(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		method := ctPropMethod().Draw(t, "method")
		ct := "application/json" + ctPropCharset().Draw(t, "charset")

		var called bool
		rec := httptest.NewRecorder()
		ctPropChain(&called).ServeHTTP(rec, ctPropRequest(method, ct))

		if rec.Code != http.StatusOK {
			t.Fatalf("%s %q: status = %d, want 200", method, ct, rec.Code)
		}
		if !called {
			t.Fatalf("%s %q: handler not called", method, ct)
		}
	})
}
