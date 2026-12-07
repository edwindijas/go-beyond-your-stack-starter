// Package fakerepo is an in-memory repositories.Repository for service tests.
// It mirrors the sentinel errors and semantics of the Postgres implementation,
// including case-insensitive uniqueness and transactional WithTx.
package fakerepo

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
)

// shared holds state common to a root repository and its transactions.
type shared struct {
	mu   sync.Mutex // guards now and errs
	now  func() time.Time
	errs map[string]error
}

// data is the table content. A transaction works on a deep copy.
type data struct {
	users   []repositories.User
	refresh []repositories.RefreshToken
	reset   []repositories.ResetToken
}

// Repo is the in-memory repository. Create it with New.
//
// The root Repo serialises its operations and transactions with one mutex, so
// concurrent WithTx calls run one after another (like row locks in Postgres).
// Test helpers lock the root mutex: do not call them from inside WithTx.
type Repo struct {
	sh *shared
	mu sync.Mutex
	d  *data
	tx bool
}

var _ repositories.Repository = (*Repo)(nil)

// New returns an empty repository using the real clock.
func New() *Repo {
	return &Repo{sh: &shared{now: time.Now, errs: map[string]error{}}, d: &data{}}
}

// SetClock replaces the time source used for timestamps and expiry checks.
func (r *Repo) SetClock(now func() time.Time) {
	r.sh.mu.Lock()
	defer r.sh.mu.Unlock()
	r.sh.now = now
}

// SetError makes the named method (for example "Create" or
// "RotateRefreshToken") return err. A nil err clears it. The name "WithTx"
// fails before fn runs.
func (r *Repo) SetError(method string, err error) {
	r.sh.mu.Lock()
	defer r.sh.mu.Unlock()
	if err == nil {
		delete(r.sh.errs, method)
		return
	}
	r.sh.errs[method] = err
}

func (r *Repo) clock() time.Time {
	r.sh.mu.Lock()
	defer r.sh.mu.Unlock()
	return r.sh.now().UTC()
}

func (r *Repo) injected(method string) error {
	r.sh.mu.Lock()
	defer r.sh.mu.Unlock()
	return r.sh.errs[method]
}

// begin locks the repository (root only) and returns the unlock function.
func (r *Repo) begin(method string) (func(), error) {
	if err := r.injected(method); err != nil {
		return nil, err
	}
	if r.tx {
		return func() {}, nil
	}
	r.mu.Lock()
	return r.mu.Unlock, nil
}

// WithTx runs fn on a snapshot and commits it only when fn returns nil.
func (r *Repo) WithTx(ctx context.Context, fn func(repositories.Repository) error) (err error) {
	if err := r.injected("WithTx"); err != nil {
		return err
	}
	if r.tx {
		return fn(r)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	txr := &Repo{sh: r.sh, d: r.d.clone(), tx: true}
	if err := fn(txr); err != nil {
		return err
	}
	r.d = txr.d
	return nil
}

// Test helpers.

// UserCount returns the number of stored users.
func (r *Repo) UserCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.d.users)
}

// RefreshTokens returns a snapshot of all refresh tokens in creation order.
func (r *Repo) RefreshTokens() []repositories.RefreshToken {
	r.mu.Lock()
	defer r.mu.Unlock()
	return cloneRefresh(r.d.refresh)
}

// RefreshTokensByFamily returns a snapshot of the tokens of one family.
func (r *Repo) RefreshTokensByFamily(familyID string) []repositories.RefreshToken {
	var out []repositories.RefreshToken
	for _, t := range r.RefreshTokens() {
		if t.FamilyID == familyID {
			out = append(out, t)
		}
	}
	return out
}

// ResetTokens returns a snapshot of all password reset tokens.
func (r *Repo) ResetTokens() []repositories.ResetToken {
	r.mu.Lock()
	defer r.mu.Unlock()
	return cloneReset(r.d.reset)
}

// Users

