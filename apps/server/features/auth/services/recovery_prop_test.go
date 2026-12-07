package services

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/password"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/token"
)

const (
	rcpOldPassword = "correct horse"
	rcpNewPassword = "brand new pass"
	rcpTTL         = 30 * time.Minute
)

// rcpMailer captures raw reset tokens.
type rcpMailer struct{ raws []string }

func (m *rcpMailer) SendPasswordReset(_ context.Context, _, _, raw string) error {
	m.raws = append(m.raws, raw)
	return nil
}

type rcpEnv struct {
	svc    *AuthService
	repo   *fakerepo.Repo
	mail   *rcpMailer
	now    time.Time
	hasher password.Hasher
}

// newRecoveryPropEnv builds a service with a movable clock and low bcrypt cost.
func newRecoveryPropEnv() *rcpEnv {
	env := &rcpEnv{
		now:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		repo:   fakerepo.New(),
		mail:   &rcpMailer{},
		hasher: password.NewHasher(4),
	}
	clock := func() time.Time { return env.now }
	env.repo.SetClock(clock)
	env.svc = NewAuthService(
		env.repo,
		env.hasher,
		token.NewIssuer([]byte("test-secret-test-secret-test-secret"), 15*time.Minute, clock),
		env.mail,
		clock,
		Config{RefreshTokenTTL: 24 * time.Hour, ResetTokenTTL: rcpTTL, BcryptCost: 4},
	)
	return env
}

func rcpEmailGen() *rapid.Generator[string] {
	return rapid.StringMatching(`[a-z][a-z0-9]{0,15}@[a-z]{1,10}\.(com|org|net)`)
}

// signUp registers a user and returns its email and id.
func (e *rcpEnv) signUp(t *rapid.T, email string) string {
	res, err := e.svc.SignUp(context.Background(), SignUpInput{
		FirstName: "Ada", LastName: "Lovelace", Email: email, Password: rcpOldPassword,
	})
	if err != nil {
		t.Fatalf("sign up %q: %v", email, err)
	}
	return res.User.ID
}

// Feature: user-auth-and-skills, Property 14: Forgot-password responses are uniform
// **Validates: Requirements 14.1**
func TestRecoveryPropForgotPasswordUniform(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		env := newRecoveryPropEnv()
		known := rcpEmailGen().Draw(t, "known")
		unknown := rcpEmailGen().Filter(func(s string) bool { return s != known }).Draw(t, "unknown")
		env.signUp(t, known)
		ctx := context.Background()

		if err := env.svc.ForgotPassword(ctx, known); err != nil {
			t.Fatalf("existing email: %v", err)
		}
		if err := env.svc.ForgotPassword(ctx, unknown); err != nil {
			t.Fatalf("unknown email: %v", err)
		}
		if len(env.mail.raws) != 1 || len(env.repo.ResetTokens()) != 1 {
			t.Fatalf("only the existing user gets a token: mails=%d tokens=%d",
				len(env.mail.raws), len(env.repo.ResetTokens()))
		}
	})
}

// Feature: user-auth-and-skills, Property 15: Reset tokens are stored hashed
// **Validates: Requirements 14.2**
func TestRecoveryPropResetTokensStoredHashed(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		env := newRecoveryPropEnv()
		email := rcpEmailGen().Draw(t, "email")
		userID := env.signUp(t, email)

		if err := env.svc.ForgotPassword(context.Background(), email); err != nil {
			t.Fatal(err)
		}
		if len(env.mail.raws) != 1 {
			t.Fatalf("mails = %d", len(env.mail.raws))
		}
		raw := env.mail.raws[0]
		toks := env.repo.ResetTokens()
		if len(toks) != 1 || toks[0].UserID != userID {
			t.Fatalf("stored tokens = %+v", toks)
		}
		stored := toks[0].TokenHash
		if string(stored) != string(token.Hash(raw)) {
			t.Fatal("stored hash != token.Hash(raw)")
		}
		for name, s := range map[string]string{
			"raw":       raw,
			"std b64":   base64.StdEncoding.EncodeToString([]byte(raw)),
			"url b64":   base64.URLEncoding.EncodeToString([]byte(raw)),
			"rawurlb64": base64.RawURLEncoding.EncodeToString([]byte(raw)),
			"hex":       hex.EncodeToString([]byte(raw)),
		} {
			if string(stored) == s {
				t.Fatalf("stored hash equals %s of the raw token", name)
			}
		}
	})
}

// Feature: user-auth-and-skills, Property 16: Invalid reset tokens are rejected
// **Validates: Requirements 14.6**
func TestRecoveryPropInvalidResetTokensRejected(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		env := newRecoveryPropEnv()
		email := rcpEmailGen().Draw(t, "email")
		userID := env.signUp(t, email)
		ctx := context.Background()

		if err := env.svc.ForgotPassword(ctx, email); err != nil {
			t.Fatal(err)
		}
		raw := env.mail.raws[0]
		kind := rapid.SampledFrom([]string{"unknown", "expired", "used"}).Draw(t, "kind")
		wantPassword := rcpOldPassword

		var attempt string
		switch kind {
		case "unknown":
			attempt = rapid.StringMatching(`[A-Za-z0-9_-]{0,60}`).
				Filter(func(s string) bool { return s != raw }).Draw(t, "unknownToken")
		case "expired":
			extra := rapid.Int64Range(0, 30*24*3600).Draw(t, "extraSeconds")
			env.now = env.now.Add(rcpTTL + time.Duration(extra)*time.Second)
			attempt = raw
		case "used":
			if err := env.svc.ResetPassword(ctx, raw, rcpNewPassword); err != nil {
				t.Fatalf("first reset: %v", err)
			}
			wantPassword = rcpNewPassword
			attempt = raw
		}

		other := rapid.StringMatching(`[a-z]{8,20}`).Draw(t, "attemptPassword")
		err := env.svc.ResetPassword(ctx, attempt, other)
		if !errors.Is(err, ErrInvalidResetToken) {
			t.Fatalf("%s token: err = %v", kind, err)
		}
		u, gerr := env.repo.GetByID(ctx, userID)
		if gerr != nil {
			t.Fatal(gerr)
		}
		if !env.hasher.Verify(u.PasswordHash, wantPassword) || env.hasher.Verify(u.PasswordHash, other) {
			t.Fatalf("%s token: password changed", kind)
		}
	})
}
