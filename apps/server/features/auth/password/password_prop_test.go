package password

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"pgregory.net/rapid"
)

// Feature: user-auth-and-skills, Property 1: Password hash round trip
//
// **Validates: Requirements 7.1, 7.2, 7.3, 7.4**
func TestPropPasswordHashRoundTrip(t *testing.T) {
	h := NewHasher(bcrypt.MinCost)
	rapid.Check(t, func(t *rapid.T) {
		// Length >= 8 keeps the "hash contains plain" check free of chance
		// collisions with the hash's own base64 alphabet.
		pw := rapid.StringOfN(rapid.RuneFrom([]rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 !#%&")), 8, MaxBytes, -1).Draw(t, "password")
		other := rapid.StringN(0, MaxBytes, MaxBytes).
			Filter(func(s string) bool { return s != pw }).Draw(t, "other")

		h1, err := h.Hash(pw)
		if err != nil {
			t.Fatalf("hash: %v", err)
		}
		h2, err := h.Hash(pw)
		if err != nil {
			t.Fatalf("hash again: %v", err)
		}
		if !h.Verify(h1, pw) {
			t.Fatal("Verify(hash, password) = false, want true")
		}
		if h.Verify(h1, other) {
			t.Fatalf("Verify accepted different password %q", other)
		}
		if h1 == h2 {
			t.Fatal("two hashes of the same password are equal")
		}
		if strings.Contains(h1, pw) || strings.Contains(h2, pw) {
			t.Fatal("hash contains the plain password")
		}
	})
}

// Feature: user-auth-and-skills, Property 2: Over-long passwords are rejected
//
// **Validates: Requirements 7.5**
func TestPropPasswordTooLongRejected(t *testing.T) {
	h := NewHasher(bcrypt.MinCost)
	rapid.Check(t, func(t *rapid.T) {
		pw := rapid.StringN(MaxBytes+1, MaxBytes+200, -1).Draw(t, "password")
		hash, err := h.Hash(pw)
		if !errors.Is(err, ErrTooLong) {
			t.Fatalf("err = %v, want ErrTooLong", err)
		}
		if hash != "" {
			t.Fatalf("hash = %q, want empty", hash)
		}
	})
}
