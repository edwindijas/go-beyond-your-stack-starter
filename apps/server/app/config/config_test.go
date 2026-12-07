package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

const testDatabaseURL = "postgres://user:secretpw@localhost:5432/db"

// testJWTSecret is a valid (32-byte) secret used only by tests.
var testJWTSecret = strings.Repeat("k", 32)

// setAuthEnv gives the test a valid JWT_SECRET and clears the optional auth
// settings, so results do not depend on the developer's environment.
func setAuthEnv(t *testing.T) {
	t.Helper()
	t.Setenv("JWT_SECRET", testJWTSecret)
	for _, name := range []string{
		"ACCESS_TOKEN_TTL", "REFRESH_TOKEN_TTL", "RESET_TOKEN_TTL",
		"BCRYPT_COST", "TRUST_PROXY",
	} {
		t.Setenv(name, "")
	}
}

func baseEnv(t *testing.T) {
	t.Helper()
	setAuthEnv(t)
	t.Setenv("PORT", "3000")
	t.Setenv("DATABASE_URL", testDatabaseURL)
}

func TestNew_AuthDefaults(t *testing.T) {
	baseEnv(t)

	cfg, err := New()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	a := cfg.Auth
	if string(a.JWTSecret) != testJWTSecret {
		t.Errorf("JWTSecret not read from JWT_SECRET")
	}
	if a.AccessTokenTTL != 720*time.Hour {
		t.Errorf("AccessTokenTTL = %v, want 720h", a.AccessTokenTTL)
	}
	if a.RefreshTokenTTL != 168*time.Hour {
		t.Errorf("RefreshTokenTTL = %v, want 168h", a.RefreshTokenTTL)
	}
	if a.ResetTokenTTL != 30*time.Minute {
		t.Errorf("ResetTokenTTL = %v, want 30m", a.ResetTokenTTL)
	}
	if a.BcryptCost != 12 {
		t.Errorf("BcryptCost = %d, want 12", a.BcryptCost)
	}
	if a.TrustProxy {
		t.Error("TrustProxy = true, want false")
	}
}

func TestNew_AuthOverrides(t *testing.T) {
	baseEnv(t)
	t.Setenv("ACCESS_TOKEN_TTL", "5m")
	t.Setenv("REFRESH_TOKEN_TTL", "24h")
	t.Setenv("RESET_TOKEN_TTL", "10m")
	t.Setenv("BCRYPT_COST", "10")
	t.Setenv("TRUST_PROXY", "true")

	cfg, err := New()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	a := cfg.Auth
	if a.AccessTokenTTL != 5*time.Minute || a.RefreshTokenTTL != 24*time.Hour ||
		a.ResetTokenTTL != 10*time.Minute || a.BcryptCost != 10 || !a.TrustProxy {
		t.Fatalf("overrides not applied: %+v", a)
	}
}

func TestNew_AuthInvalidValuesNameVariable(t *testing.T) {
	cases := []struct{ name, value string }{
		{"ACCESS_TOKEN_TTL", "abc"},
		{"ACCESS_TOKEN_TTL", "0s"},
		{"REFRESH_TOKEN_TTL", "-5m"},
		{"RESET_TOKEN_TTL", "soon"},
		{"BCRYPT_COST", "9"},
		{"BCRYPT_COST", "15"},
		{"BCRYPT_COST", "x"},
		{"TRUST_PROXY", "maybe"},
	}
	for _, c := range cases {
		t.Run(c.name+"="+c.value, func(t *testing.T) {
			baseEnv(t)
			t.Setenv(c.name, c.value)

			_, err := New()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), c.name) {
				t.Fatalf("error %q does not name %s", err.Error(), c.name)
			}
			if strings.Contains(err.Error(), testJWTSecret) {
				t.Fatalf("error %q leaks the secret", err.Error())
			}
		})
	}
}

func TestNew_JWTSecretMissingOrShort(t *testing.T) {
	for name, secret := range map[string]string{
		"empty": "",
		"short": strings.Repeat("s", 31),
	} {
		t.Run(name, func(t *testing.T) {
			baseEnv(t)
			t.Setenv("JWT_SECRET", secret)

			_, err := New()
			if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
				t.Fatalf("error %v does not name JWT_SECRET", err)
			}
			if secret != "" && strings.Contains(err.Error(), secret) {
				t.Fatalf("error %q leaks the secret", err.Error())
			}
		})
	}
}

