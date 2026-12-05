package services

import (
	"context"
	"errors"
	"testing"

	"pgregory.net/rapid"
)

// stubRepo is a StatusRepository stub returning a fixed value and error.
type stubRepo struct {
	value string
	err   error
}

func (s stubRepo) GetStatus(ctx context.Context) (string, error) {
	return s.value, s.err
}

// Feature: go-feature-based-backend-init, Property 2: Service returns the repository's value unchanged
// **Validates: Requirements 3.5, 9.5**
func TestProperty_ServiceReturnsRepositoryValueUnchanged(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		want := rapid.String().Draw(t, "value")
		svc := NewStatusService(stubRepo{value: want})

		got, err := svc.GetStatus(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestStatusService_GetStatus_ReturnsStubValue(t *testing.T) {
	svc := NewStatusService(stubRepo{value: "ok"})
	got, err := svc.GetStatus(context.Background())
	if err != nil || got != "ok" {
		t.Fatalf("got (%q, %v), want (\"ok\", nil)", got, err)
	}
}

func TestStatusService_GetStatus_PropagatesRepositoryError(t *testing.T) {
	wantErr := errors.New("repo failure")
	svc := NewStatusService(stubRepo{err: wantErr})
	_, err := svc.GetStatus(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("got error %v, want %v", err, wantErr)
	}
}
