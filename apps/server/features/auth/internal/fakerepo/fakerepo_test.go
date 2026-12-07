package fakerepo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
)

func str(s string) *string { return &s }

func TestUniquenessIsCaseInsensitive(t *testing.T) {
	ctx := context.Background()
	r := New()
	if _, err := r.Create(ctx, repositories.NewUser{Email: "A@x.io", Username: str("Bob")}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Create(ctx, repositories.NewUser{Email: "a@X.io"}); !errors.Is(err, repositories.ErrEmailTaken) {
		t.Fatalf("want ErrEmailTaken, got %v", err)
	}
	if _, err := r.Create(ctx, repositories.NewUser{Email: "b@x.io", Username: str("bOB")}); !errors.Is(err, repositories.ErrUsernameTaken) {
		t.Fatalf("want ErrUsernameTaken, got %v", err)
	}
	if u, err := r.GetByEmail(ctx, "A@X.IO"); err != nil || u.Email != "a@x.io" {
		t.Fatalf("GetByEmail = %+v, %v", u, err)
	}
	if _, err := r.GetByID(ctx, "nope"); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestRotateTwiceReturnsAlreadyRevoked(t *testing.T) {
	ctx := context.Background()
	r := New()
	tok, _ := r.CreateRefreshToken(ctx, repositories.NewRefreshToken{UserID: "u", FamilyID: "f", TokenHash: []byte("h"), ExpiresAt: time.Now().Add(time.Hour)})
	if err := r.RotateRefreshToken(ctx, tok.ID, "new"); err != nil {
		t.Fatal(err)
	}
	if err := r.RotateRefreshToken(ctx, tok.ID, "new2"); !errors.Is(err, repositories.ErrAlreadyRevoked) {
		t.Fatalf("want ErrAlreadyRevoked, got %v", err)
	}
	if err := r.RevokeRefreshTokenFamily(ctx, "f"); err != nil {
		t.Fatal(err)
	}
	if got := r.RefreshTokensByFamily("f"); len(got) != 1 || got[0].ReplacedBy == nil {
		t.Fatalf("unexpected family tokens: %+v", got)
	}
}

func TestResetTokenUseAndExpiryWithClock(t *testing.T) {
	ctx := context.Background()
	r := New()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	r.SetClock(func() time.Time { return now })
	_ = r.CreatePasswordResetToken(ctx, repositories.NewResetToken{UserID: "u", TokenHash: []byte("a"), ExpiresAt: now.Add(time.Hour)})
	_ = r.CreatePasswordResetToken(ctx, repositories.NewResetToken{UserID: "u", TokenHash: []byte("b"), ExpiresAt: now.Add(time.Hour)})
	a, _ := r.GetPasswordResetTokenByHash(ctx, []byte("a"))
	if ok, _ := r.MarkPasswordResetTokenUsed(ctx, a.ID); !ok {
		t.Fatal("first use should succeed")
	}
	if ok, _ := r.MarkPasswordResetTokenUsed(ctx, a.ID); ok {
		t.Fatal("second use should fail")
	}
	b, _ := r.GetPasswordResetTokenByHash(ctx, []byte("b"))
	now = now.Add(2 * time.Hour)
	if ok, _ := r.MarkPasswordResetTokenUsed(ctx, b.ID); ok {
		t.Fatal("expired token must not be usable")
	}
	if n, _ := r.DeleteExpiredPasswordResetTokens(ctx); n != 2 {
		t.Fatalf("deleted %d, want 2", n)
	}
}

func TestWithTxCommitAndRollback(t *testing.T) {
	ctx := context.Background()
	r := New()
	boom := errors.New("boom")
	err := r.WithTx(ctx, func(tx repositories.Repository) error {
		if _, err := tx.Create(ctx, repositories.NewUser{Email: "a@x.io"}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) || r.UserCount() != 0 {
		t.Fatalf("rollback failed: err=%v users=%d", err, r.UserCount())
	}
	err = r.WithTx(ctx, func(tx repositories.Repository) error {
		_, err := tx.Create(ctx, repositories.NewUser{Email: "a@x.io"})
		return err
	})
	if err != nil || r.UserCount() != 1 {
		t.Fatalf("commit failed: err=%v users=%d", err, r.UserCount())
	}
}

func TestSetError(t *testing.T) {
	r := New()
	boom := errors.New("boom")
	r.SetError("Create", boom)
	if _, err := r.Create(context.Background(), repositories.NewUser{Email: "a@x.io"}); !errors.Is(err, boom) {
		t.Fatalf("want injected error, got %v", err)
	}
	r.SetError("Create", nil)
	if _, err := r.Create(context.Background(), repositories.NewUser{Email: "a@x.io"}); err != nil {
		t.Fatal(err)
	}
}
