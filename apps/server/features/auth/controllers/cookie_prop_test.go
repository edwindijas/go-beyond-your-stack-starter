package controllers

import (
	"net/http/httptest"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
)

// Feature: client-auth, Property 1: Cookie Max-Age matches configured TTL
//
// **Validates: Requirements 1.3**
func TestSetAccessCookieMaxAgeMatchesTTLProp(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		d := time.Duration(rapid.Int64Range(1, int64(time.Duration(1<<62))).Draw(t, "ttl"))
		secure := rapid.Bool().Draw(t, "secure")

		rec := httptest.NewRecorder()
		setAccessCookie(rec, "token", d, secure)

		var found bool
		for _, c := range rec.Result().Cookies() {
			if c.Name != middleware.AccessCookieName {
				continue
			}
			found = true
			if want := int(d.Seconds()); c.MaxAge != want {
				t.Fatalf("ttl=%v: MaxAge = %d, want %d", d, c.MaxAge, want)
			}
		}
		if !found {
			t.Fatalf("ttl=%v: access cookie not set", d)
		}
	})
}
