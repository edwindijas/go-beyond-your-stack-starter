package mailer

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestLogMailerLogsOnlyUserID(t *testing.T) {
	var buf bytes.Buffer
	m := NewLogMailer(slog.New(slog.NewTextHandler(&buf, nil)))

	const (
		userID = "user-123"
		email  = "someone@example.com"
		token  = "super-secret-raw-token"
	)
	if err := m.SendPasswordReset(context.Background(), userID, email, token); err != nil {
		t.Fatalf("SendPasswordReset: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, userID) {
		t.Errorf("log %q missing user id", out)
	}
	if strings.Contains(out, token) || strings.Contains(out, email) {
		t.Errorf("log %q leaks token or email", out)
	}
}
