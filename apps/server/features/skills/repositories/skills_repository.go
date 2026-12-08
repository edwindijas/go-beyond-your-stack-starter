package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	skillsdb "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/db"
)

// Skill is the domain representation of a row in the skills table.
type Skill struct {
	ID        int64
	Name      string
	ParentID  *int64
	CreatedAt time.Time
	UpdatedAt time.Time
	Type      string
	CanTutor  bool
	// LanguageSlug is the catalogue language this skill stands for, or nil.
	LanguageSlug *string
}

// SeedSkill is the data the seeder writes for one skill.
type SeedSkill struct {
	Name     string
	ParentID *int64
	Type     string
	CanTutor bool
	// LanguageSlug is optional; nil stores NULL.
	LanguageSlug *string
}

var (
	ErrNotFound         = errors.New("skill not found")
	ErrDuplicateName    = errors.New("skill name already exists")
	ErrParentNotFound   = errors.New("parent skill not found")
	ErrHasChildren      = errors.New("skill has child skills")
	ErrInvalidHierarchy = errors.New("skill cannot be its own parent")
	ErrInUse            = errors.New("skill is referenced by user skills")
)

// SkillsRepository provides persistence operations for skills.
type SkillsRepository interface {
	Create(ctx context.Context, name string, parentID *int64) (Skill, error)
	// CreateIfNotExists inserts a skill unless one with the same name exists.
	// created reports whether a row was inserted; when false, the returned
	// Skill is the existing row with that name.
	CreateIfNotExists(ctx context.Context, name string, parentID *int64) (skill Skill, created bool, err error)
	// Seed inserts a skill with its type and can_tutor flag. When the name
	// already exists, type, can_tutor and language_slug are updated and created is false; the
	// parent is left unchanged.
	Seed(ctx context.Context, in SeedSkill) (skill Skill, created bool, err error)
	GetByID(ctx context.Context, id int64) (Skill, error)
	GetByName(ctx context.Context, name string) (Skill, error)
	ListAll(ctx context.Context) ([]Skill, error)
	ListRoots(ctx context.Context) ([]Skill, error)
	ListChildren(ctx context.Context, parentID int64) ([]Skill, error)
	Update(ctx context.Context, id int64, name string, parentID *int64) (Skill, error)
	Delete(ctx context.Context, id int64) error
}

type skillsRepository struct {
	q *skillsdb.Queries
}

// NewSkillsRepository returns a SkillsRepository backed by the sqlc queries.
func NewSkillsRepository(conn skillsdb.DBTX) SkillsRepository {
	return &skillsRepository{q: skillsdb.New(conn)}
}

const (
	opCreate       = "create skill"
	opGet          = "get skill"
	opGetByName    = "get skill by name"
	opCreateIfNew  = "create skill if not exists"
	opSeed         = "seed skill"
	opListAll      = "list all skills"
	opListRoots    = "list root skills"
	opListChildren = "list child skills"
	opUpdate       = "update skill"
	opDelete       = "delete skill"
)

func (r *skillsRepository) Create(ctx context.Context, name string, parentID *int64) (Skill, error) {
	row, err := r.q.CreateSkill(ctx, skillsdb.CreateSkillParams{Name: name, ParentID: toPgInt8(parentID)})
	if err != nil {
		return Skill{}, mapError(opCreate, err)
	}
	return toSkill(row), nil
}

func (r *skillsRepository) CreateIfNotExists(ctx context.Context, name string, parentID *int64) (Skill, bool, error) {
	row, err := r.q.CreateSkillIfNotExists(ctx, skillsdb.CreateSkillIfNotExistsParams{Name: name, ParentID: toPgInt8(parentID)})
	if err == nil {
		return toSkill(row), true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Skill{}, false, mapError(opCreateIfNew, err)
	}
	// ON CONFLICT DO NOTHING returned no row: the name already exists.
	existing, err := r.q.GetSkillByName(ctx, name)
	if err != nil {
		return Skill{}, false, mapError(opCreateIfNew, err)
	}
	return toSkill(existing), false, nil
}

func (r *skillsRepository) Seed(ctx context.Context, in SeedSkill) (Skill, bool, error) {
	typ := skillsdb.SkillType(in.Type)
	row, err := r.q.SeedSkillIfNotExists(ctx, skillsdb.SeedSkillIfNotExistsParams{
		Name: in.Name, ParentID: toPgInt8(in.ParentID), Type: typ, CanTutor: in.CanTutor, LanguageSlug: toPgText(in.LanguageSlug),
	})
	if err == nil {
		return toSkill(row), true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Skill{}, false, mapError(opSeed, err)
	}
	// ON CONFLICT DO NOTHING returned no row: refresh the seeded attributes.
	existing, err := r.q.UpdateSkillAttributesByName(ctx, skillsdb.UpdateSkillAttributesByNameParams{
		Name: in.Name, Type: typ, CanTutor: in.CanTutor, LanguageSlug: toPgText(in.LanguageSlug),
	})
	if err != nil {
		return Skill{}, false, mapError(opSeed, err)
	}
	return toSkill(existing), false, nil
}

