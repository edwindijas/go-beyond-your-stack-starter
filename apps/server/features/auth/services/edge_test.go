package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/password"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/token"
)

// edgeSpyHasher counts Verify calls and delegates to a real hasher.
type edgeSpyHasher struct {
	PasswordHasher
	verifyCalls int
}

func (h *edgeSpyHasher) Verify(hash, plain string) bool {
	h.verifyCalls++
	return h.PasswordHasher.Verify(hash, plain)
}

// edgeLeakyMailer fails with an error that embeds the raw token it received.
type edgeLeakyMailer struct{ raw string }

func (m *edgeLeakyMailer) SendPasswordReset(_ context.Context, _, _, raw string) error {
	m.raw = raw
	return fmt.Errorf("smtp rejected body containing %s", raw)
}

// edgeCaptureLogs routes the slog default logger to a buffer for the test.
func edgeCaptureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

// Validates: Requirements 9.4
func TestEdgeSignInUnknownEmailStillVerifiesHash(t *testing.T) {
	clock := func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	spy := &edgeSpyHasher{PasswordHasher: password.NewHasher(4)}
	svc := NewAuthService(
		fakerepo.New(),
		spy,
		token.NewIssuer([]byte("test-secret-test-secret-test-secret"), 15*time.Minute, clock),
		&recoveryMailer{},
		clock,
		Config{RefreshTokenTTL: 24 * time.Hour, ResetTokenTTL: 30 * time.Minute, BcryptCost: 4},
	)
	_, err := svc.SignIn(context.Background(), SignInInput{Email: "nobody@example.com", Password: "whatever pass"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("got %v", err)
	}
	if spy.verifyCalls != 1 {
		t.Fatalf("Verify calls = %d, want 1", spy.verifyCalls)
	}
}

// Validates: Requirements 14.3, 14.9
func TestEdgeForgotPasswordMailerFailureDoesNotLogRawToken(t *testing.T) {
	buf := edgeCaptureLogs(t)
	svc, repo, _, _ := newRecoveryService(t)
	m := &edgeLeakyMailer{}
	svc.mailer = m
	signed := recoverySignUp(t, svc)

	if err := svc.ForgotPassword(context.Background(), "ada@example.com"); err != nil {
		t.Fatalf("mailer error must not surface: %v", err)
	}
	if m.raw == "" || len(repo.ResetTokens()) != 1 {
		t.Fatal("mailer was not called or token not stored")
	}
	out := buf.String()
	if out == "" {
		t.Fatal("expected the mailer failure to be logged")
	}
	if bytes.Contains(buf.Bytes(), []byte(m.raw)) {
		t.Fatalf("raw reset token in logs: %s", out)
	}
	if bytes.Contains(buf.Bytes(), []byte(signed.RefreshToken)) {
		t.Fatalf("raw refresh token in logs: %s", out)
	}
}

// Validates: Requirements 14.9
func TestEdgeFailingFlowsDoNotLogTokens(t *testing.T) {
	buf := edgeCaptureLogs(t)
	svc, repo, m, _ := newRecoveryService(t)
	ctx := context.Background()
	signed := recoverySignUp(t, svc)

	if err := svc.ForgotPassword(ctx, "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	reset := m.calls[0]

	// Failing store, failing lookup, bad reset, rejected refresh.
	repo.SetError("CreatePasswordResetToken", errors.New("db down"))
	_ = svc.ForgotPassword(ctx, "ada@example.com")
	repo.SetError("CreatePasswordResetToken", nil)
	repo.SetError("GetByEmail", errors.New("db down"))
	_ = svc.ForgotPassword(ctx, "ada@example.com")
	repo.SetError("GetByEmail", nil)
	_ = svc.ResetPassword(ctx, reset, "short")
	_ = svc.ResetPassword(ctx, "unknown-token-value", "brand new pass")
	repo.SetError("RevokeAllUserRefreshTokens", errors.New("db down"))
	_ = svc.ResetPassword(ctx, reset, "brand new pass")
	repo.SetError("RevokeAllUserRefreshTokens", nil)
	if err := svc.ResetPassword(ctx, reset, "brand new pass"); err != nil {
		t.Fatal(err)
	}
	_, _ = svc.Refresh(ctx, signed.RefreshToken) // revoked by the reset
	_, _ = svc.Refresh(ctx, "unknown-refresh-token")

	out := buf.Bytes()
	for name, secret := range map[string]string{
		"reset token":     reset,
		"refresh token":   signed.RefreshToken,
		"unknown reset":   "unknown-token-value",
		"unknown refresh": "unknown-refresh-token",
	} {
		if bytes.Contains(out, []byte(secret)) {
			t.Fatalf("%s found in logs: %s", name, out)
		}
	}
}
