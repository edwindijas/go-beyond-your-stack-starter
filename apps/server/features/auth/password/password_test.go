package password

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashVerify(t *testing.T) {
	h := NewHasher(bcrypt.MinCost)
	hash, err := h.Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "correct horse" {
		t.Fatal("hash equals plaintext")
	}
	if !h.Verify(hash, "correct horse") {
		t.Error("expected match")
	}
	if h.Verify(hash, "wrong") {
		t.Error("expected mismatch")
	}
	if h.Verify("not-a-hash", "x") {
		t.Error("malformed hash must not verify")
	}
}

func TestHashTooLong(t *testing.T) {
	h := NewHasher(bcrypt.MinCost)
	if _, err := h.Hash(strings.Repeat("a", 72)); err != nil {
		t.Fatalf("72 bytes should be accepted: %v", err)
	}
	if _, err := h.Hash(strings.Repeat("a", 73)); !errors.Is(err, ErrTooLong) {
		t.Fatalf("want ErrTooLong, got %v", err)
	}
}

func TestNewHasherCost(t *testing.T) {
	if got := NewHasher(4).Cost(); got != 4 {
		t.Errorf("cost = %d", got)
	}
	if got := NewHasher(99).Cost(); got != DefaultCost {
		t.Errorf("cost = %d, want default", got)
	}
}