func (r *skillsRepository) GetByName(ctx context.Context, name string) (Skill, error) {
	row, err := r.q.GetSkillByName(ctx, name)
	if err != nil {
		return Skill{}, mapError(opGetByName, err)
	}
	return toSkill(row), nil
}

func (r *skillsRepository) GetByID(ctx context.Context, id int64) (Skill, error) {
	row, err := r.q.GetSkill(ctx, id)
	if err != nil {
		return Skill{}, mapError(opGet, err)
	}
	return toSkill(row), nil
}

func (r *skillsRepository) ListAll(ctx context.Context) ([]Skill, error) {
	rows, err := r.q.ListAllSkills(ctx)
	if err != nil {
		return nil, mapError(opListAll, err)
	}
	return toSkills(rows), nil
}

func (r *skillsRepository) ListRoots(ctx context.Context) ([]Skill, error) {
	rows, err := r.q.ListRootSkills(ctx)
	if err != nil {
		return nil, mapError(opListRoots, err)
	}
	return toSkills(rows), nil
}

func (r *skillsRepository) ListChildren(ctx context.Context, parentID int64) ([]Skill, error) {
	rows, err := r.q.ListChildSkills(ctx, toPgInt8(&parentID))
	if err != nil {
		return nil, mapError(opListChildren, err)
	}
	return toSkills(rows), nil
}

func (r *skillsRepository) Update(ctx context.Context, id int64, name string, parentID *int64) (Skill, error) {
	row, err := r.q.UpdateSkill(ctx, skillsdb.UpdateSkillParams{ID: id, Name: name, ParentID: toPgInt8(parentID)})
	if err != nil {
		return Skill{}, mapError(opUpdate, err)
	}
	return toSkill(row), nil
}

func (r *skillsRepository) Delete(ctx context.Context, id int64) error {
	n, err := r.q.DeleteSkill(ctx, id)
	if err != nil {
		return mapError(opDelete, err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

const (
	pgUniqueViolation   = "23505"
	pgFKViolation       = "23503"
	pgRestrictViolation = "23001"
	pgCheckViolation    = "23514"

	constraintNameUnique   = "skills_name_key"
	constraintParentFK     = "skills_parent_id_fkey"
	constraintNoSelfParent = "skills_no_self_parent"
	constraintUserSkillFK  = "user_skills_skill_id_fkey"
)

// mapError converts pgx/Postgres errors into repository sentinel errors.
// Foreign key violations are distinguished by operation: on delete they mean
// the skill still has children, otherwise the referenced parent is missing.
// Unmapped errors are wrapped with the operation name.
func mapError(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case pgUniqueViolation:
			if pgErr.ConstraintName == constraintNameUnique {
				return ErrDuplicateName
			}
		case pgFKViolation:
			if op == opDelete && pgErr.ConstraintName == constraintUserSkillFK {
				return ErrInUse
			}
			if pgErr.ConstraintName == constraintParentFK {
				if op == opDelete {
					return ErrHasChildren
				}
				return ErrParentNotFound
			}
		case pgRestrictViolation:
			if op == opDelete && pgErr.ConstraintName == constraintParentFK {
				return ErrHasChildren
			}
			if op == opDelete && pgErr.ConstraintName == constraintUserSkillFK {
				return ErrInUse
			}
		case pgCheckViolation:
			if pgErr.ConstraintName == constraintNoSelfParent {
				return ErrInvalidHierarchy
			}
		}
	}
	return fmt.Errorf("%s: %w", op, err)
}

func toPgInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func toSkill(s skillsdb.Skill) Skill {
	var parent *int64
	if s.ParentID.Valid {
		v := s.ParentID.Int64
		parent = &v
	}
	return Skill{
		ID:           s.ID,
		Name:         s.Name,
		ParentID:     parent,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
		LanguageSlug: fromPgText(s.LanguageSlug),
	}
}

func toPgText(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func fromPgText(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func toSkills(rows []skillsdb.Skill) []Skill {
	out := make([]Skill, 0, len(rows))
	for _, r := range rows {
		out = append(out, toSkill(r))
	}
	return out
}
