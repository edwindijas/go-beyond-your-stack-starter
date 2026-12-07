package repositories_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/internal/testdb"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
)

const concurrency = 8

func setup(t *testing.T) (*pgxpool.Pool, repositories.Repository) {
	t.Helper()
	pool := testdb.New(t)
	return pool, repositories.NewPostgres(pool)
}

func ptr(s string) *string { return &s }

func hash(s string) []byte {
	h := sha256.Sum256([]byte(s))
	return h[:]
}

func newUser(t *testing.T, repo repositories.Repository, email string, username *string) repositories.User {
	t.Helper()
	u, err := repo.Create(context.Background(), repositories.NewUser{
		FirstName: "Ada", LastName: "Lovelace", Username: username, Email: email, PasswordHash: "hash",
	})
	if err != nil {
		t.Fatalf("create user %q: %v", email, err)
	}
	return u
}

func newRefresh(t *testing.T, repo repositories.Repository, userID, family, secret string, exp time.Time) repositories.RefreshToken {
	t.Helper()
	rt, err := repo.CreateRefreshToken(context.Background(), repositories.NewRefreshToken{
		UserID: userID, FamilyID: family, TokenHash: hash(secret), ExpiresAt: exp,
	})
	if err != nil {
		t.Fatalf("create refresh token: %v", err)
	}
	return rt
}

const familyA = "11111111-1111-1111-1111-111111111111"

func TestUserQueries(t *testing.T) {
	_, repo := setup(t)
	ctx := context.Background()

	u := newUser(t, repo, "Ada@Example.COM", ptr("Ada"))
	if u.Email != "ada@example.com" {
		t.Errorf("email stored as %q, want lower-cased", u.Email)
	}
	if !u.IsActive || u.Username == nil || *u.Username != "Ada" || u.ID == "" {
		t.Errorf("unexpected user: %+v", u)
	}

	for name, get := range map[string]func() (repositories.User, error){
		"id":       func() (repositories.User, error) { return repo.GetByID(ctx, u.ID) },
		"email":    func() (repositories.User, error) { return repo.GetByEmail(ctx, "ADA@example.com") },
		"username": func() (repositories.User, error) { return repo.GetByUsername(ctx, "ADA") },
	} {
		got, err := get()
		if err != nil || got.ID != u.ID {
			t.Errorf("get by %s: %+v, %v", name, got, err)
		}
	}

	if _, err := repo.GetByID(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("missing id: %v", err)
	}
	if _, err := repo.GetByID(ctx, "not-a-uuid"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("invalid uuid: %v", err)
	}
	if _, err := repo.GetByEmail(ctx, "none@example.com"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("missing email: %v", err)
	}
	if _, err := repo.GetByUsername(ctx, "none"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("missing username: %v", err)
	}

	upd, err := repo.Update(ctx, u.ID, repositories.UpdateUser{FirstName: "Grace", LastName: "Hopper"})
	if err != nil || upd.FirstName != "Grace" || upd.Username != nil {
		t.Errorf("update: %+v, %v", upd, err)
	}
	if !upd.UpdatedAt.After(u.UpdatedAt) {
		t.Errorf("updated_at did not advance: %v -> %v", u.UpdatedAt, upd.UpdatedAt)
	}
	if _, err := repo.Update(ctx, "00000000-0000-0000-0000-000000000000", repositories.UpdateUser{FirstName: "a", LastName: "b"}); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("update missing: %v", err)
	}

	if err := repo.UpdatePassword(ctx, u.ID, "newhash"); err != nil {
		t.Fatalf("update password: %v", err)
	}
	at := time.Now().UTC().Truncate(time.Microsecond)
	if err := repo.UpdateLastLogin(ctx, u.ID, at); err != nil {
		t.Fatalf("update last login: %v", err)
	}
	if err := repo.Deactivate(ctx, u.ID); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	got, err := repo.GetByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.PasswordHash != "newhash" || got.IsActive || got.LastLoginAt == nil || !got.LastLoginAt.Equal(at) {
		t.Errorf("after updates: %+v", got)
	}

	const missing = "00000000-0000-0000-0000-000000000000"
	if err := repo.UpdatePassword(ctx, missing, "x"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("update password missing: %v", err)
	}
	if err := repo.UpdateLastLogin(ctx, missing, at); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("update last login missing: %v", err)
	}
	if err := repo.Deactivate(ctx, missing); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("deactivate missing: %v", err)
	}
}

