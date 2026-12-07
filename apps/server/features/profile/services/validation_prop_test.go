package services_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/services"
)

type pvVerifier struct{}

func (pvVerifier) VerifyAccessToken(token string) (string, error) { return token, nil }

// pvCtx returns a context carrying userID, built through the real
// Authenticate middleware.
func pvCtx(t *rapid.T, userID string) context.Context {
	var got context.Context
	h := middleware.Authenticate(pvVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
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

const pvUsernameChars = "ABCXYZabcxyz0189_.-"

// pvPad wraps s in random leading and trailing whitespace.
func pvPad(t *rapid.T, s, label string) string {
	ws := rapid.StringOfN(rapid.SampledFrom([]rune(" \t\n\u00a0")), 0, 3, -1)
	return ws.Draw(t, label+"_lead") + s + ws.Draw(t, label+"_trail")
}

// pvName draws a name that is often near the 1 and 100 rune limits, padded
// with whitespace, or fully arbitrary.
func pvName(t *rapid.T, label string) string {
	if rapid.Bool().Draw(t, label+"_arbitrary") {
		return rapid.String().Draw(t, label)
	}
	core := rapid.StringOfN(rapid.SampledFrom([]rune("aZ é世_ -")), 0, 102, -1).Draw(t, label+"_core")
	return pvPad(t, core, label)
}

// pvUsername draws a username that is mostly made of allowed characters,
// sometimes with one disallowed character, near the 3 and 100 limits.
func pvUsername(t *rapid.T) string {
	if rapid.Bool().Draw(t, "username_arbitrary") {
		return rapid.String().Draw(t, "username")
	}
	core := rapid.StringOfN(rapid.SampledFrom([]rune(pvUsernameChars)), 0, 102, -1).Draw(t, "username_core")
	if rapid.Bool().Draw(t, "username_bad_char") && core != "" {
		bad := rapid.SampledFrom([]string{" ", "@", "é", "/", "世"}).Draw(t, "bad")
		i := rapid.IntRange(0, utf8.RuneCountInString(core)).Draw(t, "bad_at")
		r := []rune(core)
		core = string(r[:i]) + bad + string(r[i:])
	}
	return pvPad(t, core, "username")
}

// pvName and username oracles are written without the service's regexp.
func pvValidName(trimmed string) bool {
	n := utf8.RuneCountInString(trimmed)
	return n >= 1 && n <= 100
}

func pvValidUsername(trimmed string) bool {
	if trimmed == "" {
		return true
	}
	n := utf8.RuneCountInString(trimmed)
	if n < 3 || n > 100 {
		return false
	}
	for _, r := range trimmed {
		if !strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_.-", r) {
			return false
		}
	}
	return true
}

// Feature: profile-and-skills-management, Property 1: Profile input validation and normalisation
//
// **Validates: Requirements 3.2, 3.3, 3.4, 3.8, 3.10**
func TestProp_ProfileInputValidationAndNormalisation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo := fakerepo.New()
		oldUser := "old_user"
		const email = "ada@example.com"
		id := repo.AddUser("Ada", "Lovelace", &oldUser, email)
		svc := services.New(repo)
		ctx := pvCtx(t, id)

		before, err := repo.Get(ctx, id)
		if err != nil {
			t.Fatal(err)
		}

		in := services.UpdateInput{
			FirstName: pvName(t, "first"),
			LastName:  pvName(t, "last"),
			Username:  pvUsername(t),
		}
		first, last, uname := strings.TrimSpace(in.FirstName), strings.TrimSpace(in.LastName), strings.TrimSpace(in.Username)
		wantOK := pvValidName(first) && pvValidName(last) && pvValidUsername(uname)

		got, err := svc.Update(ctx, in)
		after, gerr := repo.Get(ctx, id)
		if gerr != nil {
			t.Fatal(gerr)
		}

		if !wantOK {
			if !errors.Is(err, services.ErrInvalidInput) {
				t.Fatalf("input %+v: want ErrInvalidInput, got %v", in, err)
			}
			if !reflect.DeepEqual(before, after) {
				t.Fatalf("rejected update changed profile: before %+v after %+v", before, after)
			}
			return
		}

		if err != nil {
			t.Fatalf("input %+v: want accept, got %v", in, err)
		}
		if after.FirstName != first || after.LastName != last {
			t.Fatalf("stored names %q %q, want %q %q", after.FirstName, after.LastName, first, last)
		}
		if uname == "" {
			if after.Username != nil {
				t.Fatalf("empty username stored as %q, want nil", *after.Username)
			}
		} else if after.Username == nil || *after.Username != uname {
			t.Fatalf("stored username %v, want %q", after.Username, uname)
		}
		if after.Email != email || got.Email != email {
			t.Fatalf("email changed: stored %q returned %q", after.Email, got.Email)
		}
		if !reflect.DeepEqual(got, after) {
			t.Fatalf("returned profile %+v differs from stored %+v", got, after)
		}
	})
}
