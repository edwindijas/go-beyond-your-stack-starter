package config

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// cookiePropInvalidBool draws non-empty strings that strconv.ParseBool
// rejects. Empty is excluded because it means "unset" (default false), and
// NUL bytes are excluded because the OS cannot store them in the environment.
func cookiePropInvalidBool() *rapid.Generator[string] {
	return rapid.String().Filter(func(s string) bool {
		if s == "" || strings.ContainsRune(s, 0) {
			return false
		}
		_, err := strconv.ParseBool(s)
		return err != nil
	})
}

// Feature: client-auth, Property 2: Invalid COOKIE_SECURE always fails config load
// **Validates: Requirements 1.5**
func TestProp_AuthConfig_InvalidCookieSecure(t *testing.T) {
	setAuthEnv(t)
	// Registers cleanup so the value set inside the property is restored.
	t.Setenv("COOKIE_SECURE", "")
	rapid.Check(t, func(rt *rapid.T) {
		value := cookiePropInvalidBool().Draw(rt, "value")
		if err := os.Setenv("COOKIE_SECURE", value); err != nil {
			rt.Fatalf("setenv: %v", err)
		}

		_, err := loadAuth()
		if err == nil {
			rt.Fatalf("COOKIE_SECURE=%q accepted", value)
		}
		if !strings.Contains(err.Error(), "COOKIE_SECURE") {
			rt.Fatalf("error %q does not name COOKIE_SECURE", err)
		}
	})
}
