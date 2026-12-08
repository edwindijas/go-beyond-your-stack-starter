package llm

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestNewModel(t *testing.T) {
	tests := []struct {
		name    string
		cfg     LLMConfig
		wantErr error
	}{
		{"openai-compat with key", LLMConfig{Provider: "openai-compat", BaseURL: "https://api.openai.com/v1", APIKey: "k", Model: "gpt-4o"}, nil},
		{"empty provider defaults to openai-compat", LLMConfig{BaseURL: "http://localhost:11434/v1", Model: "llama3"}, nil},
		{"local model with none key", LLMConfig{Provider: "openai-compat", BaseURL: "http://localhost:1234/v1", APIKey: "none", Model: "m"}, nil},
		{"provider is case and alias tolerant", LLMConfig{Provider: " OpenAI_Compat ", BaseURL: "http://localhost/v1", Model: "m"}, nil},
		{"anthropic default endpoint", LLMConfig{Provider: "anthropic", APIKey: "k", Model: "claude-sonnet-4-20250514"}, nil},
		{"anthropic custom endpoint", LLMConfig{Provider: "Anthropic", BaseURL: "https://proxy.example.com", APIKey: "k", Model: "m"}, nil},
		{"gemini default endpoint", LLMConfig{Provider: "gemini", APIKey: "k", Model: "gemini-2.0-flash"}, nil},
		{"google alias", LLMConfig{Provider: "google", APIKey: "k", Model: "gemini-2.0-flash"}, nil},
		{"missing model", LLMConfig{Provider: "anthropic", APIKey: "k"}, ErrModelRequired},
		{"blank model", LLMConfig{Provider: "anthropic", Model: "   "}, ErrModelRequired},
		{"unknown provider", LLMConfig{Provider: "cohere", Model: "m"}, ErrUnknownProvider},
		{"openai-compat needs base URL", LLMConfig{Provider: "openai-compat", Model: "m"}, ErrBaseURLRequired},
		{"relative base URL", LLMConfig{Provider: "anthropic", BaseURL: "api.example.com", Model: "m"}, ErrInvalidBaseURL},
		{"non-http base URL", LLMConfig{Provider: "gemini", BaseURL: "ftp://example.com", Model: "m"}, ErrInvalidBaseURL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := NewModel(tt.cfg)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				if m != nil {
					t.Fatalf("model = %v, want nil on error", m)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got, want := m.ModelID(), strings.TrimSpace(tt.cfg.Model); got != want {
				t.Fatalf("ModelID = %q, want %q", got, want)
			}
		})
	}
}

func TestNewModelErrorsDoNotLeakSecrets(t *testing.T) {
	const key, url = "sk-secret-key-123", "ftp://user:pass@host"
	for _, cfg := range []LLMConfig{
		{Provider: "nope", APIKey: key, BaseURL: url, Model: "m"},
		{Provider: "gemini", APIKey: key, BaseURL: url, Model: "m"},
		{Provider: "openai-compat", APIKey: key, Model: "m"},
	} {
		_, err := NewModel(cfg)
		if err == nil {
			t.Fatal("expected an error")
		}
		if strings.Contains(err.Error(), key) || strings.Contains(err.Error(), "pass@") {
			t.Fatalf("error leaks configuration: %v", err)
		}
	}
}

func TestConfigStringRedacts(t *testing.T) {
	cfg := LLMConfig{Provider: "anthropic", BaseURL: "https://u:p@h", APIKey: "sk-secret", Model: "claude"}
	for _, s := range []string{cfg.String(), fmt.Sprintf("%v", cfg), fmt.Sprintf("%+v", cfg), fmt.Sprintf("%#v", cfg)} {
		if strings.Contains(s, "sk-secret") || strings.Contains(s, "u:p@h") {
			t.Fatalf("leaks configuration: %q", s)
		}
	}
	if got := cfg.String(); got != "provider=anthropic model=claude" {
		t.Fatalf("String = %q", got)
	}
}

func TestConfigFromEnv(t *testing.T) {
	t.Setenv("LLM_PROVIDER", "gemini")
	t.Setenv("LLM_BASE_URL", "https://example.com")
	t.Setenv("LLM_API_KEY", "k")
	t.Setenv("LLM_MODEL", "m")
	got := ConfigFromEnv()
	if got != (LLMConfig{Provider: "gemini", BaseURL: "https://example.com", APIKey: "k", Model: "m"}) {
		t.Fatalf("ConfigFromEnv = %#v", got)
	}
	if !got.Configured() {
		t.Fatal("Configured = false")
	}
	t.Setenv("LLM_MODEL", "")
	if ConfigFromEnv().Configured() {
		t.Fatal("empty model must not be configured")
	}
}
