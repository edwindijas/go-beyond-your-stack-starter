package services

import (
	"context"
	"errors"
	"testing"
)

const (
	cpOld = "correct horse"
	cpNew = "battery staple"
)

func TestChangePasswordSuccess(t *testing.T) {
	svc, repo, u := signinSetup(t)
	ctx := context.Background()
	res, err := svc.ChangePassword(ctx, u.ID, cpOld, cpNew)
	if err != nil {
		t.Fatal(err)
	}
	if res.AccessToken == "" || res.RefreshToken == "" || res.User.ID != u.ID {
		t.Fatalf("bad result: %+v", res)
	}
	stored, _ := repo.GetByID(ctx, u.ID)
	if stored.PasswordHash == "" || stored.PasswordHash == u.PasswordHash {
		t.Fatal("hash not replaced")
	}
	if _, err := svc.SignIn(ctx, SignInInput{Email: "ada@example.com", Password: cpNew}); err != nil {
		t.Fatalf("sign in with new password: %v", err)
	}
	if _, err := svc.SignIn(ctx, SignInInput{Email: "ada@example.com", Password: cpOld}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("old password still works: %v", err)
	}
}

func TestChangePasswordRevokesOldSessions(t *testing.T) {
	svc, repo, u := signinSetup(t)
	before := repo.RefreshTokens()
	res, err := svc.ChangePassword(context.Background(), u.ID, cpOld, cpNew)
	if err != nil {
		t.Fatal(err)
	}
	active := 0
	for _, tok := range repo.RefreshTokens() {
		if tok.RevokedAt == nil {
			active++
		}
	}
	if len(before) == 0 || active != 1 {
		t.Fatalf("active refresh tokens = %d, want 1 (the new session)", active)
	}
	if _, err := svc.Refresh(context.Background(), res.RefreshToken); err != nil {
		t.Fatalf("new session refresh: %v", err)
	}
}

func TestChangePasswordRejections(t *testing.T) {
	svc, repo, u := signinSetup(t)
	ctx := context.Background()
	cases := []struct {
		name     string
		user     string
		cur, new string
		want     error
	}{
		{"wrong current", u.ID, "not the password", cpNew, ErrIncorrectPassword},
		{"missing current", u.ID, "", cpNew, ErrInvalidInput},
		{"short new", u.ID, cpOld, "short", ErrInvalidInput},
		{"too long new", u.ID, cpOld, string(make([]byte, 73)), ErrInvalidInput},
		{"same password", u.ID, cpOld, cpOld, ErrInvalidInput},
		{"unknown user", "00000000-0000-4000-8000-000000000000", cpOld, cpNew, ErrUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.ChangePassword(ctx, tc.user, tc.cur, tc.new); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			stored, _ := repo.GetByID(ctx, u.ID)
			if stored.PasswordHash != u.PasswordHash {
				t.Fatal("hash changed on a rejected request")
			}
		})
	}
}

func TestChangePasswordInactiveUser(t *testing.T) {
	svc, repo, u := signinSetup(t)
	ctx := context.Background()
	if err := repo.Deactivate(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ChangePassword(ctx, u.ID, cpOld, cpNew); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("got %v", err)
	}
}
