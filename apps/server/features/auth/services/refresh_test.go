package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/mailer"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/password"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/token"
)

// refreshEnv is a service with a movable clock.
type refreshEnv struct {
	svc  *AuthService
	repo *fakerepo.Repo
	now  *time.Time
}

func newRefreshEnv(t *testing.T) refreshEnv {
	t.Helper()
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
		Config{RefreshTokenTTL: 24 * time.Hour, ResetTokenTTL: 30 * time.Minute, BcryptCost: 4},
	)
	return refreshEnv{svc: svc, repo: repo, now: &now}
}

func (e refreshEnv) signUp(t *testing.T, email string) AuthResult {
	t.Helper()
	in := validInput()
	in.Email = email
	in.Username = ""
	res, err := e.svc.SignUp(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func refreshActiveCount(e refreshEnv) int {
	n := 0
	for _, tk := range e.repo.RefreshTokens() {
		if tk.RevokedAt == nil {
			n++
		}
	}
	return n
}

func TestRefreshRotatesToken(t *testing.T) {
	e := newRefreshEnv(t)
	first := e.signUp(t, "a@example.com")

	second, err := e.svc.Refresh(context.Background(), first.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if second.RefreshToken == "" || second.RefreshToken == first.RefreshToken || second.AccessToken == "" {
		t.Fatalf("bad result: %+v", second)
	}
	if second.User.ID != first.User.ID {
		t.Fatal("wrong user")
	}
	toks := e.repo.RefreshTokens()
	if len(toks) != 2 || toks[0].FamilyID != toks[1].FamilyID {
		t.Fatalf("want 2 tokens in one family: %+v", toks)
	}
	if toks[0].RevokedAt == nil || toks[0].ReplacedBy == nil || *toks[0].ReplacedBy != toks[1].ID {
		t.Fatalf("old token not rotated: %+v", toks[0])
	}
	if toks[1].RevokedAt != nil {
		t.Fatal("new token must be active")
	}
	if _, err := e.svc.Refresh(context.Background(), second.RefreshToken); err != nil {
		t.Fatalf("chained refresh: %v", err)
	}
}

func TestRefreshUnknownAndExpired(t *testing.T) {
	e := newRefreshEnv(t)
	first := e.signUp(t, "a@example.com")

	if _, err := e.svc.Refresh(context.Background(), "nope"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("unknown: %v", err)
	}
	*e.now = e.now.Add(25 * time.Hour)
	if _, err := e.svc.Refresh(context.Background(), first.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired: %v", err)
	}
}

func TestRefreshReuseRevokesFamilyAndCommits(t *testing.T) {
	e := newRefreshEnv(t)
	first := e.signUp(t, "a@example.com")
	second, err := e.svc.Refresh(context.Background(), first.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := e.svc.Refresh(context.Background(), first.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("reuse: %v", err)
	}
	if n := refreshActiveCount(e); n != 0 {
		t.Fatalf("family revoke not committed, %d active", n)
	}
	if _, err := e.svc.Refresh(context.Background(), second.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("descendant still valid: %v", err)
	}
}

func TestRefreshInactiveUserRevokesFamily(t *testing.T) {
	e := newRefreshEnv(t)
	first := e.signUp(t, "a@example.com")
	if err := e.repo.Deactivate(context.Background(), first.User.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Refresh(context.Background(), first.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("inactive: %v", err)
	}
	if n := refreshActiveCount(e); n != 0 {
		t.Fatalf("%d tokens still active", n)
	}
	if len(e.repo.RefreshTokens()) != 1 {
		t.Fatal("no new token may be issued for inactive user")
	}
}

func TestRefreshRotateFailureRollsBack(t *testing.T) {
	e := newRefreshEnv(t)
	first := e.signUp(t, "a@example.com")
	e.repo.SetError("RotateRefreshToken", errors.New("db down"))
	_, err := e.svc.Refresh(context.Background(), first.RefreshToken)
	if err == nil || errors.Is(err, ErrInvalidToken) {
		t.Fatalf("repository failure must surface, got %v", err)
	}
	if len(e.repo.RefreshTokens()) != 1 {
		t.Fatal("failed refresh must not store a new token")
	}
}

func TestSignOutSingleFamily(t *testing.T) {
	e := newRefreshEnv(t)
	a := e.signUp(t, "a@example.com")
	b := e.signUp(t, "b@example.com")
	ctx := context.Background()

	if err := e.svc.SignOut(ctx, a.User.ID, a.RefreshToken, false); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Refresh(ctx, a.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("signed-out token still works: %v", err)
	}
	if _, err := e.svc.Refresh(ctx, b.RefreshToken); err != nil {
		t.Fatalf("other user affected: %v", err)
	}
}

func TestSignOutForeignAndUnknownTokensAreIgnored(t *testing.T) {
	e := newRefreshEnv(t)
	a := e.signUp(t, "a@example.com")
	b := e.signUp(t, "b@example.com")
	ctx := context.Background()

	if err := e.svc.SignOut(ctx, a.User.ID, b.RefreshToken, false); err != nil {
		t.Fatalf("foreign: %v", err)
	}
	if err := e.svc.SignOut(ctx, a.User.ID, "unknown", false); err != nil {
		t.Fatalf("unknown: %v", err)
	}
	if err := e.svc.SignOut(ctx, a.User.ID, "", false); err != nil {
		t.Fatalf("empty: %v", err)
	}
	if _, err := e.svc.Refresh(ctx, b.RefreshToken); err != nil {
		t.Fatalf("foreign token was revoked: %v", err)
	}
}

func TestSignOutAll(t *testing.T) {
	e := newRefreshEnv(t)
	a := e.signUp(t, "a@example.com")
	b := e.signUp(t, "b@example.com")
	ctx := context.Background()
	second, err := e.svc.Refresh(ctx, a.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}

	if err := e.svc.SignOut(ctx, a.User.ID, "", true); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Refresh(ctx, second.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("token survived sign out all: %v", err)
	}
	if _, err := e.svc.Refresh(ctx, b.RefreshToken); err != nil {
		t.Fatalf("other user affected: %v", err)
	}
}
