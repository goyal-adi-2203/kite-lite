package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
)

type UserRepository struct {
	db *sql.DB
}

var _ repository.UserRepository = (*UserRepository)(nil)

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, tx *sql.Tx, user *domain.User) (*domain.User, error) {
	const query = `
		INSERT INTO users (email, password_hash, status, email_verified)
		VALUES (?, ?, ?, ?)
	`

	result, err := tx.ExecContext(
		ctx,
		query,
		user.Email,
		user.PasswordHash,
		user.Status,
		user.EmailVerified,
	)
	if err != nil {
		var mysqlErr *mysqlDriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, fmt.Errorf("%w", domain.ErrEmailAlreadyUsed)
		}
		return nil, fmt.Errorf("create user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get created user ID: %w", err)
	}
	user.ID = uint64(id)

	return r.findByIDTx(ctx, tx, user.ID)
}

func (r *UserRepository) FindByID(ctx context.Context, id uint64) (*domain.User, error) {
	const query = `
		SELECT id, email, password_hash, status, email_verified, created_at, updated_at
		FROM users
		WHERE id = ?
	`

	user := &domain.User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Status,
		&user.EmailVerified,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("user %d: %w", id, domain.UserNotFoundError{ID: id})
	}
	if err != nil {
		return nil, fmt.Errorf("find user %d: %w", id, err)
	}
	return user, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	const query = `
		SELECT id, email, password_hash, status, email_verified, created_at, updated_at
		FROM users
		WHERE email = ?
	`

	user := &domain.User{}
	err := r.db.QueryRowContext(ctx, query, strings.TrimSpace(strings.ToLower(email))).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Status,
		&user.EmailVerified,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	return user, nil
}

func (r *UserRepository) findByIDTx(ctx context.Context, tx *sql.Tx, id uint64) (*domain.User, error) {
	const query = `
		SELECT id, email, password_hash, status, email_verified, created_at, updated_at
		FROM users
		WHERE id = ?
	`

	user := &domain.User{}
	err := tx.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Status,
		&user.EmailVerified,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("find created user %d: %w", id, err)
	}
	return user, nil
}

func (r *UserRepository) SetEmailVerified(ctx context.Context, tx *sql.Tx, id uint64) error {
	result, err := tx.ExecContext(ctx, `
		UPDATE users
		SET email_verified = TRUE, updated_at = UTC_TIMESTAMP(6)
		WHERE id = ? AND email_verified = FALSE
	`, id)
	if err != nil {
		return fmt.Errorf("mark email verified: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get email verification affected rows: %w", err)
	}
	if affected != 1 {
		return fmt.Errorf("user %d is already verified or does not exist", id)
	}
	return nil
}

func (r *UserRepository) SetPasswordHash(ctx context.Context, tx *sql.Tx, id uint64, passwordHash string) error {
	result, err := tx.ExecContext(ctx, `
		UPDATE users
		SET password_hash = ?, updated_at = UTC_TIMESTAMP(6)
		WHERE id = ?
	`, passwordHash, id)
	if err != nil {
		return fmt.Errorf("update password hash: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get password update affected rows: %w", err)
	}
	if affected != 1 {
		return fmt.Errorf("user %d does not exist", id)
	}
	return nil
}
