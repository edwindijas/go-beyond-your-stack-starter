package services

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/mailer"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/password"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/token"
)

const refreshPropTTL = 24 * time.Hour

// rpEnv is a service with a movable clock and a low bcrypt cost.
type rpEnv struct {
	svc  *AuthService
	repo *fakerepo.Repo
	now  *time.Time
}

func rpNewEnv() rpEnv {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	repo := fakerepo.New()
	repo.SetClock(clock)
	svc := NewAuthService(
		repo,
		password.NewHasher(4),
		token.NewIssuer([]byte("test-secret-test-secret-test-secret"), 15*time.Minute, clock),
		mailer.NewLogMailer(nil),
		clock,
		Config{RefreshTokenTTL: refreshPropTTL, ResetTokenTTL: 30 * time.Minute, BcryptCost: 4},
	)
	return rpEnv{svc: svc, repo: repo, now: &now}
}

func (e rpEnv) signUp(rt *rapid.T, email string) AuthResult {
	in := validInput()
	in.Email = email
	in.Username = ""
	res, err := e.svc.SignUp(context.Background(), in)
	if err != nil {
		rt.Fatalf("signup %s: %v", email, err)
	}
	return res
}

// chain signs up a user and performs n successful refreshes. It returns
// every raw token in order (index 0 is from signup) and the sign-up result.
func (e rpEnv) chain(rt *rapid.T, email string, n int) ([]string, AuthResult) {
	first := e.signUp(rt, email)
	raws := []string{first.RefreshToken}
	for i := 0; i < n; i++ {
		res, err := e.svc.Refresh(context.Background(), raws[len(raws)-1])
		if err != nil {
			rt.Fatalf("refresh %d: %v", i+1, err)
		}
		raws = append(raws, res.RefreshToken)
	}
	return raws, first
}

func rpSteps() *rapid.Generator[int] { return rapid.IntRange(0, 8) }

// Feature: user-auth-and-skills, Property 10: Refresh rotation keeps one active token
//
// **Validates: Requirements 11.1**
func TestRefreshPropRotationKeepsOneActiveToken(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		n := rpSteps().Draw(rt, "refreshes")
		e := rpNewEnv()
		_, first := e.chain(rt, "a@example.com", n)

		all := e.repo.RefreshTokens()
		if len(all) != n+1 {
			rt.Fatalf("want %d tokens, got %d", n+1, len(all))
		}
		family := e.repo.RefreshTokensByFamily(all[0].FamilyID)
		if len(family) != n+1 {
			rt.Fatalf("family has %d tokens, want %d", len(family), n+1)
		}
		active := 0
		for i, tk := range family {
			if tk.UserID != first.User.ID {
				rt.Fatalf("token %d has wrong owner", i)
			}
			if tk.RevokedAt == nil {
				active++
				if i != n {
					rt.Fatalf("token %d is active but is not the latest", i)
				}
				continue
			}
			if i == n {
				rt.Fatal("latest token is revoked")
			}
			if tk.ReplacedBy == nil || *tk.ReplacedBy != family[i+1].ID {
				rt.Fatalf("token %d does not point to its successor", i)
			}
		}
		if active != 1 {
			rt.Fatalf("want 1 active token, got %d", active)
		}
	})
}

// Feature: user-auth-and-skills, Property 11: Refresh token reuse revokes the family
//
// **Validates: Requirements 11.4**
func TestRefreshPropReuseRevokesFamily(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(1, 8).Draw(rt, "refreshes")
		e := rpNewEnv()
		raws, _ := e.chain(rt, "a@example.com", n)
		// Any token except the newest one has already been rotated.
		k := rapid.IntRange(0, n-1).Draw(rt, "replayed")

		_, err := e.svc.Refresh(context.Background(), raws[k])
		if !errors.Is(err, ErrInvalidToken) {
			rt.Fatalf("replay of token %d: want ErrInvalidToken, got %v", k, err)
		}
		all := e.repo.RefreshTokens()
		if len(all) != n+1 {
			rt.Fatalf("replay stored a token: %d tokens", len(all))
		}
		for i, tk := range all {
			if tk.RevokedAt == nil {
				rt.Fatalf("token %d still active after reuse", i)
			}
		}
		// The newest token must no longer work either.
		if _, err := e.svc.Refresh(context.Background(), raws[n]); !errors.Is(err, ErrInvalidToken) {
			rt.Fatalf("newest token still valid: %v", err)
		}
	})
}

// Feature: user-auth-and-skills, Property 12: Invalid refresh tokens are rejected
//
// **Validates: Requirements 11.3**
func TestRefreshPropInvalidTokensRejected(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		n := rpSteps().Draw(rt, "refreshes")
		e := rpNewEnv()
		raws, _ := e.chain(rt, "a@example.com", n)
		before := e.repo.RefreshTokens()

		var presented string
		switch rapid.IntRange(0, 2).Draw(rt, "kind") {
		case 0: // unknown, well-formed-looking
			presented = rapid.StringMatching(`[A-Za-z0-9_-]{20,64}`).Draw(rt, "unknown")
		case 1: // malformed: arbitrary text, including empty
			presented = rapid.String().Draw(rt, "malformed")
		default: // expired: the live token after the TTL has passed
			*e.now = e.now.Add(refreshPropTTL + time.Duration(rapid.IntRange(0, 1000).Draw(rt, "extra"))*time.Second)
			presented = raws[n]
			before = e.repo.RefreshTokens()
		}
		for _, r := range raws {
			if r == presented {
				if presented != raws[n] {
					rt.Skip("generated a real token")
				}
			}
		}

		_, err := e.svc.Refresh(context.Background(), presented)
		if !errors.Is(err, ErrInvalidToken) {
			rt.Fatalf("want ErrInvalidToken, got %v", err)
		}
		if after := e.repo.RefreshTokens(); !reflect.DeepEqual(before, after) {
			rt.Fatalf("stored tokens changed:\nbefore %+v\nafter  %+v", before, after)
		}
	})
}

// Feature: user-auth-and-skills, Property 13: Signout is scoped to the caller
//
// **Validates: Requirements 12.3**
func TestRefreshPropSignOutScopedToCaller(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		nA := rpSteps().Draw(rt, "refreshesA")
		nB := rpSteps().Draw(rt, "refreshesB")
		e := rpNewEnv()
		_, a := e.chain(rt, "a@example.com", nA)
		rawsB, b := e.chain(rt, "b@example.com", nB)
		if a.User.ID == b.User.ID {
			rt.Fatal("users must differ")
		}
		k := rapid.IntRange(0, nB).Draw(rt, "tokenOfB")

		snapshot := func() []repositories.RefreshToken {
			var out []repositories.RefreshToken
			for _, tk := range e.repo.RefreshTokens() {
				if tk.UserID == b.User.ID {
					out = append(out, tk)
				}
			}
			return out
		}
		before := snapshot()
		if len(before) != nB+1 {
			rt.Fatal(fmt.Sprintf("want %d tokens for B, got %d", nB+1, len(before)))
		}

		if err := e.svc.SignOut(context.Background(), a.User.ID, rawsB[k], false); err != nil {
			rt.Fatalf("signout returned %v", err)
		}
		if after := snapshot(); !reflect.DeepEqual(before, after) {
			rt.Fatalf("B's tokens changed:\nbefore %+v\nafter  %+v", before, after)
		}
	})
}
