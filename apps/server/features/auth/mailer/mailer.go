// Package mailer defines how password reset tokens are handed to a delivery
// channel. No mail provider is in scope, so the default implementation only
// logs the recipient's user id.
package mailer

import (
	"context"
	"log/slog"
)

// Mailer delivers a raw password reset token to a user.
type Mailer interface {
	SendPasswordReset(ctx context.Context, userID, email, rawToken string) error
}

// LogMailer is the default Mailer. It does not send email. It logs only the
// user id and never the email address or the token.
type LogMailer struct {
	logger *slog.Logger
}

// NewLogMailer returns a LogMailer that writes to logger. A nil logger uses
// slog.Default().
func NewLogMailer(logger *slog.Logger) *LogMailer {
	if logger == nil {
		logger = slog.Default()
	}
	return &LogMailer{logger: logger}
}

// SendPasswordReset records that a reset was requested for userID.
func (m *LogMailer) SendPasswordReset(ctx context.Context, userID, _, _ string) error {
	m.logger.InfoContext(ctx, "password reset requested", slog.String("user_id", userID))
	return nil
}

var _ Mailer = (*LogMailer)(nil)