func TestUniqueConstraints(t *testing.T) {
	_, repo := setup(t)
	ctx := context.Background()
	newUser(t, repo, "ada@example.com", ptr("ada"))

	_, err := repo.Create(ctx, repositories.NewUser{FirstName: "B", LastName: "B", Email: "ADA@EXAMPLE.COM", PasswordHash: "h"})
	if !errors.Is(err, repositories.ErrEmailTaken) {
		t.Errorf("duplicate email: %v", err)
	}
	_, err = repo.Create(ctx, repositories.NewUser{FirstName: "B", LastName: "B", Username: ptr("ADA"), Email: "b@example.com", PasswordHash: "h"})
	if !errors.Is(err, repositories.ErrUsernameTaken) {
		t.Errorf("duplicate username: %v", err)
	}

	// Users without a username never collide on it.
	newUser(t, repo, "c@example.com", nil)
	newUser(t, repo, "d@example.com", nil)

	// Update to a taken username.
	other := newUser(t, repo, "e@example.com", ptr("eve"))
	_, err = repo.Update(ctx, other.ID, repositories.UpdateUser{FirstName: "E", LastName: "E", Username: ptr("Ada")})
	if !errors.Is(err, repositories.ErrUsernameTaken) {
		t.Errorf("update to taken username: %v", err)
	}
}

func TestCascadeOnUserDelete(t *testing.T) {
	pool, repo := setup(t)
	ctx := context.Background()
	u := newUser(t, repo, "ada@example.com", nil)
	rt := newRefresh(t, repo, u.ID, familyA, "r1", time.Now().Add(time.Hour))
	if err := repo.CreatePasswordResetToken(ctx, repositories.NewResetToken{
		UserID: u.ID, TokenHash: hash("p1"), ExpiresAt: time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, u.ID); err != nil {
		t.Fatalf("delete user: %v", err)
	}

	if _, err := repo.GetRefreshTokenByHash(ctx, rt.TokenHash); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("refresh token survived user delete: %v", err)
	}
	if _, err := repo.GetPasswordResetTokenByHash(ctx, hash("p1")); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("reset token survived user delete: %v", err)
	}
}

