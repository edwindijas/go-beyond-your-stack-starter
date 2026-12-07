// Package repositories holds the data access layer of the profile feature.
package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	profiledb "github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/db"
)

// Postgres error code and constraint name mapped to sentinel errors.
const (
	pgUniqueViolation  = "23505"
	usernameUniqueName = "users_username_lower_uidx"
)

// Sentinel errors returned by every Repository implementation.
var (
	// ErrNotFound means no active user exists for the id. It is also returned
	// for ids that are not valid UUIDs.
	ErrNotFound = errors.New("user not found")
	// ErrUsernameTaken means another user already has the username, ignoring case.
	ErrUsernameTaken = errors.New("username already taken")
)

// SkillRef is the catalogue skill a profile skill points at.
type SkillRef struct {
	ID   int64
	Name string
	Type string
}

// ProfileSkill is one skill of the user, joined with its catalogue entry.
type ProfileSkill struct {
	ID         string
	Skill      SkillRef
	SkillLevel string
	Locked     bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Profile is the user's editable and read-only details plus their skills.
// Skills is never nil.
type Profile struct {
	FirstName string
	LastName  string
	Username  *string
	Email     string
	Skills    []ProfileSkill
}

// UpdateInput holds the editable profile fields. A nil Username clears it.
type UpdateInput struct {
	FirstName string
	LastName  string
	Username  *string
}

// Repository provides persistence for the profile of one user. Every operation
// is scoped to userID, a string holding a UUID.
type Repository interface {
	// Get returns the profile with skills ordered by skill name, then id.
	// It returns ErrNotFound for a missing, inactive or malformed user id.
	Get(ctx context.Context, userID string) (Profile, error)
	// Update saves the editable fields and returns the new profile. It returns
	// ErrNotFound for a missing or malformed user id and ErrUsernameTaken when
	// another user has the username, ignoring case.
	Update(ctx context.Context, userID string, in UpdateInput) (Profile, error)
}

type repository struct {
	q *profiledb.Queries
}

// New returns a Repository backed by the sqlc queries.
func New(conn profiledb.DBTX) Repository {
	return &repository{q: profiledb.New(conn)}
}

func (r *repository) Get(ctx context.Context, userID string) (Profile, error) {
	uid, err := parseUUID(userID)
	if err != nil {
		return Profile{}, fmt.Errorf("get profile: %w", err)
	}
	u, err := r.q.GetProfileUser(ctx, uid)
	if err != nil {
		return Profile{}, mapError("get profile", err)
	}
	skills, err := r.skills(ctx, uid)
	if err != nil {
		return Profile{}, fmt.Errorf("get profile: %w", err)
	}
	return toProfile(u.FirstName, u.LastName, u.Username, u.Email, skills), nil
}

func (r *repository) Update(ctx context.Context, userID string, in UpdateInput) (Profile, error) {
	uid, err := parseUUID(userID)
	if err != nil {
		return Profile{}, fmt.Errorf("update profile: %w", err)
	}
	u, err := r.q.UpdateProfileUser(ctx, profiledb.UpdateProfileUserParams{
		ID:        uid,
		FirstName: in.FirstName,
		LastName:  in.LastName,
		Username:  toText(in.Username),
	})
	if err != nil {
		return Profile{}, mapError("update profile", err)
	}
	skills, err := r.skills(ctx, uid)
	if err != nil {
		return Profile{}, fmt.Errorf("update profile: %w", err)
	}
	return toProfile(u.FirstName, u.LastName, u.Username, u.Email, skills), nil
}

func (r *repository) skills(ctx context.Context, uid pgtype.UUID) ([]ProfileSkill, error) {
	rows, err := r.q.ListProfileSkills(ctx, uid)
	if err != nil {
		return nil, mapError("list profile skills", err)
	}
	out := make([]ProfileSkill, 0, len(rows))
	for _, row := range rows {
		out = append(out, ProfileSkill{
			ID:         uuidString(row.ID),
			Skill:      SkillRef{ID: row.SkillID, Name: row.SkillName, Type: string(row.SkillType)},
			SkillLevel: row.SkillLevel,
			Locked:     row.Locked,
			CreatedAt:  row.CreatedAt,
			UpdatedAt:  row.UpdatedAt,
		})
	}
	return out, nil
}

func toProfile(first, last string, username pgtype.Text, email string, skills []ProfileSkill) Profile {
	p := Profile{FirstName: first, LastName: last, Email: email, Skills: skills}
	if username.Valid {
		s := username.String
		p.Username = &s
	}
	return p
}

func toText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// mapError translates driver errors into sentinel errors and wraps the rest.
func mapError(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", op, ErrNotFound)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == usernameUniqueName {
		return fmt.Errorf("%s: %w", op, ErrUsernameTaken)
	}
	return fmt.Errorf("%s: %w", op, err)
}

// parseUUID converts a string to a pgtype.UUID. Invalid input maps to
// ErrNotFound because such an id can never match a row.
func parseUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	if err := u.Scan(s); err != nil {
		return pgtype.UUID{}, ErrNotFound
	}
	return u, nil
}

// uuidString formats u in the canonical lowercase hyphenated form.
func uuidString(u pgtype.UUID) string {
	b := u.Bytes
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
