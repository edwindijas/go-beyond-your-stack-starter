// Package fakerepo provides an in-memory repositories.Repository for tests that
// must run without Postgres. It follows the same rules as the database:
// access is scoped to the user, a user holds a skill at most once, unknown
// skills are rejected, locked rows cannot be updated or deleted, and malformed UUIDs never match a row.
package fakerepo

import (
	"context"
	"crypto/rand"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
)

// Repo is an in-memory Repository. The zero value is not usable; use New.
type Repo struct {
	mu     sync.Mutex
	skills map[int64]repositories.SkillRef // known catalogue skills
	rows   map[string]repositories.UserSkill
	err    error
	now    func() time.Time
}

var _ repositories.Repository = (*Repo)(nil)

// New returns an empty fake repository with no known skills.
func New() *Repo {
	return &Repo{
		skills: map[int64]repositories.SkillRef{},
		rows:   map[string]repositories.UserSkill{},
		now:    time.Now,
	}
}

// DefaultSkillType is the type given to skills registered without one.
const DefaultSkillType = "language"

// RegisterSkill makes a skill known, so Create accepts its id. The skill gets
// DefaultSkillType.
func (r *Repo) RegisterSkill(id int64, name string) {
	r.RegisterSkillWithType(id, name, DefaultSkillType)
}

// RegisterSkillWithType makes a skill with the given type known.
func (r *Repo) RegisterSkillWithType(id int64, name, skillType string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.skills[id] = repositories.SkillRef{ID: id, Name: name, Type: skillType}
}

// SeedLocked stores a locked row for the user and returns it. It mirrors a row
// inserted with locked = TRUE in SQL. The skill must be registered, the user
// id must be a UUID and the user must not already hold the skill.
func (r *Repo) SeedLocked(userID string, skillID int64, level string) (repositories.UserSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, err := r.insert(userID, repositories.NewUserSkill{SkillID: skillID, SkillLevel: level})
	if err != nil {
		return repositories.UserSkill{}, err
	}
	row.Locked = true
	r.rows[row.ID] = row
	return clone(row), nil
}

// SetError makes every method return err without touching state. Passing nil
// clears it.
func (r *Repo) SetError(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.err = err
}

func (r *Repo) Create(_ context.Context, userID string, in repositories.NewUserSkill) (repositories.UserSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return repositories.UserSkill{}, r.err
	}
	row, err := r.insert(userID, in)
	if err != nil {
		return repositories.UserSkill{}, err
	}
	return clone(row), nil
}

// insert stores an unlocked row. The caller holds r.mu.
func (r *Repo) insert(userID string, in repositories.NewUserSkill) (repositories.UserSkill, error) {
	if !validUUID(userID) {
		return repositories.UserSkill{}, repositories.ErrNotFound
	}
	ref, ok := r.skills[in.SkillID]
	if !ok {
		return repositories.UserSkill{}, repositories.ErrSkillNotFound
	}
	if r.holds(userID, in.SkillID) {
		return repositories.UserSkill{}, repositories.ErrDuplicate
	}
	now := r.now()
	row := repositories.UserSkill{
		ID:         newUUID(),
		UserID:     canonical(userID),
		Skill:      ref,
		SkillLevel: in.SkillLevel,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	r.rows[row.ID] = row
	return row, nil
}

func (r *Repo) List(_ context.Context, userID string) ([]repositories.UserSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	if !validUUID(userID) {
		return nil, repositories.ErrNotFound
	}
	uid := canonical(userID)
	out := []repositories.UserSkill{}
	for _, row := range r.rows {
		if row.UserID == uid {
			out = append(out, clone(row))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Skill.Name != out[j].Skill.Name {
			return out[i].Skill.Name < out[j].Skill.Name
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (r *Repo) Get(_ context.Context, userID, id string) (repositories.UserSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return repositories.UserSkill{}, r.err
	}
	row, ok := r.owned(userID, id)
	if !ok {
		return repositories.UserSkill{}, repositories.ErrNotFound
	}
	return clone(row), nil
}

func (r *Repo) UpdateLevel(_ context.Context, userID, id, level string) (repositories.UserSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return repositories.UserSkill{}, r.err
	}
	row, ok := r.owned(userID, id)
	if !ok {
		return repositories.UserSkill{}, repositories.ErrNotFound
	}
	if row.Locked {
		return repositories.UserSkill{}, repositories.ErrLocked
	}
	row.SkillLevel = level
	row.UpdatedAt = r.now()
	r.rows[row.ID] = row
	return clone(row), nil
}

func (r *Repo) Delete(_ context.Context, userID, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	row, ok := r.owned(userID, id)
	if !ok {
		return repositories.ErrNotFound
	}
	if row.Locked {
		return repositories.ErrLocked
	}
	delete(r.rows, row.ID)
	return nil
}

func (r *Repo) DeleteAll(_ context.Context, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	if !validUUID(userID) {
		return repositories.ErrNotFound
	}
	uid := canonical(userID)
	for id, row := range r.rows {
		if row.UserID == uid {
			delete(r.rows, id)
		}
	}
	return nil
}

func (r *Repo) Exists(_ context.Context, userID string, skillID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return false, r.err
	}
	if !validUUID(userID) {
		return false, repositories.ErrNotFound
	}
	return r.holds(userID, skillID), nil
}

func (r *Repo) ListAvailable(_ context.Context, userID string) ([]repositories.SkillRef, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	if !validUUID(userID) {
		return nil, repositories.ErrNotFound
	}
	out := []repositories.SkillRef{}
	for id, ref := range r.skills {
		if !r.holds(userID, id) {
			out = append(out, ref)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// holds reports whether the user has the skill. The caller holds r.mu and has
// validated userID.
func (r *Repo) holds(userID string, skillID int64) bool {
	uid := canonical(userID)
	for _, row := range r.rows {
		if row.UserID == uid && row.Skill.ID == skillID {
			return true
		}
	}
	return false
}

// owned returns the row when both ids are valid and the row belongs to the user.
func (r *Repo) owned(userID, id string) (repositories.UserSkill, bool) {
	if !validUUID(userID) || !validUUID(id) {
		return repositories.UserSkill{}, false
	}
	row, ok := r.rows[canonical(id)]
	if !ok || row.UserID != canonical(userID) {
		return repositories.UserSkill{}, false
	}
	return row, true
}

func validUUID(s string) bool {
	var u pgtype.UUID
	return u.Scan(s) == nil
}

// canonical returns the lowercase hyphenated form, as the database returns it.
func canonical(s string) string {
	var u pgtype.UUID
	if err := u.Scan(s); err != nil {
		return s
	}
	return uuidString(u)
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("fakerepo: random uuid: %v", err))
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return uuidString(pgtype.UUID{Bytes: b, Valid: true})
}

func clone(row repositories.UserSkill) repositories.UserSkill {
	return row
}

func uuidString(u pgtype.UUID) string {
	b := u.Bytes
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
