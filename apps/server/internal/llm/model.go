package llm

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/zendev-sh/goai/provider"
	"github.com/zendev-sh/goai/provider/anthropic"
	"github.com/zendev-sh/goai/provider/compat"
	"github.com/zendev-sh/goai/provider/google"
)

// Errors returned by NewModel. None of them carries the API key or base URL.
var (
	// ErrModelRequired means LLM_MODEL is empty.
	ErrModelRequired = errors.New("llm: model identifier is required")
	// ErrUnknownProvider means LLM_PROVIDER is not a supported provider.
	ErrUnknownProvider = errors.New("llm: unknown provider")
	// ErrBaseURLRequired means the openai-compat provider has no base URL.
	ErrBaseURLRequired = errors.New("llm: base URL is required for the openai-compat provider")
	// ErrInvalidBaseURL means the base URL is not an absolute http(s) URL.
	ErrInvalidBaseURL = errors.New("llm: base URL must be an absolute http or https URL")
)

// NewModel builds the language model that cfg describes. The SDK type is
// provider.LanguageModel from github.com/zendev-sh/goai/provider.
func NewModel(cfg LLMConfig) (provider.LanguageModel, error) {
	modelID := strings.TrimSpace(cfg.Model)
	if modelID == "" {
		return nil, ErrModelRequired
	}
	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL != "" {
		if err := validateBaseURL(baseURL); err != nil {
			return nil, err
		}
	}
	name := normalizeProvider(cfg.Provider)
	switch name {
	case ProviderOpenAICompat:
		if baseURL == "" {
			return nil, ErrBaseURLRequired
		}
		// The compat provider omits the Authorization header without a key,
		// so local servers need no dummy key.
		opts := []compat.Option{compat.WithBaseURL(baseURL)}
		if cfg.hasAPIKey() {
			opts = append(opts, compat.WithAPIKey(strings.TrimSpace(cfg.APIKey)))
		}
		return compat.Chat(modelID, opts...), nil
	case ProviderAnthropic:
		var opts []anthropic.Option
		if baseURL != "" {
			opts = append(opts, anthropic.WithBaseURL(baseURL))
		}
		if cfg.hasAPIKey() {
			opts = append(opts, anthropic.WithAPIKey(strings.TrimSpace(cfg.APIKey)))
		}
		return anthropic.Chat(modelID, opts...), nil
	case ProviderGemini:
		var opts []google.Option
		if baseURL != "" {
			opts = append(opts, google.WithBaseURL(baseURL))
		}
		if cfg.hasAPIKey() {
			opts = append(opts, google.WithAPIKey(strings.TrimSpace(cfg.APIKey)))
		}
		return google.Chat(modelID, opts...), nil
	}
	return nil, fmt.Errorf("%w %q: use %s, %s or %s", ErrUnknownProvider, name,
		ProviderOpenAICompat, ProviderAnthropic, ProviderGemini)
}

// validateBaseURL checks the URL shape. It never echoes the value, which may
// contain credentials.
func validateBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return ErrInvalidBaseURL
	}
	return nil
}
