// Package fakerepo provides an in-memory repositories.Repository for tests that
// must run without Postgres. It follows the same rules as the database:
// access is scoped to the user, a user holds a skill at most once, unknown
// skills are rejected, and malformed UUIDs never match a row.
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
	skills map[int64]string // known skill id -> name
	rows   map[string]repositories.UserSkill
	err    error
	now    func() time.Time
}

var _ repositories.Repository = (*Repo)(nil)

// New returns an empty fake repository with no known skills.
func New() *Repo {
	return &Repo{
		skills: map[int64]string{},
		rows:   map[string]repositories.UserSkill{},
		now:    time.Now,
	}
}

// RegisterSkill makes a skill known, so Create accepts its id.
func (r *Repo) RegisterSkill(id int64, name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.skills[id] = name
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
	if !validUUID(userID) {
		return repositories.UserSkill{}, repositories.ErrNotFound
	}
	name, ok := r.skills[in.SkillID]
	if !ok {
		return repositories.UserSkill{}, repositories.ErrSkillNotFound
	}
	if r.holds(userID, in.SkillID) {
		return repositories.UserSkill{}, repositories.ErrDuplicate
	}
	now := r.now()
	row := repositories.UserSkill{
		ID:                newUUID(),
		UserID:            canonical(userID),
		Skill:             repositories.SkillRef{ID: in.SkillID, Name: name},
		ProficiencyLevel:  in.ProficiencyLevel,
		YearsOfExperience: copyFloat(in.YearsOfExperience),
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	r.rows[row.ID] = row
	return clone(row), nil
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

func (r *Repo) Update(_ context.Context, userID, id string, in repositories.UpdateUserSkill) (repositories.UserSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return repositories.UserSkill{}, r.err
	}
	row, ok := r.owned(userID, id)
	if !ok {
		return repositories.UserSkill{}, repositories.ErrNotFound
	}
	row.ProficiencyLevel = in.ProficiencyLevel
	row.YearsOfExperience = copyFloat(in.YearsOfExperience)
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

func copyFloat(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func clone(row repositories.UserSkill) repositories.UserSkill {
	row.YearsOfExperience = copyFloat(row.YearsOfExperience)
	return row
}

func uuidString(u pgtype.UUID) string {
	b := u.Bytes
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
