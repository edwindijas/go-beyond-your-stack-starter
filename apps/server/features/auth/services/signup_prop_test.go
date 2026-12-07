package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode"

	"pgregory.net/rapid"
)

// suPad surrounds s with arbitrary whitespace.
func suPad(t *rapid.T, label, s string) string {
	ws := rapid.StringMatching(`[ \t\n]{0,4}`)
	return ws.Draw(t, label+"_pre") + s + ws.Draw(t, label+"_post")
}

// suRandomCase flips the case of each letter at random.
func suRandomCase(t *rapid.T, label, s string) string {
	out := []rune(s)
	flips := rapid.SliceOfN(rapid.Bool(), len(out), len(out)).Draw(t, label)
	for i, r := range out {
		if flips[i] {
			out[i] = unicode.ToUpper(r)
		} else {
			out[i] = unicode.ToLower(r)
		}
	}
	return string(out)
}

// suCore holds the trimmed, valid values behind a generated input.
type suCore struct {
	first, last, username, email string
}

// suDrawValid draws a valid, unpadded signup input and its core values.
func suDrawValid(t *rapid.T) (SignUpInput, suCore) {
	core := suCore{
		first:    rapid.StringMatching(`[A-Za-z]{1,50}`).Draw(t, "first"),
		last:     rapid.StringMatching(`[A-Za-z]{1,50}`).Draw(t, "last"),
		username: rapid.StringMatching(`[A-Za-z0-9_.-]{3,30}`).Draw(t, "username"),
		email:    rapid.StringMatching(`[A-Za-z0-9]{1,20}@[A-Za-z]{1,10}\.[a-z]{2,3}`).Draw(t, "email"),
	}
	in := SignUpInput{
		FirstName: core.first,
		LastName:  core.last,
		Username:  core.username,
		Email:     core.email,
		Password:  rapid.StringMatching(`[A-Za-z0-9 ]{8,72}`).Draw(t, "password"),
	}
	return in, core
}

// Feature: user-auth-and-skills, Property 5: Signup normalisation
// **Validates: Requirements 8.2**
func TestSignupPropNormalisation(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		svc, repo := newTestService(t)
		in, core := suDrawValid(rt)
		in.FirstName = suPad(rt, "fn", in.FirstName)
		in.LastName = suPad(rt, "ln", in.LastName)
		in.Username = suPad(rt, "un", in.Username)
		in.Email = suRandomCase(rt, "emailcase", suPad(rt, "em", core.email))

		res, err := svc.SignUp(context.Background(), in)
		if err != nil {
			rt.Fatalf("valid input rejected: %v (%+v)", err, in)
		}
		wantEmail := strings.ToLower(core.email)
		check := func(where string, first, last, email string, username *string) {
			if first != core.first || last != core.last {
				rt.Fatalf("%s: names not trimmed: %q %q", where, first, last)
			}
			if username == nil || *username != core.username {
				rt.Fatalf("%s: username not trimmed: %v", where, username)
			}
			if email != wantEmail {
				rt.Fatalf("%s: email = %q, want %q", where, email, wantEmail)
			}
		}
		u := res.User
		check("result", u.FirstName, u.LastName, u.Email, u.Username)
		stored, err := repo.GetByEmail(context.Background(), wantEmail)
		if err != nil {
			rt.Fatalf("stored user not found: %v", err)
		}
		check("stored", stored.FirstName, stored.LastName, stored.Email, stored.Username)
	})
}