func TestWithTx(t *testing.T) {
	_, repo := setup(t)
	ctx := context.Background()

	err := repo.WithTx(ctx, func(tx repositories.Repository) error {
		_, err := tx.Create(ctx, repositories.NewUser{FirstName: "A", LastName: "B", Email: "commit@example.com", PasswordHash: "h"})
		return err
	})
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	if _, err := repo.GetByEmail(ctx, "commit@example.com"); err != nil {
		t.Errorf("committed user missing: %v", err)
	}

	boom := errors.New("boom")
	err = repo.WithTx(ctx, func(tx repositories.Repository) error {
		if _, err := tx.Create(ctx, repositories.NewUser{FirstName: "A", LastName: "B", Email: "rollback@example.com", PasswordHash: "h"}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("rollback error: %v", err)
	}
	if _, err := repo.GetByEmail(ctx, "rollback@example.com"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("rolled back user visible: %v", err)
	}

	// Nested WithTx joins the outer transaction: inner success is rolled back with the outer.
	err = repo.WithTx(ctx, func(tx repositories.Repository) error {
		if err := tx.WithTx(ctx, func(in repositories.Repository) error {
			_, err := in.Create(ctx, repositories.NewUser{FirstName: "A", LastName: "B", Email: "nested@example.com", PasswordHash: "h"})
			return err
		}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("nested error: %v", err)
	}
	if _, err := repo.GetByEmail(ctx, "nested@example.com"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("nested user visible after outer rollback: %v", err)
	}
}

func TestRefreshTokenRotation(t *testing.T) {
	_, repo := setup(t)
	ctx := context.Background()
	u := newUser(t, repo, "ada@example.com", nil)
	exp := time.Now().Add(time.Hour)

	old := newRefresh(t, repo, u.ID, familyA, "old", exp)
	next := newRefresh(t, repo, u.ID, familyA, "next", exp)

	got, err := repo.GetRefreshTokenByHash(ctx, hash("old"))
	if err != nil || got.ID != old.ID || got.FamilyID != familyA || got.RevokedAt != nil || got.ReplacedBy != nil {
		t.Fatalf("get: %+v, %v", got, err)
	}
	if _, err := repo.GetRefreshTokenByHash(ctx, hash("missing")); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("missing token: %v", err)
	}

	if err := repo.RotateRefreshToken(ctx, old.ID, next.ID); err != nil {
		t.Fatalf("rotate: %v", err)
	}
	got, _ = repo.GetRefreshTokenByHash(ctx, hash("old"))
	if got.RevokedAt == nil || got.ReplacedBy == nil || *got.ReplacedBy != next.ID {
		t.Errorf("after rotate: %+v", got)
	}
	if err := repo.RotateRefreshToken(ctx, old.ID, next.ID); !errors.Is(err, repositories.ErrAlreadyRevoked) {
		t.Errorf("second rotate: %v", err)
	}
	if err := repo.RotateRefreshToken(ctx, "00000000-0000-0000-0000-000000000000", next.ID); !errors.Is(err, repositories.ErrAlreadyRevoked) {
		t.Errorf("rotate missing: %v", err)
	}

	// Family revoke hits only active tokens of that family.
	other := newRefresh(t, repo, u.ID, "22222222-2222-2222-2222-222222222222", "other", exp)
	if err := repo.RevokeRefreshTokenFamily(ctx, familyA); err != nil {
		t.Fatal(err)
	}
	if g, _ := repo.GetRefreshTokenByHash(ctx, hash("next")); g.RevokedAt == nil {
		t.Error("family token not revoked")
	}
	if g, _ := repo.GetRefreshTokenByHash(ctx, hash("other")); g.RevokedAt != nil {
		t.Error("other family token revoked")
	}
	if err := repo.RevokeRefreshTokenFamily(ctx, "33333333-3333-3333-3333-333333333333"); err != nil {
		t.Errorf("revoke empty family: %v", err)
	}

	if err := repo.RevokeAllUserRefreshTokens(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if g, _ := repo.GetRefreshTokenByHash(ctx, hash("other")); g.RevokedAt == nil || g.ID != other.ID {
		t.Error("user token not revoked")
	}
}

func TestDeleteExpired(t *testing.T) {
	_, repo := setup(t)
	ctx := context.Background()
	u := newUser(t, repo, "ada@example.com", nil)
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)

	newRefresh(t, repo, u.ID, familyA, "expired", past)
	newRefresh(t, repo, u.ID, familyA, "live", future)
	n, err := repo.DeleteExpiredRefreshTokens(ctx)
	if err != nil || n != 1 {
		t.Errorf("delete expired refresh: %d, %v", n, err)
	}
	if _, err := repo.GetRefreshTokenByHash(ctx, hash("live")); err != nil {
		t.Errorf("live token deleted: %v", err)
	}

	for name, exp := range map[string]time.Time{"pe": past, "pl": future} {
		if err := repo.CreatePasswordResetToken(ctx, repositories.NewResetToken{UserID: u.ID, TokenHash: hash(name), ExpiresAt: exp}); err != nil {
			t.Fatal(err)
		}
	}
	n, err = repo.DeleteExpiredPasswordResetTokens(ctx)
	if err != nil || n != 1 {
		t.Errorf("delete expired reset: %d, %v", n, err)
	}
}

func TestPasswordResetTokens(t *testing.T) {
	_, repo := setup(t)
	ctx := context.Background()
	u := newUser(t, repo, "ada@example.com", nil)

	create := func(secret string, exp time.Time) repositories.ResetToken {
		t.Helper()
		if err := repo.CreatePasswordResetToken(ctx, repositories.NewResetToken{UserID: u.ID, TokenHash: hash(secret), ExpiresAt: exp}); err != nil {
			t.Fatal(err)
		}
		tok, err := repo.GetPasswordResetTokenByHash(ctx, hash(secret))
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}

	tok := create("a", time.Now().Add(time.Hour))
	if tok.UserID != u.ID || tok.UsedAt != nil {
		t.Fatalf("token: %+v", tok)
	}
	if _, err := repo.GetPasswordResetTokenByHash(ctx, hash("missing")); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("missing: %v", err)
	}
	if ok, err := repo.MarkPasswordResetTokenUsed(ctx, tok.ID); err != nil || !ok {
		t.Errorf("first use: %v, %v", ok, err)
	}
	if ok, err := repo.MarkPasswordResetTokenUsed(ctx, tok.ID); err != nil || ok {
		t.Errorf("second use: %v, %v", ok, err)
	}

	expired := create("expired", time.Now().Add(-time.Minute))
	if ok, err := repo.MarkPasswordResetTokenUsed(ctx, expired.ID); err != nil || ok {
		t.Errorf("expired use: %v, %v", ok, err)
	}

	b := create("b", time.Now().Add(time.Hour))
	if err := repo.InvalidateUserPasswordResetTokens(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if ok, _ := repo.MarkPasswordResetTokenUsed(ctx, b.ID); ok {
		t.Error("invalidated token still usable")
	}
	got, _ := repo.GetPasswordResetTokenByHash(ctx, hash("b"))
	if got.UsedAt == nil {
		t.Error("invalidated token has no used_at")
	}
}

// runConcurrently starts n goroutines that wait on a barrier before calling fn.
func runConcurrently(n int, fn func(i int) error) []error {
	errs := make([]error, n)
	var ready, wg sync.WaitGroup
	start := make(chan struct{})
	ready.Add(n)
	wg.Add(n)
	for i := range n {
		go func() {
			defer wg.Done()
			ready.Done()
			<-start
			errs[i] = fn(i)
		}()
	}
	ready.Wait()
	close(start)
	wg.Wait()
	return errs
}

func TestConcurrentSignupSameEmail(t *testing.T) {
	_, repo := setup(t)
	ctx := context.Background()

	errs := runConcurrently(concurrency, func(i int) error {
		email := "Race@Example.com"
		if i%2 == 1 {
			email = strings.ToLower(email)
		}
		_, err := repo.Create(ctx, repositories.NewUser{FirstName: "A", LastName: "B", Email: email, PasswordHash: "h"})
		return err
	})

	var ok int
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case !errors.Is(err, repositories.ErrEmailTaken):
			t.Errorf("unexpected error: %v", err)
		}
	}
	if ok != 1 {
		t.Errorf("successes = %d, want 1", ok)
	}
}

func TestConcurrentRefreshRotation(t *testing.T) {
	pool, repo := setup(t)
	ctx := context.Background()
	u := newUser(t, repo, "ada@example.com", nil)
	old := newRefresh(t, repo, u.ID, familyA, "shared", time.Now().Add(time.Hour))

	errs := runConcurrently(concurrency, func(i int) error {
		return repo.WithTx(ctx, func(tx repositories.Repository) error {
			tok, err := tx.GetRefreshTokenByHash(ctx, hash("shared"))
			if err != nil {
				return err
			}
			if tok.RevokedAt != nil {
				return repositories.ErrAlreadyRevoked
			}
			next, err := tx.CreateRefreshToken(ctx, repositories.NewRefreshToken{
				UserID: tok.UserID, FamilyID: tok.FamilyID,
				TokenHash: hash(fmt.Sprintf("next-%d", i)), ExpiresAt: time.Now().Add(time.Hour),
			})
			if err != nil {
				return err
			}
			return tx.RotateRefreshToken(ctx, tok.ID, next.ID)
		})
	})

	var ok int
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case !errors.Is(err, repositories.ErrAlreadyRevoked):
			t.Errorf("unexpected error: %v", err)
		}
	}
	if ok != 1 {
		t.Fatalf("successes = %d, want 1", ok)
	}

	// Losers rolled back, so only the original and one successor exist.
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM refresh_tokens`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("refresh token rows = %d, want 2", count)
	}
	got, _ := repo.GetRefreshTokenByHash(ctx, hash("shared"))
	if got.ID != old.ID || got.ReplacedBy == nil {
		t.Errorf("old token state: %+v", got)
	}
}

func TestConcurrentPasswordReset(t *testing.T) {
	_, repo := setup(t)
	ctx := context.Background()
	u := newUser(t, repo, "ada@example.com", nil)
	if err := repo.CreatePasswordResetToken(ctx, repositories.NewResetToken{
		UserID: u.ID, TokenHash: hash("reset"), ExpiresAt: time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	tok, err := repo.GetPasswordResetTokenByHash(ctx, hash("reset"))
	if err != nil {
		t.Fatal(err)
	}

	var wins atomic.Int32
	errs := runConcurrently(concurrency, func(int) error {
		ok, err := repo.MarkPasswordResetTokenUsed(ctx, tok.ID)
		if ok {
			wins.Add(1)
		}
		return err
	})
	for _, err := range errs {
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	}
	if wins.Load() != 1 {
		t.Errorf("true results = %d, want 1", wins.Load())
	}
}
