package main

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	conceptsseeds "github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/seeds"
)

// fake returns a seeder that appends its name to calls and returns err.
func fake(name string, calls *[]string, err error) seeder {
	return seeder{name: name, run: func(context.Context, *pgxpool.Pool) error {
		*calls = append(*calls, name)
		return err
	}}
}

// Validates: Requirements 10.1
func TestNewSeedersOrder(t *testing.T) {
	list := newSeeders("")
	if len(list) != 2 || list[0].name != "skills" || list[1].name != "concepts" {
		t.Fatalf("seeders = %+v, want skills then concepts", list)
	}
}

// Validates: Requirements 10.1, 10.2
func TestRunSeedersSuccess(t *testing.T) {
	var calls []string
	code := runSeeders(context.Background(), nil, []seeder{
		fake("skills", &calls, nil), fake("concepts", &calls, nil),
	})
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if len(calls) != 2 || calls[0] != "skills" || calls[1] != "concepts" {
		t.Fatalf("calls = %v, want [skills concepts]", calls)
	}
}

// Validates: Requirements 10.3
func TestRunSeedersFailure(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name      string
		first     error
		second    error
		wantCalls int
	}{
		{"first fails", boom, nil, 1},
		{"second fails", nil, boom, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			code := runSeeders(context.Background(), nil, []seeder{
				fake("skills", &calls, tt.first), fake("concepts", &calls, tt.second),
			})
			if code != 1 {
				t.Fatalf("exit = %d, want 1", code)
			}
			if len(calls) != tt.wantCalls {
				t.Fatalf("calls = %v, want %d", calls, tt.wantCalls)
			}
		})
	}
}

// Validates: Requirements 10.4
func TestCatalogueDirReachesConceptsSeeder(t *testing.T) {
	orig := seedConcepts
	t.Cleanup(func() { seedConcepts = orig })

	for _, dir := range []string{"", "custom/dir"} {
		var got conceptsseeds.Options
		seedConcepts = func(_ context.Context, _ *pgxpool.Pool, opts conceptsseeds.Options) error {
			got = opts
			return nil
		}
		list := newSeeders(dir)
		if err := list[1].run(context.Background(), nil); err != nil {
			t.Fatalf("concepts run: %v", err)
		}
		if got.Root != dir {
			t.Errorf("Root = %q, want %q", got.Root, dir)
		}
	}
}
