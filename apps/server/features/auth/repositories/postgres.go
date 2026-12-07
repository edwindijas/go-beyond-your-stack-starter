package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	authdb "github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/db"
)

const (
	pgUniqueViolation = "23505"
	emailUniqueIndex  = "users_email_lower_uidx"
	usernameUniqueIdx = "users_username_lower_uidx"
)

type postgresRepository struct {
	q    *authdb.Queries
	pool *pgxpool.Pool // nil when bound to a transaction
}

// NewPostgres returns a Repository backed by the sqlc queries over pool.
func NewPostgres(pool *pgxpool.Pool) Repository {
	return &postgresRepository{q: authdb.New(pool), pool: pool}
}

func (r *postgresRepository) WithTx(ctx context.Context, fn func(Repository) error) (err error) {
	if r.pool == nil {
		return fn(r) // already in a transaction: join it
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()
	if err := fn(&postgresRepository{q: r.q.WithTx(tx)}); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			return fmt.Errorf("%w (rollback: %v)", err, rbErr)
		}
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// Users

func (r *postgresRepository) Create(ctx context.Context, u NewUser) (User, error) {
	row, err := r.q.CreateUser(ctx, authdb.CreateUserParams{
		FirstName:    u.FirstName,
		LastName:     u.LastName,
		Username:     toText(u.Username),
		PasswordHash: u.PasswordHash,
		Email:        u.Email,
	})
	if err != nil {
		return User{}, mapError("create user", err)
	}
	return toUser(row), nil
}

func (r *postgresRepository) GetByID(ctx context.Context, id string) (User, error) {
	uid, err := parseUUID(id)
	if err != nil {
		return User{}, err
	}
	row, err := r.q.GetUserByID(ctx, uid)
	if err != nil {
		return User{}, mapError("get user", err)
	}
	return toUser(row), nil
}

func (r *postgresRepository) GetByEmail(ctx context.Context, email string) (User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return User{}, mapError("get user by email", err)
	}
	return toUser(row), nil
}

func (r *postgresRepository) GetByUsername(ctx context.Context, username string) (User, error) {
	row, err := r.q.GetUserByUsername(ctx, username)
	if err != nil {
		return User{}, mapError("get user by username", err)
	}
	return toUser(row), nil
}

func (r *postgresRepository) Update(ctx context.Context, id string, u UpdateUser) (User, error) {
	uid, err := parseUUID(id)
	if err != nil {
		return User{}, err
	}
	row, err := r.q.UpdateUser(ctx, authdb.UpdateUserParams{
		ID:        uid,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Username:  toText(u.Username),
	})
	if err != nil {
		return User{}, mapError("update user", err)
	}
	return toUser(row), nil
}

func (r *postgresRepository) UpdatePassword(ctx context.Context, id, hash string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	n, err := r.q.UpdateUserPassword(ctx, authdb.UpdateUserPasswordParams{ID: uid, PasswordHash: hash})
	return requireRow("update user password", n, err)
}

func (r *postgresRepository) UpdateLastLogin(ctx context.Context, id string, at time.Time) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	n, err := r.q.UpdateLastLogin(ctx, authdb.UpdateLastLoginParams{
		ID:          uid,
		LastLoginAt: pgtype.Timestamptz{Time: at, Valid: true},
	})
	return requireRow("update last login", n, err)
}

func (r *postgresRepository) Deactivate(ctx context.Context, id string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	n, err := r.q.DeactivateUser(ctx, uid)
	return requireRow("deactivate user", n, err)
}

// Refresh tokens

func (r *postgresRepository) CreateRefreshToken(ctx context.Context, t NewRefreshToken) (RefreshToken, error) {
	uid, err := parseUUID(t.UserID)
	if err != nil {
		return RefreshToken{}, err
	}
	fid, err := parseUUID(t.FamilyID)
	if err != nil {
		return RefreshToken{}, err
	}
	row, err := r.q.CreateRefreshToken(ctx, authdb.CreateRefreshTokenParams{
		UserID: uid, FamilyID: fid, TokenHash: t.TokenHash, ExpiresAt: t.ExpiresAt,
	})
	if err != nil {
		return RefreshToken{}, mapError("create refresh token", err)
	}
	return toRefreshToken(row), nil
}

func (r *postgresRepository) GetRefreshTokenByHash(ctx context.Context, hash []byte) (RefreshToken, error) {
	row, err := r.q.GetRefreshTokenByHash(ctx, hash)
	if err != nil {
		return RefreshToken{}, mapError("get refresh token", err)
	}
	return toRefreshToken(row), nil
}

func (r *postgresRepository) RotateRefreshToken(ctx context.Context, oldID, newID string) error {
	oid, err := parseUUID(oldID)
	if err != nil {
		return err
	}
	nid, err := parseUUID(newID)
	if err != nil {
		return err
	}
	n, err := r.q.RotateRefreshToken(ctx, authdb.RotateRefreshTokenParams{ID: oid, ReplacedBy: nid})
	if err != nil {
		return mapError("rotate refresh token", err)
	}
	if n == 0 {
		return ErrAlreadyRevoked
	}
	return nil
}

