// Package fakerepo provides an in-memory repositories.Repository for tests that
// must run without Postgres. It follows the same rules as the database:
// access is scoped to the user, usernames are unique ignoring case, malformed
// UUIDs never match a row, and skills are ordered by name, then id.
package fakerepo

import (
	"context"
	"crypto/rand"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/repositories"
)

type user struct {
	first, last string
	username    *string
	email       string
	skills      []repositories.ProfileSkill
}

// Repo is an in-memory Repository. The zero value is not usable; use New.
type Repo struct {
	mu    sync.Mutex
	users map[string]*user
	err   error
	now   func() time.Time
}

var _ repositories.Repository = (*Repo)(nil)

// New returns an empty fake repository.
func New() *Repo {
	return &Repo{users: map[string]*user{}, now: time.Now}
}

// SetError makes every Repository method return err without touching state.
// Passing nil clears it.
func (r *Repo) SetError(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.err = err
}

// AddUser seeds a user and returns its id.
func (r *Repo) AddUser(first, last string, username *string, email string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := newUUID()
	r.users[id] = &user{first: first, last: last, username: copyString(username), email: email}
	return id
}

// AddSkill seeds a skill for a user, locked or not, and returns the entry id.
// It panics when the user is unknown, because that is a test setup error.
func (r *Repo) AddSkill(userID string, skill repositories.SkillRef, level string, locked bool) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[canonical(userID)]
	if !ok {
		panic("fakerepo: AddSkill for unknown user " + userID)
	}
	now := r.now()
	id := newUUID()
	u.skills = append(u.skills, repositories.ProfileSkill{
		ID: id, Skill: skill, SkillLevel: level, Locked: locked, CreatedAt: now, UpdatedAt: now,
	})
	return id
}

func (r *Repo) Get(_ context.Context, userID string) (repositories.Profile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return repositories.Profile{}, r.err
	}
	u, ok := r.find(userID)
	if !ok {
		return repositories.Profile{}, repositories.ErrNotFound
	}
	return snapshot(u), nil
}

func (r *Repo) Update(_ context.Context, userID string, in repositories.UpdateInput) (repositories.Profile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return repositories.Profile{}, r.err
	}
	u, ok := r.find(userID)
	if !ok {
		return repositories.Profile{}, repositories.ErrNotFound
	}
	if in.Username != nil {
		for id, other := range r.users {
			if id != canonical(userID) && other.username != nil && strings.EqualFold(*other.username, *in.Username) {
				return repositories.Profile{}, repositories.ErrUsernameTaken
			}
		}
	}
	u.first, u.last, u.username = in.FirstName, in.LastName, copyString(in.Username)
	return snapshot(u), nil
}

func (r *Repo) find(userID string) (*user, bool) {
	if !validUUID(userID) {
		return nil, false
	}
	u, ok := r.users[canonical(userID)]
	return u, ok
}

// snapshot copies u into a Profile with skills sorted by name, then id. Skills
// is non-nil even when empty.
func snapshot(u *user) repositories.Profile {
	skills := make([]repositories.ProfileSkill, len(u.skills))
	copy(skills, u.skills)
	sort.SliceStable(skills, func(i, j int) bool {
		if skills[i].Skill.Name != skills[j].Skill.Name {
			return skills[i].Skill.Name < skills[j].Skill.Name
		}
		return skills[i].ID < skills[j].ID
	})
	return repositories.Profile{
		FirstName: u.first, LastName: u.last, Username: copyString(u.username), Email: u.email, Skills: skills,
	}
}

func copyString(p *string) *string {
	if p == nil {
		return nil
	}
	s := *p
	return &s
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

func uuidString(u pgtype.UUID) string {
	b := u.Bytes
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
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
