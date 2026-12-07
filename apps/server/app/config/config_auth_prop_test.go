package config

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"
)

var authPropVars = []string{
	"JWT_SECRET", "ACCESS_TOKEN_TTL", "REFRESH_TOKEN_TTL", "RESET_TOKEN_TTL",
	"BCRYPT_COST", "TRUST_PROXY",
}

// authPropSet sets the given variables (rapid.T has no Setenv). The outer
// test calls baseEnv first, which registers cleanup that restores the
// original values of every variable touched here.
func authPropSet(vals map[string]string) {
	for _, name := range authPropVars {
		if err := os.Setenv(name, vals[name]); err != nil {
			panic(err)
		}
	}
}

func authPropValidSecret() *rapid.Generator[string] {
	return rapid.StringMatching(`[A-Za-z0-9]{32,80}`)
}

// authPropShortSecret avoids letters and digits so the value cannot match
// text in an error message by accident; empty is included.
func authPropShortSecret() *rapid.Generator[string] {
	return rapid.StringMatching(`[!#%&*+=~^|]{0,31}`)
}

func authPropValidDuration() *rapid.Generator[string] {
	return rapid.Custom(func(t *rapid.T) string {
		n := rapid.IntRange(1, 1000).Draw(t, "n")
		unit := rapid.SampledFrom([]string{"s", "m", "h"}).Draw(t, "unit")
		return strconv.Itoa(n) + unit
	})
}

func authPropInvalidDuration() *rapid.Generator[string] {
	return rapid.OneOf(
		rapid.StringMatching(`[a-z]{1,8}`),
		rapid.Map(rapid.IntRange(0, 1000), func(n int) string { return "-" + strconv.Itoa(n) + "s" }),
		rapid.SampledFrom([]string{"0s", "0", "0m", "1x", "5 m"}),
	)
}

var authPropBools = map[string]bool{
	"1": true, "t": true, "T": true, "TRUE": true, "true": true, "True": true,
	"0": false, "f": false, "F": false, "FALSE": false, "false": false, "False": false,
}

func authPropInvalidBool() *rapid.Generator[string] {
	return rapid.StringMatching(`[a-z]{2,8}`).Filter(func(s string) bool {
		_, ok := authPropBools[s]
		return !ok
	})
}

func authPropInvalidCost() *rapid.Generator[string] {
	return rapid.OneOf(
		rapid.Map(rapid.IntRange(-1000, 9), strconv.Itoa),
		rapid.Map(rapid.IntRange(15, 1000), strconv.Itoa),
		rapid.StringMatching(`[a-z]{1,6}`),
		rapid.SampledFrom([]string{"12.5", "1e1", "0x0c"}),
	)
}

// Feature: user-auth-and-skills, Property 18: Auth configuration validation
// **Validates: Requirements 6.2, 6.4**
func TestProp_AuthConfig_JWTSecretLength(t *testing.T) {
	baseEnv(t)
	rapid.Check(t, func(rt *rapid.T) {
		secret := rapid.OneOf(authPropShortSecret(), authPropValidSecret()).Draw(rt, "secret")
		authPropSet(map[string]string{"JWT_SECRET": secret})

		cfg, err := New()
		if len(secret) < 32 {
			if err == nil {
				rt.Fatalf("secret of %d bytes accepted", len(secret))
			}
			if !strings.Contains(err.Error(), "JWT_SECRET") {
				rt.Fatalf("error %q does not name JWT_SECRET", err)
			}
			if secret != "" && strings.Contains(err.Error(), secret) {
				rt.Fatalf("error %q leaks the secret", err)
			}
			return
		}
		if err != nil {
			rt.Fatalf("valid secret rejected: %v", err)
		}
		if string(cfg.Auth.JWTSecret) != secret {
			rt.Fatalf("JWTSecret not applied")
		}
	})
}

// Feature: user-auth-and-skills, Property 18: Auth configuration validation
// **Validates: Requirements 6.2, 6.4**
func TestProp_AuthConfig_InvalidOptionalSettings(t *testing.T) {
	baseEnv(t)
	rapid.Check(t, func(rt *rapid.T) {
		secret := authPropValidSecret().Draw(rt, "secret")
		name := rapid.SampledFrom([]string{
			"ACCESS_TOKEN_TTL", "REFRESH_TOKEN_TTL", "RESET_TOKEN_TTL",
			"BCRYPT_COST", "TRUST_PROXY",
		}).Draw(rt, "variable")
		var value string
		switch name {
		case "BCRYPT_COST":
			value = authPropInvalidCost().Draw(rt, "value")
		case "TRUST_PROXY":
			value = authPropInvalidBool().Draw(rt, "value")
		default:
			value = authPropInvalidDuration().Draw(rt, "value")
		}
		authPropSet(map[string]string{"JWT_SECRET": secret, name: value})

		_, err := New()
		if err == nil {
			rt.Fatalf("%s=%q accepted", name, value)
		}
		if !strings.Contains(err.Error(), name) {
			rt.Fatalf("error %q does not name %s", err, name)
		}
		if strings.Contains(err.Error(), secret) {
			rt.Fatalf("error %q leaks the secret", err)
		}
	})
}

// Feature: user-auth-and-skills, Property 18: Auth configuration validation
// **Validates: Requirements 6.2, 6.4**
func TestProp_AuthConfig_ValidOptionalSettingsApplied(t *testing.T) {
	baseEnv(t)
	boolKeys := make([]string, 0, len(authPropBools))
	for k := range authPropBools {
		boolKeys = append(boolKeys, k)
	}
	// Map iteration order is random; sort for a stable generator.
	for i := range boolKeys {
		for j := i + 1; j < len(boolKeys); j++ {
			if boolKeys[j] < boolKeys[i] {
				boolKeys[i], boolKeys[j] = boolKeys[j], boolKeys[i]
			}
		}
	}
	rapid.Check(t, func(rt *rapid.T) {
		secret := authPropValidSecret().Draw(rt, "secret")
		access := authPropValidDuration().Draw(rt, "access")
		refresh := authPropValidDuration().Draw(rt, "refresh")
		reset := authPropValidDuration().Draw(rt, "reset")
		cost := rapid.IntRange(10, 14).Draw(rt, "cost")
		proxy := rapid.SampledFrom(boolKeys).Draw(rt, "proxy")
		authPropSet(map[string]string{
			"JWT_SECRET":        secret,
			"ACCESS_TOKEN_TTL":  access,
			"REFRESH_TOKEN_TTL": refresh,
			"RESET_TOKEN_TTL":   reset,
			"BCRYPT_COST":       strconv.Itoa(cost),
			"TRUST_PROXY":       proxy,
		})

		cfg, err := New()
		if err != nil {
			rt.Fatalf("valid settings rejected: %v", err)
		}
		a := cfg.Auth
		wantDur := func(s string) time.Duration {
			d, perr := time.ParseDuration(s)
			if perr != nil {
				rt.Fatalf("generator produced bad duration %q", s)
			}
			return d
		}
		if a.AccessTokenTTL != wantDur(access) || a.RefreshTokenTTL != wantDur(refresh) ||
			a.ResetTokenTTL != wantDur(reset) {
			rt.Fatalf("durations not applied: %+v", a)
		}
		if a.BcryptCost != cost {
			rt.Fatalf("BcryptCost = %d, want %d", a.BcryptCost, cost)
		}
		if a.TrustProxy != authPropBools[proxy] {
			rt.Fatalf("TrustProxy = %v for %q", a.TrustProxy, proxy)
		}
		if string(a.JWTSecret) != secret {
			rt.Fatalf("JWTSecret not applied")
		}
	})
}