func (r *postgresRepository) RevokeRefreshTokenFamily(ctx context.Context, familyID string) error {
	fid, err := parseUUID(familyID)
	if err != nil {
		return err
	}
	if _, err := r.q.RevokeRefreshTokenFamily(ctx, fid); err != nil {
		return mapError("revoke refresh token family", err)
	}
	return nil
}

func (r *postgresRepository) RevokeAllUserRefreshTokens(ctx context.Context, userID string) error {
	uid, err := parseUUID(userID)
	if err != nil {
		return err
	}
	if _, err := r.q.RevokeAllUserRefreshTokens(ctx, uid); err != nil {
		return mapError("revoke user refresh tokens", err)
	}
	return nil
}

func (r *postgresRepository) DeleteExpiredRefreshTokens(ctx context.Context) (int64, error) {
	n, err := r.q.DeleteExpiredRefreshTokens(ctx)
	if err != nil {
		return 0, mapError("delete expired refresh tokens", err)
	}
	return n, nil
}

// Password reset tokens

func (r *postgresRepository) CreatePasswordResetToken(ctx context.Context, t NewResetToken) error {
	uid, err := parseUUID(t.UserID)
	if err != nil {
		return err
	}
	_, err = r.q.CreatePasswordResetToken(ctx, authdb.CreatePasswordResetTokenParams{
		UserID: uid, TokenHash: t.TokenHash, ExpiresAt: t.ExpiresAt,
	})
	if err != nil {
		return mapError("create password reset token", err)
	}
	return nil
}

func (r *postgresRepository) GetPasswordResetTokenByHash(ctx context.Context, hash []byte) (ResetToken, error) {
	row, err := r.q.GetPasswordResetTokenByHash(ctx, hash)
	if err != nil {
		return ResetToken{}, mapError("get password reset token", err)
	}
	return ResetToken{
		ID:        uuidString(row.ID),
		UserID:    uuidString(row.UserID),
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt,
		UsedAt:    timePtr(row.UsedAt),
		CreatedAt: row.CreatedAt,
	}, nil
}

func (r *postgresRepository) MarkPasswordResetTokenUsed(ctx context.Context, id string) (bool, error) {
	tid, err := parseUUID(id)
	if err != nil {
		return false, err
	}
	n, err := r.q.MarkPasswordResetTokenUsed(ctx, tid)
	if err != nil {
		return false, mapError("mark password reset token used", err)
	}
	return n > 0, nil
}

func (r *postgresRepository) InvalidateUserPasswordResetTokens(ctx context.Context, userID string) error {
	uid, err := parseUUID(userID)
	if err != nil {
		return err
	}
	if _, err := r.q.InvalidateUserPasswordResetTokens(ctx, uid); err != nil {
		return mapError("invalidate password reset tokens", err)
	}
	return nil
}

func (r *postgresRepository) DeleteExpiredPasswordResetTokens(ctx context.Context) (int64, error) {
	n, err := r.q.DeleteExpiredPasswordResetTokens(ctx)
	if err != nil {
		return 0, mapError("delete expired password reset tokens", err)
	}
	return n, nil
}

// Helpers

func requireRow(op string, rows int64, err error) error {
	if err != nil {
		return mapError(op, err)
	}
	if rows == 0 {
		return fmt.Errorf("%s: %w", op, ErrNotFound)
	}
	return nil
}

// mapError translates pgx errors into the package's sentinel errors.
func mapError(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", op, ErrNotFound)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		switch pgErr.ConstraintName {
		case emailUniqueIndex:
			return fmt.Errorf("%s: %w", op, ErrEmailTaken)
		case usernameUniqueIdx:
			return fmt.Errorf("%s: %w", op, ErrUsernameTaken)
		}
	}
	return fmt.Errorf("%s: %w", op, err)
}

// parseUUID converts UUID text to pgtype.UUID. Invalid text yields ErrNotFound
// because no row can have such an id.
func parseUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	if err := u.Scan(s); err != nil {
		return pgtype.UUID{}, fmt.Errorf("invalid uuid %q: %w", s, ErrNotFound)
	}
	return u, nil
}

// uuidString renders a pgtype.UUID in canonical 8-4-4-4-12 form.
func uuidString(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	b := u.Bytes
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func uuidPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	s := uuidString(u)
	return &s
}

func timePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func toText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func toUser(u authdb.User) User {
	var username *string
	if u.Username.Valid {
		s := u.Username.String
		username = &s
	}
	return User{
		ID:              uuidString(u.ID),
		FirstName:       u.FirstName,
		LastName:        u.LastName,
		Username:        username,
		Email:           u.Email,
		PasswordHash:    u.PasswordHash,
		IsActive:        u.IsActive,
		EmailVerifiedAt: timePtr(u.EmailVerifiedAt),
		LastLoginAt:     timePtr(u.LastLoginAt),
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
	}
}

func toRefreshToken(t authdb.RefreshToken) RefreshToken {
	return RefreshToken{
		ID:         uuidString(t.ID),
		UserID:     uuidString(t.UserID),
		FamilyID:   uuidString(t.FamilyID),
		TokenHash:  t.TokenHash,
		ExpiresAt:  t.ExpiresAt,
		RevokedAt:  timePtr(t.RevokedAt),
		ReplacedBy: uuidPtr(t.ReplacedBy),
		CreatedAt:  t.CreatedAt,
	}
}
