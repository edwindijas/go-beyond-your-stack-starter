package repositories

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestMapError(t *testing.T) {
	pg := func(code, constraint string) error {
		return &pgconn.PgError{Code: code, ConstraintName: constraint}
	}

	tests := []struct {
		name string
		op   string
		err  error
		want error
	}{
		{"no rows on get", opGet, pgx.ErrNoRows, ErrNotFound},
		{"no rows on update", opUpdate, pgx.ErrNoRows, ErrNotFound},
		{"wrapped no rows", opGet, fmt.Errorf("scan: %w", pgx.ErrNoRows), ErrNotFound},
		{"unique parent constraint on create", opCreate, pg(pgUniqueViolation, constraintNameParentUnique), ErrDuplicateName},
		{"unique root constraint on create", opCreate, pg(pgUniqueViolation, constraintNameRootUnique), ErrDuplicateName},
		{"unique parent constraint on update", opUpdate, pg(pgUniqueViolation, constraintNameParentUnique), ErrDuplicateName},
		{"unique root constraint on update", opUpdate, pg(pgUniqueViolation, constraintNameRootUnique), ErrDuplicateName},
		{"fk violation on create", opCreate, pg(pgFKViolation, constraintParentFK), ErrParentNotFound},
		{"fk violation on update", opUpdate, pg(pgFKViolation, constraintParentFK), ErrParentNotFound},
		{"fk violation on delete", opDelete, pg(pgFKViolation, constraintParentFK), ErrHasChildren},
		{"restrict violation on delete", opDelete, pg(pgRestrictViolation, constraintParentFK), ErrHasChildren},
		{"check violation no self parent", opUpdate, pg(pgCheckViolation, constraintNoSelfParent), ErrInvalidHierarchy},
		{"wrapped pg error", opCreate, fmt.Errorf("exec: %w", pg(pgUniqueViolation, constraintNameRootUnique)), ErrDuplicateName},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapError(tt.op, tt.err)
			if !errors.Is(got, tt.want) {
				t.Fatalf("mapError(%q, %v) = %v, want %v", tt.op, tt.err, got, tt.want)
			}
		})
	}
}

func TestMapError_Nil(t *testing.T) {
	if got := mapError(opGet, nil); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
}

func TestMapError_UnmappedErrorsAreWrapped(t *testing.T) {
	sentinel := errors.New("connection reset")
	sentinels := []error{ErrNotFound, ErrDuplicateName, ErrParentNotFound, ErrHasChildren, ErrInvalidHierarchy}

	tests := []struct {
		name string
		op   string
		err  error
	}{
		{"plain error", opGet, sentinel},
		{"unique violation with unknown constraint", opCreate, &pgconn.PgError{Code: pgUniqueViolation, ConstraintName: "other_key"}},
		{"fk violation with unknown constraint", opDelete, &pgconn.PgError{Code: pgFKViolation, ConstraintName: "other_fkey"}},
		{"restrict violation with unknown constraint", opDelete, &pgconn.PgError{Code: pgRestrictViolation, ConstraintName: "other_fkey"}},
		{"restrict violation on non-delete op", opUpdate, &pgconn.PgError{Code: pgRestrictViolation, ConstraintName: constraintParentFK}},
		{"check violation with unknown constraint", opUpdate, &pgconn.PgError{Code: pgCheckViolation, ConstraintName: "other_check"}},
		{"known constraint with unrelated code", opCreate, &pgconn.PgError{Code: "42P01", ConstraintName: constraintParentFK}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapError(tt.op, tt.err)
			if got == nil {
				t.Fatal("expected error")
			}
			if !errors.Is(got, tt.err) {
				t.Fatalf("errors.Is lost original error: %v", got)
			}
			for _, s := range sentinels {
				if errors.Is(got, s) {
					t.Fatalf("unexpectedly matched sentinel %v", s)
				}
			}
			want := tt.op + ": " + tt.err.Error()
			if got.Error() != want {
				t.Fatalf("message = %q, want %q", got.Error(), want)
			}
		})
	}
}
