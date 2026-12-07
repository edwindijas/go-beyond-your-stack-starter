package token

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Feature: user-auth-and-skills, Property 3: Access token round trip and expiry
// **Validates: Requirements 10.1, 10.2**
func TestAccessTokenRoundTripAndExpiryProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		userID := rapid.StringMatching(`[A-Za-z0-9-]{1,40}`).Draw(t, "userID")
		secret := rapid.SliceOfN(rapid.Byte(), 32, 64).Draw(t, "secret")
		ttlSecs := rapid.Int64Range(1, 30*24*3600).Draw(t, "ttlSecs")
		issuedSecs := rapid.Int64Range(1, 4_000_000_000).Draw(t, "issuedSecs")

		ttl := time.Duration(ttlSecs) * time.Second
		issuedAt := time.Unix(issuedSecs, 0).UTC()
		now := issuedAt
		iss := NewIssuer(secret, ttl, func() time.Time { return now })

		tok, exp, err := iss.IssueAccessToken(userID)
		if err != nil {
			t.Fatalf("issue: %v", err)
		}
		if want := issuedAt.Add(ttl); !exp.Equal(want) {
			t.Fatalf("expiry = %v, want %v", exp, want)
		}

		// Any time in [t, t+TTL) verifies to the same user id.
		before := rapid.Int64Range(0, ttlSecs-1).Draw(t, "beforeOffset")
		now = issuedAt.Add(time.Duration(before) * time.Second)
		got, err := iss.VerifyAccessToken(tok)
		if err != nil {
			t.Fatalf("verify before expiry: %v", err)
		}
		if got != userID {
			t.Fatalf("user id = %q, want %q", got, userID)
		}

		// At or after t+TTL verification fails with ErrExpiredToken.
		after := rapid.Int64Range(0, 10*365*24*3600).Draw(t, "afterOffset")
		now = issuedAt.Add(ttl + time.Duration(after)*time.Second)
		if _, err := iss.VerifyAccessToken(tok); !errors.Is(err, ErrExpiredToken) {
			t.Fatalf("verify at/after expiry: err = %v, want ErrExpiredToken", err)
		}
	})
}

// Feature: user-auth-and-skills, Property 3 (opaque tokens): hash consistency and entropy
// **Validates: Requirements 10.1, 10.2**
func TestNewOpaqueHashConsistencyProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		raw, hash, err := NewOpaque()
		if err != nil {
			t.Fatalf("NewOpaque: %v", err)
		}
		if !bytes.Equal(hash, Hash(raw)) {
			t.Fatalf("returned hash does not equal Hash(raw)")
		}
		if len(hash) != 32 {
			t.Fatalf("hash length = %d, want 32", len(hash))
		}
		decoded, err := enc.DecodeString(raw)
		if err != nil {
			t.Fatalf("raw is not base64url: %v", err)
		}
		if len(decoded) != 32 {
			t.Fatalf("raw entropy = %d bytes, want 32", len(decoded))
		}
		raw2, _, err := NewOpaque()
		if err != nil {
			t.Fatalf("NewOpaque: %v", err)
		}
		if raw == raw2 {
			t.Fatalf("two opaque tokens collided")
		}
	})
}