func (r *Repo) Create(_ context.Context, u repositories.NewUser) (repositories.User, error) {
	unlock, err := r.begin("Create")
	if err != nil {
		return repositories.User{}, err
	}
	defer unlock()
	email := strings.ToLower(u.Email)
	for _, e := range r.d.users {
		if strings.ToLower(e.Email) == email {
			return repositories.User{}, repositories.ErrEmailTaken
		}
	}
	if u.Username != nil && r.usernameTaken(*u.Username, "") {
		return repositories.User{}, repositories.ErrUsernameTaken
	}
	now := r.clock()
	nu := repositories.User{
		ID:           newID(),
		FirstName:    u.FirstName,
		LastName:     u.LastName,
		Username:     copyStr(u.Username),
		Email:        email,
		PasswordHash: u.PasswordHash,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	r.d.users = append(r.d.users, nu)
	return cloneUser(nu), nil
}

func (r *Repo) usernameTaken(name, exceptID string) bool {
	for _, e := range r.d.users {
		if e.ID != exceptID && e.Username != nil && strings.EqualFold(*e.Username, name) {
			return true
		}
	}
	return false
}

func (r *Repo) findUser(match func(repositories.User) bool) (int, bool) {
	for i, u := range r.d.users {
		if match(u) {
			return i, true
		}
	}
	return 0, false
}

func (r *Repo) getUser(method string, match func(repositories.User) bool) (repositories.User, error) {
	unlock, err := r.begin(method)
	if err != nil {
		return repositories.User{}, err
	}
	defer unlock()
	i, ok := r.findUser(match)
	if !ok {
		return repositories.User{}, repositories.ErrNotFound
	}
	return cloneUser(r.d.users[i]), nil
}

func (r *Repo) GetByID(_ context.Context, id string) (repositories.User, error) {
	return r.getUser("GetByID", func(u repositories.User) bool { return u.ID == id })
}

func (r *Repo) GetByEmail(_ context.Context, email string) (repositories.User, error) {
	return r.getUser("GetByEmail", func(u repositories.User) bool { return strings.EqualFold(u.Email, email) })
}

func (r *Repo) GetByUsername(_ context.Context, username string) (repositories.User, error) {
	return r.getUser("GetByUsername", func(u repositories.User) bool {
		return u.Username != nil && strings.EqualFold(*u.Username, username)
	})
}

// mutateUser applies f to the user with id, bumping UpdatedAt.
func (r *Repo) mutateUser(method, id string, f func(*repositories.User) error) (repositories.User, error) {
	unlock, err := r.begin(method)
	if err != nil {
		return repositories.User{}, err
	}
	defer unlock()
	i, ok := r.findUser(func(u repositories.User) bool { return u.ID == id })
	if !ok {
		return repositories.User{}, repositories.ErrNotFound
	}
	u := cloneUser(r.d.users[i])
	if err := f(&u); err != nil {
		return repositories.User{}, err
	}
	u.UpdatedAt = r.clock()
	r.d.users[i] = u
	return cloneUser(u), nil
}

func (r *Repo) Update(_ context.Context, id string, p repositories.UpdateUser) (repositories.User, error) {
	return r.mutateUser("Update", id, func(u *repositories.User) error {
		if p.Username != nil && r.usernameTaken(*p.Username, id) {
			return repositories.ErrUsernameTaken
		}
		u.FirstName, u.LastName, u.Username = p.FirstName, p.LastName, copyStr(p.Username)
		return nil
	})
}

func (r *Repo) UpdatePassword(_ context.Context, id, hash string) error {
	_, err := r.mutateUser("UpdatePassword", id, func(u *repositories.User) error {
		u.PasswordHash = hash
		return nil
	})
	return err
}

func (r *Repo) UpdateLastLogin(_ context.Context, id string, at time.Time) error {
	_, err := r.mutateUser("UpdateLastLogin", id, func(u *repositories.User) error {
		u.LastLoginAt = &at
		return nil
	})
	return err
}

func (r *Repo) Deactivate(_ context.Context, id string) error {
	_, err := r.mutateUser("Deactivate", id, func(u *repositories.User) error {
		u.IsActive = false
		return nil
	})
	return err
}

// Refresh tokens

func (r *Repo) CreateRefreshToken(_ context.Context, t repositories.NewRefreshToken) (repositories.RefreshToken, error) {
	unlock, err := r.begin("CreateRefreshToken")
	if err != nil {
		return repositories.RefreshToken{}, err
	}
	defer unlock()
	nt := repositories.RefreshToken{
		ID:        newID(),
		UserID:    t.UserID,
		FamilyID:  t.FamilyID,
		TokenHash: bytes.Clone(t.TokenHash),
		ExpiresAt: t.ExpiresAt,
		CreatedAt: r.clock(),
	}
	r.d.refresh = append(r.d.refresh, nt)
	return cloneRefresh([]repositories.RefreshToken{nt})[0], nil
}

func (r *Repo) GetRefreshTokenByHash(_ context.Context, hash []byte) (repositories.RefreshToken, error) {
	unlock, err := r.begin("GetRefreshTokenByHash")
	if err != nil {
		return repositories.RefreshToken{}, err
	}
	defer unlock()
	for _, t := range r.d.refresh {
		if bytes.Equal(t.TokenHash, hash) {
			return cloneRefresh([]repositories.RefreshToken{t})[0], nil
		}
	}
	return repositories.RefreshToken{}, repositories.ErrNotFound
}

func (r *Repo) RotateRefreshToken(_ context.Context, oldID, newID string) error {
	unlock, err := r.begin("RotateRefreshToken")
	if err != nil {
		return err
	}
	defer unlock()
	for i, t := range r.d.refresh {
		if t.ID == oldID && t.RevokedAt == nil {
			now := r.clock()
			r.d.refresh[i].RevokedAt = &now
			r.d.refresh[i].ReplacedBy = &newID
			return nil
		}
	}
	return repositories.ErrAlreadyRevoked
}

func (r *Repo) revokeWhere(method string, match func(repositories.RefreshToken) bool) error {
	unlock, err := r.begin(method)
	if err != nil {
		return err
	}
	defer unlock()
	now := r.clock()
	for i, t := range r.d.refresh {
		if t.RevokedAt == nil && match(t) {
			at := now
			r.d.refresh[i].RevokedAt = &at
		}
	}
	return nil
}

func (r *Repo) RevokeRefreshTokenFamily(_ context.Context, familyID string) error {
	return r.revokeWhere("RevokeRefreshTokenFamily", func(t repositories.RefreshToken) bool { return t.FamilyID == familyID })
}

func (r *Repo) RevokeAllUserRefreshTokens(_ context.Context, userID string) error {
	return r.revokeWhere("RevokeAllUserRefreshTokens", func(t repositories.RefreshToken) bool { return t.UserID == userID })
}

func (r *Repo) DeleteExpiredRefreshTokens(_ context.Context) (int64, error) {
	unlock, err := r.begin("DeleteExpiredRefreshTokens")
	if err != nil {
		return 0, err
	}
	defer unlock()
	now := r.clock()
	kept := r.d.refresh[:0:0]
	for _, t := range r.d.refresh {
		if !t.ExpiresAt.Before(now) {
			kept = append(kept, t)
		}
	}
	n := int64(len(r.d.refresh) - len(kept))
	r.d.refresh = kept
	return n, nil
}

// Password reset tokens

func (r *Repo) CreatePasswordResetToken(_ context.Context, t repositories.NewResetToken) error {
	unlock, err := r.begin("CreatePasswordResetToken")
	if err != nil {
		return err
	}
	defer unlock()
	r.d.reset = append(r.d.reset, repositories.ResetToken{
		ID:        newID(),
		UserID:    t.UserID,
		TokenHash: bytes.Clone(t.TokenHash),
		ExpiresAt: t.ExpiresAt,
		CreatedAt: r.clock(),
	})
	return nil
}

func (r *Repo) GetPasswordResetTokenByHash(_ context.Context, hash []byte) (repositories.ResetToken, error) {
	unlock, err := r.begin("GetPasswordResetTokenByHash")
	if err != nil {
		return repositories.ResetToken{}, err
	}
	defer unlock()
	for _, t := range r.d.reset {
		if bytes.Equal(t.TokenHash, hash) {
			return cloneReset([]repositories.ResetToken{t})[0], nil
		}
	}
	return repositories.ResetToken{}, repositories.ErrNotFound
}

func (r *Repo) MarkPasswordResetTokenUsed(_ context.Context, id string) (bool, error) {
	unlock, err := r.begin("MarkPasswordResetTokenUsed")
	if err != nil {
		return false, err
	}
	defer unlock()
	now := r.clock()
	for i, t := range r.d.reset {
		if t.ID == id && t.UsedAt == nil && t.ExpiresAt.After(now) {
			r.d.reset[i].UsedAt = &now
			return true, nil
		}
	}
	return false, nil
}

func (r *Repo) InvalidateUserPasswordResetTokens(_ context.Context, userID string) error {
	unlock, err := r.begin("InvalidateUserPasswordResetTokens")
	if err != nil {
		return err
	}
	defer unlock()
	now := r.clock()
	for i, t := range r.d.reset {
		if t.UserID == userID && t.UsedAt == nil {
			at := now
			r.d.reset[i].UsedAt = &at
		}
	}
	return nil
}

func (r *Repo) DeleteExpiredPasswordResetTokens(_ context.Context) (int64, error) {
	unlock, err := r.begin("DeleteExpiredPasswordResetTokens")
	if err != nil {
		return 0, err
	}
	defer unlock()
	now := r.clock()
	kept := r.d.reset[:0:0]
	for _, t := range r.d.reset {
		if !t.ExpiresAt.Before(now) {
			kept = append(kept, t)
		}
	}
	n := int64(len(r.d.reset) - len(kept))
	r.d.reset = kept
	return n, nil
}

// Helpers

func (d *data) clone() *data {
	users := make([]repositories.User, len(d.users))
	for i, u := range d.users {
		users[i] = cloneUser(u)
	}
	return &data{users: users, refresh: cloneRefresh(d.refresh), reset: cloneReset(d.reset)}
}

func cloneUser(u repositories.User) repositories.User {
	u.Username = copyStr(u.Username)
	u.EmailVerifiedAt = copyTime(u.EmailVerifiedAt)
	u.LastLoginAt = copyTime(u.LastLoginAt)
	return u
}

func cloneRefresh(in []repositories.RefreshToken) []repositories.RefreshToken {
	out := make([]repositories.RefreshToken, len(in))
	for i, t := range in {
		t.TokenHash = bytes.Clone(t.TokenHash)
		t.RevokedAt = copyTime(t.RevokedAt)
		t.ReplacedBy = copyStr(t.ReplacedBy)
		out[i] = t
	}
	return out
}

func cloneReset(in []repositories.ResetToken) []repositories.ResetToken {
	out := make([]repositories.ResetToken, len(in))
	for i, t := range in {
		t.TokenHash = bytes.Clone(t.TokenHash)
		t.UsedAt = copyTime(t.UsedAt)
		out[i] = t
	}
	return out
}

func copyStr(s *string) *string {
	if s == nil {
		return nil
	}
	c := *s
	return &c
}

func copyTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}

// newID returns a random UUID v4 string.
func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("fakerepo: read random: %v", err))
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