// Feature: user-auth-and-skills, Property 6: Signup validation
// **Validates: Requirements 8.3, 8.4, 8.5, 8.6**
func TestSignupPropValidation(t *testing.T) {
	t.Run("all valid succeeds", func(t *testing.T) {
		rapid.Check(t, func(rt *rapid.T) {
			svc, _ := newTestService(t)
			in, _ := suDrawValid(rt)
			if _, err := svc.SignUp(context.Background(), in); err != nil {
				rt.Fatalf("valid input rejected: %v (%+v)", err, in)
			}
		})
	})

	t.Run("exactly one invalid field is rejected", func(t *testing.T) {
		rapid.Check(t, func(rt *rapid.T) {
			svc, repo := newTestService(t)
			in, _ := suDrawValid(rt)
			field := rapid.SampledFrom([]string{"first_name", "last_name", "email", "username", "password"}).Draw(rt, "field")
			badName := rapid.OneOf(
				rapid.StringMatching(`[ \t\n]{0,5}`),
				rapid.StringMatching(`[A-Za-z]{101,130}`),
			)
			switch field {
			case "first_name":
				in.FirstName = badName.Draw(rt, "bad")
			case "last_name":
				in.LastName = badName.Draw(rt, "bad")
			case "email":
				in.Email = rapid.OneOf(
					rapid.StringMatching(`[A-Za-z0-9]{1,30}`),                  // no '@'
					rapid.StringMatching(`[a-z]{250,260}@x\.com`),              // over 255 characters
					rapid.StringMatching(`[A-Za-z0-9]{1,10}@`),                 // no domain
					rapid.StringMatching(`[A-Za-z0-9]{1,10}@[a-z]{1,5} [a-z]`), // space in domain
				).Draw(rt, "bad")
			case "username":
				in.Username = rapid.OneOf(
					rapid.StringMatching(`[A-Za-z0-9_.-]{1,2}`),                 // too short
					rapid.StringMatching(`[A-Za-z0-9_.-]{101,120}`),             // too long
					rapid.StringMatching(`[A-Za-z0-9]{1,5}[ !@#$%/][a-z]{1,5}`), // bad character
				).Draw(rt, "bad")
			case "password":
				in.Password = rapid.OneOf(
					rapid.StringMatching(`[A-Za-z0-9]{0,7}`),
					rapid.StringMatching(`[A-Za-z0-9]{73,100}`),
				).Draw(rt, "bad")
			}

			_, err := svc.SignUp(context.Background(), in)
			var ve *ValidationError
			if !errors.Is(err, ErrInvalidInput) || !errors.As(err, &ve) {
				rt.Fatalf("field %s: want ErrInvalidInput, got %v (%+v)", field, err, in)
			}
			if len(ve.Fields) != 1 || ve.Fields[0].Field != field {
				rt.Fatalf("field %s: reported fields = %+v", field, ve.Fields)
			}
			if repo.UserCount() != 0 {
				rt.Fatal("user created for invalid input")
			}
		})
	})
}

// Feature: user-auth-and-skills, Property 7: Duplicate identities are rejected
// **Validates: Requirements 8.8, 8.9**
func TestSignupPropDuplicatesRejected(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		svc, repo := newTestService(t)
		ctx := context.Background()
		tail := rapid.StringMatching(`[a-z0-9]{3,12}`).Draw(rt, "tail")
		existing := SignUpInput{
			FirstName: "First", LastName: "User",
			Username: "first_" + tail,
			Email:    "first." + tail + "@example.com",
			Password: "correct horse",
		}
		if _, err := svc.SignUp(ctx, existing); err != nil {
			rt.Fatalf("seed signup: %v", err)
		}

		dupEmail := rapid.Bool().Draw(rt, "dupEmail")
		in := SignUpInput{
			FirstName: "Second", LastName: "User",
			Username: "second_" + tail,
			Email:    "second." + tail + "@example.org",
			Password: "correct horse",
		}
		var want error
		if dupEmail {
			in.Email = suPad(rt, "em", suRandomCase(rt, "emailcase", existing.Email))
			want = ErrEmailTaken
		} else {
			in.Username = suPad(rt, "un", suRandomCase(rt, "usercase", existing.Username))
			want = ErrUsernameTaken
		}

		if _, err := svc.SignUp(ctx, in); !errors.Is(err, want) {
			rt.Fatalf("want %v, got %v (%+v)", want, err, in)
		}
		if n := repo.UserCount(); n != 1 {
			rt.Fatalf("user count = %d, want 1", n)
		}
	})
}
