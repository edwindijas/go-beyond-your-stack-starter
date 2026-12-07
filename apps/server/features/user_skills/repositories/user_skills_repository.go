// Package repositories holds the data access layer of the user_skills feature.
package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	userskillsdb "github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/db"
)

// Postgres error codes mapped to sentinel errors.
const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

// Sentinel errors returned by every Repository implementation.
var (
	// ErrNotFound means no user skill with that id exists for the user. It is
	// also returned for ids or user ids that are not valid UUIDs.
	ErrNotFound = errors.New("user skill not found")
	// ErrDuplicate means the user already holds the skill.
	ErrDuplicate = errors.New("user already has this skill")
	// ErrSkillNotFound means the referenced skill does not exist.
	ErrSkillNotFound = errors.New("skill not found")
	// ErrLocked means the user skill is locked and cannot be changed or removed.
	ErrLocked = errors.New("user skill is locked")
)

// SkillRef is a catalogue skill.
type SkillRef struct {
	ID   int64
	Name string
	Type string
}

// UserSkill is the domain representation of a row in user_skills, joined with
// its catalogue skill.
type UserSkill struct {
	ID         string
	UserID     string
	Skill      SkillRef
	SkillLevel string
	Locked     bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NewUserSkill holds the fields needed to add a skill to a user.
type NewUserSkill struct {
	SkillID    int64
	SkillLevel string
}

// Repository provides persistence for the skills of a user. Every operation is
// scoped to userID, and user ids and skill ids are strings holding UUIDs.
type Repository interface {
	// Create returns ErrSkillNotFound or ErrDuplicate. New rows are unlocked.
	Create(ctx context.Context, userID string, in NewUserSkill) (UserSkill, error)
	// List returns the user's skills ordered by skill name, then id.
	List(ctx context.Context, userID string) ([]UserSkill, error)
	// Get returns ErrNotFound when the row is missing or owned by another user.
	Get(ctx context.Context, userID, id string) (UserSkill, error)
	// UpdateLevel returns ErrNotFound when the row is missing or owned by
	// another user, and ErrLocked when the row is locked.
	UpdateLevel(ctx context.Context, userID, id, level string) (UserSkill, error)
	// Delete returns ErrNotFound or ErrLocked when no row was removed.
	Delete(ctx context.Context, userID, id string) error
	// DeleteAll removes every skill of the user and succeeds when there are none.
	DeleteAll(ctx context.Context, userID string) error
	// Exists reports whether the user holds the skill.
	Exists(ctx context.Context, userID string, skillID int64) (bool, error)
	// ListAvailable returns the catalogue skills the user does not hold,
	// ordered by name, then id.
	ListAvailable(ctx context.Context, userID string) ([]SkillRef, error)
}

type repository struct {
	q *userskillsdb.Queries
}

// New returns a Repository backed by the sqlc queries.
func New(conn userskillsdb.DBTX) Repository {
	return &repository{q: userskillsdb.New(conn)}
}

func (r *repository) Create(ctx context.Context, userID string, in NewUserSkill) (UserSkill, error) {
	uid, err := parseUUID(userID)
	if err != nil {
		return UserSkill{}, fmt.Errorf("create user skill: %w", err)
	}
	row, err := r.q.CreateUserSkill(ctx, userskillsdb.CreateUserSkillParams{
		UserID:     uid,
		SkillID:    in.SkillID,
		SkillLevel: in.SkillLevel,
	})
	if err != nil {
		return UserSkill{}, mapError("create user skill", err)
	}
	return toUserSkill(row.ID, row.UserID, row.SkillID, row.SkillName, string(row.SkillType),
		row.SkillLevel, row.Locked, row.CreatedAt, row.UpdatedAt), nil
}

func (r *repository) List(ctx context.Context, userID string) ([]UserSkill, error) {
	uid, err := parseUUID(userID)
	if err != nil {
		return nil, fmt.Errorf("list user skills: %w", err)
	}
	rows, err := r.q.GetUserSkills(ctx, uid)
	if err != nil {
		return nil, mapError("list user skills", err)
	}
	out := make([]UserSkill, 0, len(rows))
	for _, row := range rows {
		out = append(out, toUserSkill(row.ID, row.UserID, row.SkillID, row.SkillName, string(row.SkillType),
			row.SkillLevel, row.Locked, row.CreatedAt, row.UpdatedAt))
	}
	return out, nil
}

func (r *repository) Get(ctx context.Context, userID, id string) (UserSkill, error) {
	uid, rid, err := parseIDs(userID, id)
	if err != nil {
		return UserSkill{}, fmt.Errorf("get user skill: %w", err)
	}
	row, err := r.q.GetUserSkillByID(ctx, userskillsdb.GetUserSkillByIDParams{ID: rid, UserID: uid})
	if err != nil {
		return UserSkill{}, mapError("get user skill", err)
	}
	return toUserSkill(row.ID, row.UserID, row.SkillID, row.SkillName, string(row.SkillType),
		row.SkillLevel, row.Locked, row.CreatedAt, row.UpdatedAt), nil
}

func (r *repository) UpdateLevel(ctx context.Context, userID, id, level string) (UserSkill, error) {
	uid, rid, err := parseIDs(userID, id)
	if err != nil {
		return UserSkill{}, fmt.Errorf("update user skill level: %w", err)
	}
	row, err := r.q.UpdateUserSkillLevel(ctx, userskillsdb.UpdateUserSkillLevelParams{
		ID: rid, UserID: uid, SkillLevel: level,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return UserSkill{}, r.explainNoChange(ctx, "update user skill level", userID, id)
	}
	if err != nil {
		return UserSkill{}, mapError("update user skill level", err)
	}
	return toUserSkill(row.ID, row.UserID, row.SkillID, row.SkillName, string(row.SkillType),
		row.SkillLevel, row.Locked, row.CreatedAt, row.UpdatedAt), nil
}

func (r *repository) Delete(ctx context.Context, userID, id string) error {
	uid, rid, err := parseIDs(userID, id)
	if err != nil {
		return fmt.Errorf("delete user skill: %w", err)
	}
	n, err := r.q.DeleteUnlockedUserSkill(ctx, userskillsdb.DeleteUnlockedUserSkillParams{ID: rid, UserID: uid})
	if err != nil {
		return mapError("delete user skill", err)
	}
	if n == 0 {
		return r.explainNoChange(ctx, "delete user skill", userID, id)
	}
	return nil
}

// explainNoChange runs after a guarded write affected no row. The write itself
// was atomic, so this read only chooses the error: a row the user owns is
// locked, anything else is not found.
func (r *repository) explainNoChange(ctx context.Context, op, userID, id string) error {
	if _, err := r.Get(ctx, userID, id); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return fmt.Errorf("%s: %w", op, ErrLocked)
}

func (r *repository) DeleteAll(ctx context.Context, userID string) error {
	uid, err := parseUUID(userID)
	if err != nil {
		return fmt.Errorf("delete all user skills: %w", err)
	}
	if _, err := r.q.DeleteAllUserSkills(ctx, uid); err != nil {
		return mapError("delete all user skills", err)
	}
	return nil
}

func (r *repository) Exists(ctx context.Context, userID string, skillID int64) (bool, error) {
	uid, err := parseUUID(userID)
	if err != nil {
		return false, fmt.Errorf("check user skill exists: %w", err)
	}
	ok, err := r.q.CheckUserSkillExists(ctx, userskillsdb.CheckUserSkillExistsParams{UserID: uid, SkillID: skillID})
	if err != nil {
		return false, mapError("check user skill exists", err)
	}
	return ok, nil
}

func (r *repository) ListAvailable(ctx context.Context, userID string) ([]SkillRef, error) {
	uid, err := parseUUID(userID)
	if err != nil {
		return nil, fmt.Errorf("list available skills: %w", err)
	}
	rows, err := r.q.ListAvailableSkills(ctx, uid)
	if err != nil {
		return nil, mapError("list available skills", err)
	}
	out := make([]SkillRef, 0, len(rows))
	for _, row := range rows {
		out = append(out, SkillRef{ID: row.ID, Name: row.Name, Type: string(row.Type)})
	}
	return out, nil
}

// mapError translates driver errors into sentinel errors and wraps the rest.
func mapError(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", op, ErrNotFound)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case pgUniqueViolation:
			return fmt.Errorf("%s: %w", op, ErrDuplicate)
		case pgForeignKeyViolation:
			return fmt.Errorf("%s: %w", op, ErrSkillNotFound)
		}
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

func parseIDs(userID, id string) (user, row pgtype.UUID, err error) {
	if user, err = parseUUID(userID); err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, err
	}
	if row, err = parseUUID(id); err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, err
	}
	return user, row, nil
}

func toUserSkill(id, userID pgtype.UUID, skillID int64, skillName, skillType, level string, locked bool,
	createdAt, updatedAt time.Time) UserSkill {
	return UserSkill{
		ID:         uuidString(id),
		UserID:     uuidString(userID),
		Skill:      SkillRef{ID: skillID, Name: skillName, Type: skillType},
		SkillLevel: level,
		Locked:     locked,
		CreatedAt:  createdAt,
		UpdatedAt:  updatedAt,
	}
}

// uuidString formats u in the canonical lowercase hyphenated form.
func uuidString(u pgtype.UUID) string {
	b := u.Bytes
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
