// Package fakerepo provides an in-memory repositories.SkillsRepository for
// tests that must run without Postgres. It enforces the same rules as the
// database (globally unique names, parent existence, no self-parent, no delete
// with children), lets tests script an error per method, and records calls.
// It depends only on the skills repositories package.
package fakerepo

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
)

// Method names used for scripting errors and identifying recorded calls.
const (
	MethodCreate       = "Create"
	MethodGetByID      = "GetByID"
	MethodGetByName    = "GetByName"
	MethodCreateIfNew  = "CreateIfNotExists"
	MethodSeed         = "Seed"
	MethodListAll      = "ListAll"
	MethodListRoots    = "ListRoots"
	MethodListChildren = "ListChildren"
	MethodUpdate       = "Update"
	MethodDelete       = "Delete"
)

// Call records one invocation of a repository method.
type Call struct {
	Method   string
	ID       int64  // id or parent id argument, when the method takes one
	Name     string // name argument, when the method takes one
	ParentID *int64 // parent id argument, when the method takes one
}

// Repo is an in-memory SkillsRepository. The zero value is not usable; use New.
type Repo struct {
	mu     sync.Mutex
	skills map[int64]repositories.Skill
	nextID int64
	errs   map[string]error
	calls  []Call
}

var _ repositories.SkillsRepository = (*Repo)(nil)

// New returns an empty fake repository.
func New() *Repo {
	return &Repo{
		skills: map[int64]repositories.Skill{},
		nextID: 1,
		errs:   map[string]error{},
	}
}

// SetError makes the named method return err without touching state.
// Passing nil clears the scripted error.
func (r *Repo) SetError(method string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err == nil {
		delete(r.errs, method)
		return
	}
	r.errs[method] = err
}

// Calls returns a copy of the recorded calls in invocation order.
func (r *Repo) Calls() []Call {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Call(nil), r.calls...)
}

// CallCount returns how many times the named method was called.
func (r *Repo) CallCount(method string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, c := range r.calls {
		if c.Method == method {
			n++
		}
	}
	return n
}

// begin records the call and returns any scripted error. Caller holds r.mu.
func (r *Repo) begin(c Call) error {
	r.calls = append(r.calls, c)
	return r.errs[c.Method]
}

func (r *Repo) Create(_ context.Context, name string, parentID *int64) (repositories.Skill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.begin(Call{Method: MethodCreate, Name: name, ParentID: copyID(parentID)}); err != nil {
		return repositories.Skill{}, err
	}
	if err := r.validate(0, name, parentID); err != nil {
		return repositories.Skill{}, err
	}
	now := time.Now().UTC()
	s := repositories.Skill{ID: r.nextID, Name: name, ParentID: copyID(parentID), CreatedAt: now, UpdatedAt: now}
	r.nextID++
	r.skills[s.ID] = s
	return clone(s), nil
}

func (r *Repo) GetByName(_ context.Context, name string) (repositories.Skill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.begin(Call{Method: MethodGetByName, Name: name}); err != nil {
		return repositories.Skill{}, err
	}
	for _, s := range r.skills {
		if s.Name == name {
			return clone(s), nil
		}
	}
	return repositories.Skill{}, repositories.ErrNotFound
}

func (r *Repo) CreateIfNotExists(_ context.Context, name string, parentID *int64) (repositories.Skill, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.begin(Call{Method: MethodCreateIfNew, Name: name, ParentID: copyID(parentID)}); err != nil {
		return repositories.Skill{}, false, err
	}
	for _, s := range r.skills {
		if s.Name == name {
			return clone(s), false, nil
		}
	}
	if err := r.validate(0, name, parentID); err != nil {
		return repositories.Skill{}, false, err
	}
	now := time.Now().UTC()
	s := repositories.Skill{ID: r.nextID, Name: name, ParentID: copyID(parentID), CreatedAt: now, UpdatedAt: now}
	r.nextID++
	r.skills[s.ID] = s
	return clone(s), true, nil
}