func TestNew_JWTSecretUnset(t *testing.T) {
	baseEnv(t)
	if err := os.Unsetenv("JWT_SECRET"); err != nil {
		t.Fatal(err)
	}

	_, err := New()
	if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("error %v does not name JWT_SECRET", err)
	}
}

func TestNew_DefaultPortWhenUnset(t *testing.T) {
	setAuthEnv(t)
	t.Setenv("DATABASE_URL", testDatabaseURL)
	t.Setenv("PORT", "")

	cfg, err := New()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("Port = %q, want %q", cfg.Port, "8080")
	}
}

func TestNew_ValidPort(t *testing.T) {
	setAuthEnv(t)
	t.Setenv("DATABASE_URL", testDatabaseURL)
	t.Setenv("PORT", "3000")

	cfg, err := New()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "3000" {
		t.Fatalf("Port = %q, want %q", cfg.Port, "3000")
	}
}

func TestNew_InvalidPort(t *testing.T) {
	setAuthEnv(t)
	t.Setenv("DATABASE_URL", testDatabaseURL)
	t.Setenv("PORT", "abc")

	_, err := New()
	if err == nil {
		t.Fatal("expected error for invalid PORT, got nil")
	}
	if !strings.Contains(err.Error(), "PORT") {
		t.Fatalf("error %q does not name PORT", err.Error())
	}
}

func TestNew_ReadsDatabaseURL(t *testing.T) {
	setAuthEnv(t)
	t.Setenv("PORT", "3000")
	t.Setenv("DATABASE_URL", testDatabaseURL)

	cfg, err := New()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DatabaseURL != testDatabaseURL {
		t.Fatalf("DatabaseURL = %q, want %q", cfg.DatabaseURL, testDatabaseURL)
	}
}

func TestNew_DatabaseURLEmpty(t *testing.T) {
	setAuthEnv(t)
	t.Setenv("PORT", "3000")
	t.Setenv("DATABASE_URL", "")

	_, err := New()
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("error %v does not name DATABASE_URL", err)
	}
}

func TestNew_DatabaseURLInvalidOmitsValue(t *testing.T) {
	setAuthEnv(t)
	t.Setenv("PORT", "3000")
	bad := "postgres://user:secretpw@localhost:notaport/db"
	t.Setenv("DATABASE_URL", bad)

	_, err := New()
	if err == nil {
		t.Fatal("expected error for invalid DATABASE_URL, got nil")
	}
	if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("error %q does not name DATABASE_URL", err.Error())
	}
	if strings.Contains(err.Error(), "secretpw") || strings.Contains(err.Error(), bad) {
		t.Fatalf("error %q leaks the value", err.Error())
	}
}

func TestNew_DatabaseURLUnset(t *testing.T) {
	setAuthEnv(t)
	t.Setenv("PORT", "3000")
	// Register restoration, then truly unset the variable.
	t.Setenv("DATABASE_URL", "x")
	if err := os.Unsetenv("DATABASE_URL"); err != nil {
		t.Fatal(err)
	}

	_, err := New()
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("error %v does not name DATABASE_URL", err)
	}
}

func TestNew_DatabaseURLMalformedVariants(t *testing.T) {
	setAuthEnv(t)
	t.Setenv("PORT", "3000")
	for _, bad := range []string{
		"postgres://user:secretpw@local host:5432/db",
		"postgres://user:secretpw@localhost:5432/db?sslmode=bogus-secretpw",
		"://secretpw",
	} {
		t.Run(bad, func(t *testing.T) {
			t.Setenv("DATABASE_URL", bad)
			_, err := New()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), "DATABASE_URL") {
				t.Fatalf("error %q does not name DATABASE_URL", err.Error())
			}
			if strings.Contains(err.Error(), "secretpw") || strings.Contains(err.Error(), bad) {
				t.Fatalf("error %q leaks the value", err.Error())
			}
		})
	}
}
