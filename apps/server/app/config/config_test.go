package config

import (
	"strings"
	"testing"
)

func TestNew_DefaultPortWhenUnset(t *testing.T) {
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
	t.Setenv("PORT", "abc")

	_, err := New()
	if err == nil {
		t.Fatal("expected error for invalid PORT, got nil")
	}
	if !strings.Contains(err.Error(), "PORT") {
		t.Fatalf("error %q does not name PORT", err.Error())
	}
}
