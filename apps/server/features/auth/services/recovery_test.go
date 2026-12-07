package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/mailer"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/password"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/token"
)

// recoveryMailer records reset mails.
type recoveryMailer struct {
	calls []string // raw tokens
	err   error
}

func (m *recoveryMailer) SendPasswordReset(_ context.Context, _, _, raw string) error {
	m.calls = append(m.calls, raw)
	return m.err
}

var _ mailer.Mailer = (*recoveryMailer)(nil)

type recoveryClock struct{ now time.Time }

func (c *recoveryClock) Now() time.Time { return c.now }

func newRecoveryService(t *testing.T) (*AuthService, *fakerepo.Repo, *recoveryMailer, *recoveryClock) {
	t.Helper()
	clk := &recoveryClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	repo := fakerepo.New()
	repo.SetClock(clk.Now)
	m := &recoveryMailer{}
	svc := NewAuthService(
		repo,
		password.NewHasher(4),
		token.NewIssuer([]byte("test-secret-test-secret-test-secret"), 15*time.Minute, clk.Now),
		m,
		clk.Now,
		Config{RefreshTokenTTL: 24 * time.Hour, ResetTokenTTL: 30 * time.Minute, BcryptCost: 4},
	)
	return svc, repo, m, clk
}

func recoverySignUp(t *testing.T, svc *AuthService) AuthResult {
	t.Helper()
	res, err := svc.SignUp(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestMe(t *testing.T) {
	svc, repo, _, _ := newRecoveryService(t)
	res := recoverySignUp(t, svc)
	ctx := context.Background()

	u, err := svc.Me(ctx, res.User.ID)
	if err != nil || u.ID != res.User.ID {
		t.Fatalf("Me = %+v, %v", u, err)
	}
	if _, err := svc.Me(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("missing user: %v", err)
	}
	if err := repo.Deactivate(ctx, res.User.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Me(ctx, res.User.ID); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("inactive user: %v", err)
	}
}

func TestForgotPasswordUniformResponse(t *testing.T) {
	svc, repo, m, _ := newRecoveryService(t)
	recoverySignUp(t, svc)
	ctx := context.Background()

	if err := svc.ForgotPassword(ctx, "nobody@example.com"); err != nil {
		t.Fatalf("unknown email: %v", err)
	}
	if len(m.calls) != 0 || len(repo.ResetTokens()) != 0 {
		t.Fatal("unknown email must not create a token or mail")
	}
	if err := svc.ForgotPassword(ctx, "not-an-email"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid email: %v", err)
	}
	if err := svc.ForgotPassword(ctx, "  ADA@example.com "); err != nil {
		t.Fatal(err)
	}
	toks := repo.ResetTokens()
	if len(m.calls) != 1 || len(toks) != 1 {
		t.Fatalf("mails=%d tokens=%d", len(m.calls), len(toks))
	}
	if string(toks[0].TokenHash) != string(token.Hash(m.calls[0])) {
		t.Fatal("stored hash does not match mailed token")
	}
	if want := time.Date(2026, 1, 1, 0, 30, 0, 0, time.UTC); !toks[0].ExpiresAt.Equal(want) {
		t.Fatalf("expiry = %v", toks[0].ExpiresAt)
	}
}

func TestForgotPasswordInactiveUser(t *testing.T) {
	svc, repo, m, _ := newRecoveryService(t)
	res := recoverySignUp(t, svc)
	if err := repo.Deactivate(context.Background(), res.User.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.ForgotPassword(context.Background(), "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	if len(m.calls) != 0 || len(repo.ResetTokens()) != 0 {
		t.Fatal("inactive user must not get a token")
	}
}

func TestForgotPasswordInvalidatesPreviousToken(t *testing.T) {
	svc, _, m, _ := newRecoveryService(t)
	recoverySignUp(t, svc)
	ctx := context.Background()
	for range 2 {
		if err := svc.ForgotPassword(ctx, "ada@example.com"); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.ResetPassword(ctx, m.calls[0], "brand new pass"); !errors.Is(err, ErrInvalidResetToken) {
		t.Fatalf("old token: %v", err)
	}
	if err := svc.ResetPassword(ctx, m.calls[1], "brand new pass"); err != nil {
		t.Fatalf("new token: %v", err)
	}
}

func TestForgotPasswordSwallowsMailerAndRepoErrors(t *testing.T) {
	svc, repo, m, _ := newRecoveryService(t)
	recoverySignUp(t, svc)
	ctx := context.Background()

	m.err = errors.New("smtp down")
	if err := svc.ForgotPassword(ctx, "ada@example.com"); err != nil {
		t.Fatalf("mailer error leaked: %v", err)
	}
	m.err = nil
	repo.SetError("CreatePasswordResetToken", errors.New("db down"))
	if err := svc.ForgotPassword(ctx, "ada@example.com"); err != nil {
		t.Fatalf("repo error leaked: %v", err)
	}
	repo.SetError("CreatePasswordResetToken", nil)
	repo.SetError("GetByEmail", errors.New("db down"))
	if err := svc.ForgotPassword(ctx, "ada@example.com"); err != nil {
		t.Fatalf("lookup error leaked: %v", err)
	}
	repo.SetError("GetByEmail", context.Canceled)
	if err := svc.ForgotPassword(ctx, "ada@example.com"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation must surface: %v", err)
	}
}

func TestResetPasswordSuccess(t *testing.T) {
	svc, repo, m, _ := newRecoveryService(t)
	res := recoverySignUp(t, svc)
	ctx := context.Background()
	if err := svc.ForgotPassword(ctx, "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ResetPassword(ctx, m.calls[0], "brand new pass"); err != nil {
		t.Fatal(err)
	}
	u, err := repo.GetByID(ctx, res.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !password.NewHasher(4).Verify(u.PasswordHash, "brand new pass") {
		t.Fatal("password not updated")
	}
	for _, rt := range repo.RefreshTokens() {
		if rt.RevokedAt == nil {
			t.Fatal("refresh token not revoked")
		}
	}
	if err := svc.ResetPassword(ctx, m.calls[0], "another new pass"); !errors.Is(err, ErrInvalidResetToken) {
		t.Fatalf("reuse: %v", err)
	}
}

func TestResetPasswordInvalidPasswordKeepsToken(t *testing.T) {
	svc, repo, m, _ := newRecoveryService(t)
	recoverySignUp(t, svc)
	ctx := context.Background()
	if err := svc.ForgotPassword(ctx, "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	for _, pw := range []string{"short", strings.Repeat("p", 73)} {
		if err := svc.ResetPassword(ctx, m.calls[0], pw); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("password %d bytes: %v", len(pw), err)
		}
	}
	if repo.ResetTokens()[0].UsedAt != nil {
		t.Fatal("token consumed by invalid password")
	}
	if err := svc.ResetPassword(ctx, m.calls[0], "brand new pass"); err != nil {
		t.Fatalf("token should still work: %v", err)
	}
}

func TestResetPasswordUnknownAndExpiredToken(t *testing.T) {
	svc, _, m, clk := newRecoveryService(t)
	recoverySignUp(t, svc)
	ctx := context.Background()
	if err := svc.ResetPassword(ctx, "unknown", "brand new pass"); !errors.Is(err, ErrInvalidResetToken) {
		t.Fatalf("unknown: %v", err)
	}
	if err := svc.ForgotPassword(ctx, "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	clk.now = clk.now.Add(31 * time.Minute)
	if err := svc.ResetPassword(ctx, m.calls[0], "brand new pass"); !errors.Is(err, ErrInvalidResetToken) {
		t.Fatalf("expired: %v", err)
	}
}

func TestResetPasswordRollsBackOnFailure(t *testing.T) {
	svc, repo, m, _ := newRecoveryService(t)
	recoverySignUp(t, svc)
	ctx := context.Background()
	if err := svc.ForgotPassword(ctx, "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	repo.SetError("RevokeAllUserRefreshTokens", errors.New("db down"))
	if err := svc.ResetPassword(ctx, m.calls[0], "brand new pass"); err == nil {
		t.Fatal("want error")
	}
	repo.SetError("RevokeAllUserRefreshTokens", nil)
	if repo.ResetTokens()[0].UsedAt != nil {
		t.Fatal("token consumed despite rollback")
	}
}
