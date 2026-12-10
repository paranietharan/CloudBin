package repository

import (
	"context"
	"errors"
	"strings"

	"cloudbin-auth-service/internal/auth/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrConflict = errors.New("conflict")

type Postgres struct {
	db *pgxpool.Pool
}

func NewPostgres(db *pgxpool.Pool) *Postgres {
	return &Postgres{db: db}
}

func (p *Postgres) UserExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := p.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists)
	return exists, err
}

func (p *Postgres) CreateUser(ctx context.Context, email, passwordHash, role string) (uuid.UUID, error) {
	id := uuid.New()
	_, err := p.db.Exec(ctx,
		`INSERT INTO users (id, email, password_hash, role, is_verified, is_active, is_deleted, created_at, updated_at)
         VALUES ($1, $2, $3, $4, TRUE, TRUE, FALSE, NOW(), NOW())`,
		id, email, passwordHash, role,
	)
	if isUniqueViolation(err) {
		return uuid.Nil, ErrConflict
	}
	return id, err
}

func (p *Postgres) GetAuthUserByEmail(ctx context.Context, email string) (model.AuthUser, error) {
	var user model.AuthUser
	err := p.db.QueryRow(ctx,
		`SELECT id, email, password_hash, role, is_verified, is_active, is_deleted FROM users WHERE email = $1`,
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.IsVerified, &user.IsActive, &user.IsDeleted)
	return user, err
}

func (p *Postgres) UpdatePasswordByEmail(ctx context.Context, email, passwordHash string) (bool, error) {
	tag, err := p.db.Exec(ctx,
		`UPDATE users SET password_hash = $1, updated_at = NOW() WHERE email = $2 AND is_deleted = FALSE`,
		passwordHash, email,
	)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return strings.Contains(strings.ToLower(err.Error()), "duplicate")
}
