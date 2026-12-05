package config

import (
	"os"
	"strings"
	"testing"
)

const testDatabaseURL = "postgres://user:secretpw@localhost:5432/db"

func TestNew_DefaultPortWhenUnset(t *testing.T) {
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
	t.Setenv("PORT", "3000")
	t.Setenv("DATABASE_URL", "")

	_, err := New()
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("error %v does not name DATABASE_URL", err)
	}
}

func TestNew_DatabaseURLInvalidOmitsValue(t *testing.T) {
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
