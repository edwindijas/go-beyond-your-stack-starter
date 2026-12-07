package config

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// portPropSetEnv sets PORT for the duration of one rapid iteration and
// restores the previous state afterwards. rapid.T is not a testing.T, so
// t.Setenv cannot be used inside the check function.
func portPropSetEnv(value string) (restore func()) {
	prev, had := os.LookupEnv("PORT")
	if err := os.Setenv("PORT", value); err != nil {
		panic(err)
	}
	return func() {
		if had {
			_ = os.Setenv("PORT", prev)
		} else {
			_ = os.Unsetenv("PORT")
		}
	}
}

// portPropIsValid is an independent oracle: a non-empty, digits-only string
// whose integer value lies in [1, 65535].
func portPropIsValid(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	n, err := strconv.Atoi(s)
	return err == nil && n >= 1 && n <= 65535
}

// portPropGen mixes valid ports, out-of-range integers and arbitrary strings.
func portPropGen() *rapid.Generator[string] {
	return rapid.OneOf(
		rapid.Map(rapid.IntRange(1, 65535), strconv.Itoa),
		rapid.Map(rapid.IntRange(-100000, 0), strconv.Itoa),
		rapid.Map(rapid.IntRange(65536, 10000000), strconv.Itoa),
		rapid.StringMatching(`[0-9]{1,30}`),
		rapid.StringMatching(`[ +\-0-9a-z.]{1,8}`),
		rapid.String(),
	).Filter(func(s string) bool {
		// Empty means "use default"; NUL cannot appear in env values.
		return s != "" && !strings.ContainsRune(s, 0)
	})
}

// Feature: go-feature-based-backend-init, Property 6: Config classifies PORT by validity
// **Validates: Requirements 5.3, 5.4**
func TestProp_ConfigClassifiesPortByValidity(t *testing.T) {
	setAuthEnv(t)
	t.Setenv("DATABASE_URL", "postgres://user:pw@localhost:5432/db")
	rapid.Check(t, func(rt *rapid.T) {
		port := portPropGen().Draw(rt, "port")

		restore := portPropSetEnv(port)
		defer restore()

		cfg, err := New()
		if portPropIsValid(port) {
			if err != nil {
				rt.Fatalf("PORT=%q: expected success, got error: %v", port, err)
			}
			if cfg.Port != port {
				rt.Fatalf("PORT=%q: Config.Port = %q, want %q", port, cfg.Port, port)
			}
			return
		}
		if err == nil {
			rt.Fatalf("PORT=%q: expected error, got Config %+v", port, cfg)
		}
		if !strings.Contains(err.Error(), "PORT") {
			rt.Fatalf("PORT=%q: error %q does not name PORT", port, err.Error())
		}
	}) // rapid runs 100 iterations by default (-rapid.checks)
}
