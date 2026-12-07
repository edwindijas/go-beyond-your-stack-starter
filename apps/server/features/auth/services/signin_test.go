package services

import (
	"context"
	"errors"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
)

func signinSetup(t *testing.T) (*AuthService, *fakerepo.Repo, repositories.User) {
	t.Helper()
	svc, repo := newTestService(t)
	res, err := svc.SignUp(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	return svc, repo, res.User
}

func TestSignInSuccess(t *testing.T) {
	svc, repo, u := signinSetup(t)
	res, err := svc.SignIn(context.Background(), SignInInput{Email: "  ADA@example.com ", Password: "correct horse"})
	if err != nil {
		t.Fatal(err)
	}
	if res.User.ID != u.ID || res.AccessToken == "" || res.RefreshToken == "" {
		t.Fatalf("bad result: %+v", res)
	}
	if res.User.LastLoginAt == nil || !res.User.LastLoginAt.Equal(svc.clock()) {
		t.Fatalf("last_login_at = %v", res.User.LastLoginAt)
	}
	stored, _ := repo.GetByID(context.Background(), u.ID)
	if stored.LastLoginAt == nil {
		t.Fatal("last login not stored")
	}
	// signup and signin each start their own family.
	toks := repo.RefreshTokens()
	if len(toks) != 2 || toks[0].FamilyID == toks[1].FamilyID {
		t.Fatalf("want two distinct families, got %+v", toks)
	}
}

func TestSignInInvalidCredentials(t *testing.T) {
	svc, repo, u := signinSetup(t)
	if err := repo.Deactivate(context.Background(), u.ID); err != nil {
		t.Fatal(err)
	}
	cases := map[string]SignInInput{
		"unknown email": {Email: "nobody@example.com", Password: "correct horse"},
		// The only user is inactive, so both cases below hit the inactive/wrong paths.
		"wrong password": {Email: "ada@example.com", Password: "wrong password"},
		"inactive":       {Email: "ada@example.com", Password: "correct horse"},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			before := len(repo.RefreshTokens())
			if _, err := svc.SignIn(context.Background(), in); !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("got %v", err)
			}
			if len(repo.RefreshTokens()) != before {
				t.Fatal("tokens issued")
			}
		})
	}
}

func TestSignInMissingFields(t *testing.T) {
	svc, _, _ := signinSetup(t)
	for name, in := range map[string]SignInInput{
		"email":    {Email: "  ", Password: "x"},
		"password": {Email: "ada@example.com"},
	} {
		t.Run(name, func(t *testing.T) {
			var ve *ValidationError
			err := func() error { _, e := svc.SignIn(context.Background(), in); return e }()
			if !errors.Is(err, ErrInvalidInput) || !errors.As(err, &ve) || ve.Fields[0].Field != name {
				t.Fatalf("got %v", err)
			}
		})
	}
}
