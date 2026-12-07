package services

import (
	"context"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/mailer"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/password"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/token"
)

// sipSpyHasher wraps a real hasher and counts Verify calls.
type sipSpyHasher struct {
	inner   PasswordHasher
	verifys int
}

func (h *sipSpyHasher) Hash(plain string) (string, error) { return h.inner.Hash(plain) }

func (h *sipSpyHasher) Verify(hash, plain string) bool {
	h.verifys++
	return h.inner.Verify(hash, plain)
}

// sipNewService builds a service with a spy hasher at bcrypt cost 4.
func sipNewService() (*AuthService, *fakerepo.Repo, *sipSpyHasher) {
	now := func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	repo := fakerepo.New()
	repo.SetClock(now)
	spy := &sipSpyHasher{inner: password.NewHasher(4)}
	svc := NewAuthService(
		repo,
		spy,
		token.NewIssuer([]byte("test-secret-test-secret-test-secret"), 15*time.Minute, now),
		mailer.NewLogMailer(nil),
		now,
		Config{RefreshTokenTTL: 24 * time.Hour, ResetTokenTTL: 30 * time.Minute, BcryptCost: 4},
	)
	return svc, repo, spy
}

// Feature: user-auth-and-skills, Property 9: Signin failures are indistinguishable
//
// **Validates: Requirements 9.2, 9.3**
func TestSignInFailuresIndistinguishableProp(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ctx := context.Background()
		svc, repo, spy := sipNewService()

		in := validInput() // password "correct horse", email ada@example.com
		if _, err := svc.SignUp(ctx, in); err != nil {
			t.Fatal(err)
		}

		pwGen := rapid.StringMatching(`[ -~]{1,60}`)
		unknownEmail := rapid.StringMatching(`[a-z]{3,10}@other\.example`).Draw(t, "unknownEmail")
		unknownPw := pwGen.Draw(t, "unknownPassword")
		wrongPw := pwGen.Filter(func(s string) bool { return s != "correct horse" }).Draw(t, "wrongPassword")

		before := len(repo.RefreshTokens())

		// Unknown email: Verify must still run against a dummy hash (Req 9.4).
		spy.verifys = 0
		_, errUnknown := svc.SignIn(ctx, SignInInput{Email: unknownEmail, Password: unknownPw})
		if spy.verifys != 1 {
			t.Fatalf("Verify calls for unknown email = %d, want 1", spy.verifys)
		}

		_, errWrong := svc.SignIn(ctx, SignInInput{Email: "ada@example.com", Password: wrongPw})

		// Deactivate the account, then sign in with the correct password.
		u, err := repo.GetByEmail(ctx, "ada@example.com")
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.Deactivate(ctx, u.ID); err != nil {
			t.Fatal(err)
		}
		_, errInactive := svc.SignIn(ctx, SignInInput{Email: "ada@example.com", Password: "correct horse"})

		for name, err := range map[string]error{
			"unknown": errUnknown, "wrong password": errWrong, "inactive": errInactive,
		} {
			if err != ErrInvalidCredentials {
				t.Fatalf("%s: got %v, want ErrInvalidCredentials", name, err)
			}
			if err.Error() != ErrInvalidCredentials.Error() {
				t.Fatalf("%s: message %q differs", name, err.Error())
			}
		}

		if after := len(repo.RefreshTokens()); after != before {
			t.Fatalf("tokens issued on failure: before=%d after=%d", before, after)
		}
	})
}
