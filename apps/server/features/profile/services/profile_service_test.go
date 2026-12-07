package services_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/services"
)

type verifier struct{}

func (verifier) VerifyAccessToken(token string) (string, error) { return token, nil }

// ctxFor returns a context carrying userID, built through the real
// Authenticate middleware.
func ctxFor(t *testing.T, userID string) context.Context {
	t.Helper()
	var got context.Context
	h := middleware.Authenticate(verifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Context()
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+userID)
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got == nil {
		t.Fatal("authenticate did not call next")
	}
	return got
}

func strp(s string) *string { return &s }

// setup seeds user "Ada Lovelace" (username ada) and a second user "bob".
func setup(t *testing.T) (*services.Service, *fakerepo.Repo, string, string) {
	t.Helper()
	repo := fakerepo.New()
	a := repo.AddUser("Ada", "Lovelace", strp("ada"), "ada@example.com")
	b := repo.AddUser("Bob", "Builder", strp("bob"), "bob@example.com")
	return services.New(repo), repo, a, b
}

func fieldNames(t *testing.T, err error) []string {
	t.Helper()
	var ve *services.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("want *ValidationError, got %v", err)
	}
	var out []string
	for _, f := range ve.Fields {
		out = append(out, f.Field)
	}
	return out
}

func TestMissingUserIDIsUnauthorized(t *testing.T) {
	svc, _, _, _ := setup(t)
	ctx := context.Background()
	if _, err := svc.Get(ctx); !errors.Is(err, services.ErrUnauthorized) {
		t.Errorf("Get: %v", err)
	}
	if _, err := svc.Update(ctx, services.UpdateInput{FirstName: "A", LastName: "B"}); !errors.Is(err, services.ErrUnauthorized) {
		t.Errorf("Update: %v", err)
	}
}

func TestGetReturnsCallerProfile(t *testing.T) {
	svc, _, a, _ := setup(t)
	p, err := svc.Get(ctxFor(t, a))
	if err != nil {
		t.Fatal(err)
	}
	if p.FirstName != "Ada" || p.Email != "ada@example.com" || p.Skills == nil {
		t.Errorf("unexpected profile %+v", p)
	}
}

func TestUpdateTrimsAndSaves(t *testing.T) {
	svc, _, a, _ := setup(t)
	p, err := svc.Update(ctxFor(t, a), services.UpdateInput{FirstName: "  Grace ", LastName: " Hopper\t", Username: "  grace.h "})
	if err != nil {
		t.Fatal(err)
	}
	if p.FirstName != "Grace" || p.LastName != "Hopper" || p.Username == nil || *p.Username != "grace.h" {
		t.Errorf("unexpected profile %+v", p)
	}
	if p.Email != "ada@example.com" {
		t.Errorf("email changed: %q", p.Email)
	}
}

func TestEmptyUsernameClears(t *testing.T) {
	svc, _, a, _ := setup(t)
	for _, u := range []string{"", "   "} {
		p, err := svc.Update(ctxFor(t, a), services.UpdateInput{FirstName: "Ada", LastName: "L", Username: u})
		if err != nil {
			t.Fatal(err)
		}
		if p.Username != nil {
			t.Errorf("username %q: want nil, got %q", u, *p.Username)
		}
	}
}

func TestUpdateValidationNamesFields(t *testing.T) {
	long := strings.Repeat("a", 101)
	cases := []struct {
		name string
		in   services.UpdateInput
		want []string
	}{
		{"empty first", services.UpdateInput{FirstName: "  ", LastName: "B"}, []string{"first_name"}},
		{"empty last", services.UpdateInput{FirstName: "A", LastName: ""}, []string{"last_name"}},
		{"long first", services.UpdateInput{FirstName: long, LastName: "B"}, []string{"first_name"}},
		{"long last", services.UpdateInput{FirstName: "A", LastName: long}, []string{"last_name"}},
		{"short username", services.UpdateInput{FirstName: "A", LastName: "B", Username: "ab"}, []string{"username"}},
		{"long username", services.UpdateInput{FirstName: "A", LastName: "B", Username: long}, []string{"username"}},
		{"bad chars", services.UpdateInput{FirstName: "A", LastName: "B", Username: "a b!"}, []string{"username"}},
		{"all bad", services.UpdateInput{Username: "x"}, []string{"first_name", "last_name", "username"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, _, a, _ := setup(t)
			ctx := ctxFor(t, a)
			_, err := svc.Update(ctx, tc.in)
			if !errors.Is(err, services.ErrInvalidInput) {
				t.Fatalf("got %v, want ErrInvalidInput", err)
			}
			got := fieldNames(t, err)
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("fields %v, want %v", got, tc.want)
			}
			p, err := svc.Get(ctx)
			if err != nil || p.FirstName != "Ada" || p.LastName != "Lovelace" || *p.Username != "ada" {
				t.Errorf("profile changed after failed update: %+v, %v", p, err)
			}
		})
	}
}

func TestMultibyteNamesCountRunes(t *testing.T) {
	svc, _, a, _ := setup(t)
	name := strings.Repeat("é", 100) // 200 bytes, 100 runes
	if _, err := svc.Update(ctxFor(t, a), services.UpdateInput{FirstName: name, LastName: "B"}); err != nil {
		t.Errorf("100 runes should pass: %v", err)
	}
}

func TestUsernameTakenIgnoringCase(t *testing.T) {
	svc, _, a, _ := setup(t)
	ctx := ctxFor(t, a)
	_, err := svc.Update(ctx, services.UpdateInput{FirstName: "X", LastName: "Y", Username: "BOB"})
	if !errors.Is(err, services.ErrUsernameTaken) {
		t.Fatalf("got %v, want ErrUsernameTaken", err)
	}
	p, err := svc.Get(ctx)
	if err != nil || p.FirstName != "Ada" || *p.Username != "ada" {
		t.Errorf("profile changed: %+v, %v", p, err)
	}
}

func TestKeepingOwnUsernameIsAllowed(t *testing.T) {
	svc, _, a, _ := setup(t)
	if _, err := svc.Update(ctxFor(t, a), services.UpdateInput{FirstName: "Ada", LastName: "L", Username: "ADA"}); err != nil {
		t.Errorf("own username with new case: %v", err)
	}
}

func TestUnknownUserIsNotFound(t *testing.T) {
	svc, _, _, _ := setup(t)
	ctx := ctxFor(t, "33333333-3333-4333-8333-333333333333")
	if _, err := svc.Get(ctx); !errors.Is(err, services.ErrNotFound) {
		t.Errorf("Get: %v", err)
	}
	if _, err := svc.Update(ctx, services.UpdateInput{FirstName: "A", LastName: "B"}); !errors.Is(err, services.ErrNotFound) {
		t.Errorf("Update: %v", err)
	}
}

func TestRepositoryErrorsAreWrapped(t *testing.T) {
	svc, repo, a, _ := setup(t)
	boom := errors.New("boom")
	repo.SetError(boom)
	if _, err := svc.Get(ctxFor(t, a)); !errors.Is(err, boom) {
		t.Errorf("Get: %v", err)
	}
	if _, err := svc.Update(ctxFor(t, a), services.UpdateInput{FirstName: "A", LastName: "B"}); !errors.Is(err, boom) {
		t.Errorf("Update: %v", err)
	}
}
