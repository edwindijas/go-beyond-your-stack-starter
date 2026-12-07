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

func newTestService(t *testing.T) (*AuthService, *fakerepo.Repo) {
	t.Helper()
	now := func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	repo := fakerepo.New()
	repo.SetClock(now)
	svc := NewAuthService(
		repo,
		password.NewHasher(4),
		token.NewIssuer([]byte("test-secret-test-secret-test-secret"), 15*time.Minute, now),
		mailer.NewLogMailer(nil),
		now,
		Config{RefreshTokenTTL: 24 * time.Hour, ResetTokenTTL: 30 * time.Minute, BcryptCost: 4},
	)
	return svc, repo
}

func validInput() SignUpInput {
	return SignUpInput{
		FirstName: "  Ada ", LastName: " Lovelace ", Username: " Ada_L ",
		Email: "  Ada@Example.COM ", Password: "correct horse",
	}
}

func TestSignUpNormalisesAndIssuesTokens(t *testing.T) {
	svc, repo := newTestService(t)
	res, err := svc.SignUp(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	u := res.User
	if u.FirstName != "Ada" || u.LastName != "Lovelace" || u.Email != "ada@example.com" ||
		u.Username == nil || *u.Username != "Ada_L" {
		t.Fatalf("not normalised: %+v", u)
	}
	if u.PasswordHash == "" || strings.Contains(u.PasswordHash, "correct horse") {
		t.Fatal("password not hashed")
	}
	if res.AccessToken == "" || res.RefreshToken == "" || !res.RefreshTokenExpiresAt.After(res.AccessTokenExpiresAt) {
		t.Fatalf("bad tokens: %+v", res)
	}
	if repo.UserCount() != 1 {
		t.Fatal("user not stored")
	}
}

func TestSignUpWithoutUsername(t *testing.T) {
	svc, _ := newTestService(t)
	in := validInput()
	in.Username = "   "
	res, err := svc.SignUp(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if res.User.Username != nil {
		t.Fatal("username should be nil")
	}
}

func TestSignUpValidation(t *testing.T) {
	cases := map[string]func(*SignUpInput){
		"first_name": func(in *SignUpInput) { in.FirstName = "   " },
		"last_name":  func(in *SignUpInput) { in.LastName = strings.Repeat("a", 101) },
		"email":      func(in *SignUpInput) { in.Email = "not-an-email" },
		"username":   func(in *SignUpInput) { in.Username = "a b" },
		"password":   func(in *SignUpInput) { in.Password = strings.Repeat("p", 73) },
	}
	for field, mutate := range cases {
		t.Run(field, func(t *testing.T) {
			svc, repo := newTestService(t)
			in := validInput()
			mutate(&in)
			_, err := svc.SignUp(context.Background(), in)
			var ve *ValidationError
			if !errors.Is(err, ErrInvalidInput) || !errors.As(err, &ve) {
				t.Fatalf("want invalid input, got %v", err)
			}
			if len(ve.Fields) != 1 || ve.Fields[0].Field != field {
				t.Fatalf("fields = %+v", ve.Fields)
			}
			if repo.UserCount() != 0 {
				t.Fatal("user created")
			}
		})
	}
}

func TestSignUpShortPassword(t *testing.T) {
	svc, _ := newTestService(t)
	in := validInput()
	in.Password = "short"
	if _, err := svc.SignUp(context.Background(), in); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("got %v", err)
	}
}

func TestSignUpDuplicates(t *testing.T) {
	svc, repo := newTestService(t)
	if _, err := svc.SignUp(context.Background(), validInput()); err != nil {
		t.Fatal(err)
	}
	dupEmail := validInput()
	dupEmail.Username = "other"
	dupEmail.Email = "ADA@example.com"
	if _, err := svc.SignUp(context.Background(), dupEmail); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("want ErrEmailTaken, got %v", err)
	}
	dupName := validInput()
	dupName.Email = "other@example.com"
	dupName.Username = "ada_l"
	if _, err := svc.SignUp(context.Background(), dupName); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("want ErrUsernameTaken, got %v", err)
	}
	if repo.UserCount() != 1 {
		t.Fatalf("users = %d", repo.UserCount())
	}
}
