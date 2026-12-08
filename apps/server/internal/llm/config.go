// Package llm initialises a language model from environment settings and
// wraps it in a small service that features can reuse. It knows nothing about
// the learning assistant or any other feature.
package llm

import (
	"os"
	"strings"
)

// Provider names accepted in LLM_PROVIDER.
const (
	ProviderOpenAICompat = "openai-compat"
	ProviderAnthropic    = "anthropic"
	ProviderGemini       = "gemini"
)

// LLMConfig selects and configures one language model.
type LLMConfig struct {
	// Provider is one of openai-compat, anthropic or gemini. Empty means
	// openai-compat.
	Provider string
	// BaseURL is the API endpoint. Required for openai-compat. Optional for the
	// other providers, which have a default endpoint.
	BaseURL string
	// APIKey authenticates requests. It may be empty or "none" for local models.
	APIKey string
	// Model is the exact model identifier. An empty Model means the LLM is not
	// configured.
	Model string
}

// ConfigFromEnv reads LLM_PROVIDER, LLM_BASE_URL, LLM_API_KEY and LLM_MODEL.
// It does not validate them; NewModel does.
func ConfigFromEnv() LLMConfig {
	return LLMConfig{
		Provider: os.Getenv("LLM_PROVIDER"),
		BaseURL:  os.Getenv("LLM_BASE_URL"),
		APIKey:   os.Getenv("LLM_API_KEY"),
		Model:    os.Getenv("LLM_MODEL"),
	}
}

// Configured reports whether a model identifier is set. A deployment without
// one runs with the LLM features switched off.
func (c LLMConfig) Configured() bool {
	return strings.TrimSpace(c.Model) != ""
}

// String describes the configuration without the API key or the base URL,
// which may carry credentials. It is safe to log.
func (c LLMConfig) String() string {
	return "provider=" + normalizeProvider(c.Provider) + " model=" + strings.TrimSpace(c.Model)
}

// GoString keeps the API key out of %#v output.
func (c LLMConfig) GoString() string { return "llm.LLMConfig{" + c.String() + "}" }

// hasAPIKey reports whether the key is a real credential. Empty and "none"
// (any case) mean there is no key, as for local models.
func (c LLMConfig) hasAPIKey() bool {
	k := strings.TrimSpace(c.APIKey)
	return k != "" && !strings.EqualFold(k, "none")
}

// normalizeProvider lower-cases the name, maps the common aliases to the
// canonical names and defaults to openai-compat.
func normalizeProvider(p string) string {
	p = strings.ToLower(strings.TrimSpace(p))
	p = strings.NewReplacer("_", "-", " ", "-").Replace(p)
	switch p {
	case "", "openai-compat", "openai-compatible", "openai", "compat":
		return ProviderOpenAICompat
	case "anthropic", "claude":
		return ProviderAnthropic
	case "gemini", "google":
		return ProviderGemini
	}
	return p
}