func (r *Repo) Seed(_ context.Context, in repositories.SeedSkill) (repositories.Skill, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.begin(Call{Method: MethodSeed, Name: in.Name, ParentID: copyID(in.ParentID)}); err != nil {
		return repositories.Skill{}, false, err
	}
	for id, s := range r.skills {
		if s.Name == in.Name {
			s.Type, s.CanTutor, s.LanguageSlug = in.Type, in.CanTutor, copyStr(in.LanguageSlug)
			r.skills[id] = s
			return clone(s), false, nil
		}
	}
	if err := r.validate(0, in.Name, in.ParentID); err != nil {
		return repositories.Skill{}, false, err
	}
	now := time.Now().UTC()
	s := repositories.Skill{ID: r.nextID, Name: in.Name, ParentID: copyID(in.ParentID), CreatedAt: now, UpdatedAt: now, Type: in.Type, CanTutor: in.CanTutor, LanguageSlug: copyStr(in.LanguageSlug)}
	r.nextID++
	r.skills[s.ID] = s
	return clone(s), true, nil
}

func (r *Repo) GetByID(_ context.Context, id int64) (repositories.Skill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.begin(Call{Method: MethodGetByID, ID: id}); err != nil {
		return repositories.Skill{}, err
	}
	s, ok := r.skills[id]
	if !ok {
		return repositories.Skill{}, repositories.ErrNotFound
	}
	return clone(s), nil
}

func (r *Repo) ListAll(_ context.Context) ([]repositories.Skill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.begin(Call{Method: MethodListAll}); err != nil {
		return nil, err
	}
	return r.list(func(repositories.Skill) bool { return true }), nil
}

func (r *Repo) ListRoots(_ context.Context) ([]repositories.Skill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.begin(Call{Method: MethodListRoots}); err != nil {
		return nil, err
	}
	return r.list(func(s repositories.Skill) bool { return s.ParentID == nil }), nil
}

func (r *Repo) ListChildren(_ context.Context, parentID int64) ([]repositories.Skill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.begin(Call{Method: MethodListChildren, ID: parentID}); err != nil {
		return nil, err
	}
	return r.list(func(s repositories.Skill) bool { return s.ParentID != nil && *s.ParentID == parentID }), nil
}

func (r *Repo) Update(_ context.Context, id int64, name string, parentID *int64) (repositories.Skill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.begin(Call{Method: MethodUpdate, ID: id, Name: name, ParentID: copyID(parentID)}); err != nil {
		return repositories.Skill{}, err
	}
	s, ok := r.skills[id]
	if !ok {
		return repositories.Skill{}, repositories.ErrNotFound
	}
	if err := r.validate(id, name, parentID); err != nil {
		return repositories.Skill{}, err
	}
	s.Name = name
	s.ParentID = copyID(parentID)
	s.UpdatedAt = time.Now().UTC()
	r.skills[id] = s
	return clone(s), nil
}

func (r *Repo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.begin(Call{Method: MethodDelete, ID: id}); err != nil {
		return err
	}
	if _, ok := r.skills[id]; !ok {
		return repositories.ErrNotFound
	}
	for _, s := range r.skills {
		if s.ParentID != nil && *s.ParentID == id {
			return repositories.ErrHasChildren
		}
	}
	delete(r.skills, id)
	return nil
}

// validate applies the hierarchy rules for a skill with the given id (0 for a
// skill being created). Caller holds r.mu.
func (r *Repo) validate(id int64, name string, parentID *int64) error {
	if parentID != nil {
		if id != 0 && *parentID == id {
			return repositories.ErrInvalidHierarchy
		}
		if _, ok := r.skills[*parentID]; !ok {
			return repositories.ErrParentNotFound
		}
	}
	for _, s := range r.skills {
		if s.ID == id || s.Name != name {
			continue
		}
		return repositories.ErrDuplicateName
	}
	return nil
}

// list returns matching skills ordered by name then id, never nil.
func (r *Repo) list(keep func(repositories.Skill) bool) []repositories.Skill {
	out := make([]repositories.Skill, 0, len(r.skills))
	for _, s := range r.skills {
		if keep(s) {
			out = append(out, clone(s))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func copyID(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func clone(s repositories.Skill) repositories.Skill {
	s.ParentID = copyID(s.ParentID)
	return s
}

func copyStr(p *string) *string {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
