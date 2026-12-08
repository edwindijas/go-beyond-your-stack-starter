package llm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zendev-sh/goai"
	"github.com/zendev-sh/goai/provider"
)

// Errors returned by Service.Generate.
var (
	// ErrNotConfigured means no model is configured.
	ErrNotConfigured = errors.New("llm: not configured")
	// ErrInvalidRequest means the request has no usable messages.
	ErrInvalidRequest = errors.New("llm: invalid request")
	// ErrTimeout means the model did not answer in time.
	ErrTimeout = errors.New("llm: request timed out")
	// ErrProvider means the provider call failed. The cause is wrapped for
	// logging and may contain provider text, so do not show it to users.
	ErrProvider = errors.New("llm: provider error")
	// ErrEmptyResponse means the model returned no text.
	ErrEmptyResponse = errors.New("llm: empty response")
)

// Role is the author of a conversation message. The system prompt travels
// separately in Request.System, so a message can never carry the system role.
type Role string

// Roles allowed in Request.Messages.
const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message is one turn of a conversation.
type Message struct {
	Role    Role
	Content string
}

// Request is one generation call. Nothing in it is stored by the service.
type Request struct {
	// System is the system prompt.
	System string
	// Messages is the conversation, oldest first. It must end with a user
	// message.
	Messages []Message
}

const (
	defaultTimeout   = 360 * time.Second
	defaultMaxTokens = 1024
	defaultRetries   = 1
)

// Service generates text with one configured model. It is safe for concurrent
// use and keeps no conversation state.
type Service struct {
	model     provider.LanguageModel
	timeout   time.Duration
	maxTokens int
}

// Option customises a Service.
type Option func(*Service)

// WithTimeout sets the limit for one Generate call.
func WithTimeout(d time.Duration) Option {
	return func(s *Service) {
		if d > 0 {
			s.timeout = d
		}
	}
}

// WithMaxOutputTokens limits the length of a reply.
func WithMaxOutputTokens(n int) Option {
	return func(s *Service) {
		if n > 0 {
			s.maxTokens = n
		}
	}
}

// NewService wraps model. A nil model gives a service that is not enabled:
// every Generate call returns ErrNotConfigured.
func NewService(model provider.LanguageModel, opts ...Option) *Service {
	s := &Service{model: model, timeout: defaultTimeout, maxTokens: defaultMaxTokens}
	for _, o := range opts {
		o(s)
	}
	return s
}

// Enabled reports whether a model is configured.
func (s *Service) Enabled() bool { return s != nil && s.model != nil }

// Generate sends the system prompt and the conversation to the model and
// returns the reply text.
func (s *Service) Generate(ctx context.Context, req Request) (string, error) {
	if !s.Enabled() {
		return "", ErrNotConfigured
	}
	msgs, err := toProviderMessages(req.Messages)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	opts := []goai.Option{
		goai.WithMessages(msgs...),
		goai.WithMaxOutputTokens(s.maxTokens),
		goai.WithMaxRetries(defaultRetries),
	}
	if strings.TrimSpace(req.System) != "" {
		opts = append(opts, goai.WithSystem(req.System))
	}
	res, err := goai.GenerateText(ctx, s.model, opts...)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", fmt.Errorf("%w: %w", ErrTimeout, err)
		}
		if errors.Is(err, context.Canceled) {
			return "", err
		}
		return "", fmt.Errorf("%w: %w", ErrProvider, err)
	}
	text := strings.TrimSpace(res.Text)
	if text == "" {
		return "", ErrEmptyResponse
	}
	return text, nil
}

func toProviderMessages(in []Message) ([]provider.Message, error) {
	if len(in) == 0 || in[len(in)-1].Role != RoleUser {
		return nil, fmt.Errorf("%w: the last message must be from the user", ErrInvalidRequest)
	}
	out := make([]provider.Message, 0, len(in))
	for _, m := range in {
		switch m.Role {
		case RoleUser:
			out = append(out, goai.UserMessage(m.Content))
		case RoleAssistant:
			out = append(out, goai.AssistantMessage(m.Content))
		default:
			return nil, fmt.Errorf("%w: unsupported role %q", ErrInvalidRequest, m.Role)
		}
	}
	return out, nil
}
