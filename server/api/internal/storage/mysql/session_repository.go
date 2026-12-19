package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
)

type SessionRepository struct {
	db *sql.DB
}

var _ repository.SessionRepository = (*SessionRepository)(nil)

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

// Create implements [repository.SessionRepository].
func (s *SessionRepository) Create(ctx context.Context, session *domain.Session) (*domain.Session, error) {
	if session == nil {
		return nil, fmt.Errorf("create session: session is nil")
	}

	const query = `
		INSERT INTO sessions (
			user_id, access_token_hash, refresh_token_hash,
			access_expires_at, refresh_expires_at
		)
		VALUES (?, ?, ?, ?, ?)
	`

	result, err := s.db.ExecContext(
		ctx,
		query,
		session.UserID,
		session.AccessTokenHash,
		session.RefreshTokenHash,
		session.AccessExpiresAt,
		session.RefreshExpiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get created session ID: %w", err)
	}

	return s.findByID(ctx, uint64(id))
}

// FindByAccessTokenHash implements [repository.SessionRepository].
func (s *SessionRepository) FindByAccessTokenHash(ctx context.Context, hash string) (*domain.Session, error) {
	const query = `
		SELECT id, user_id, access_token_hash, refresh_token_hash,
		       access_expires_at, refresh_expires_at, revoked_at,
		       last_used_at, created_at
		FROM sessions
		WHERE access_token_hash = ?
	`

	session, err := s.find(ctx, query, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("find session by access token hash: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("find session by access token hash: %w", err)
	}
	return session, nil
}

// FindByRefreshTokenHash implements [repository.SessionRepository].
func (s *SessionRepository) FindByRefreshTokenHash(ctx context.Context, hash string) (*domain.Session, error) {
	const query = `
		SELECT id, user_id, access_token_hash, refresh_token_hash,
		       access_expires_at, refresh_expires_at, revoked_at,
		       last_used_at, created_at
		FROM sessions
		WHERE refresh_token_hash = ?
	`

	session, err := s.find(ctx, query, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("find session by refresh token hash: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("find session by refresh token hash: %w", err)
	}
	return session, nil
}

// Replace implements [repository.SessionRepository].
func (s *SessionRepository) Replace(ctx context.Context, oldRefreshHash string, session *domain.Session) (bool, error) {
	if session == nil {
		return false, fmt.Errorf("replace session: session is nil")
	}

	const query = `
		UPDATE sessions
		SET access_token_hash = ?, refresh_token_hash = ?,
		    access_expires_at = ?, refresh_expires_at = ?
		WHERE refresh_token_hash = ?
		  AND revoked_at IS NULL
		  AND refresh_expires_at > UTC_TIMESTAMP(6)
	`

	result, err := s.db.ExecContext(
		ctx,
		query,
		session.AccessTokenHash,
		session.RefreshTokenHash,
		session.AccessExpiresAt,
		session.RefreshExpiresAt,
		oldRefreshHash,
	)
	if err != nil {
		return false, fmt.Errorf("replace session: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("get refresh replacement affected rows: %w", err)
	}
	return affected == 1, nil
}

// Revoke implements [repository.SessionRepository].
func (s *SessionRepository) Revoke(ctx context.Context, id uint64) error {
	const query = `
		UPDATE sessions
		SET revoked_at = COALESCE(revoked_at, CURRENT_TIMESTAMP(6))
		WHERE id = ?
	`

	if _, err := s.db.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("revoke session %d: %w", id, err)
	}
	return nil
}

// RevokeForUser implements [repository.SessionRepository].
func (s *SessionRepository) RevokeForUser(ctx context.Context, userID uint64) error {
	const query = `
		UPDATE sessions
		SET revoked_at = COALESCE(revoked_at, CURRENT_TIMESTAMP(6))
		WHERE user_id = ? AND revoked_at IS NULL
	`

	if _, err := s.db.ExecContext(ctx, query, userID); err != nil {
		return fmt.Errorf("revoke sessions for user %d: %w", userID, err)
	}
	return nil
}

// UpdateLastUsed implements [repository.SessionRepository].
func (s *SessionRepository) UpdateLastUsed(ctx context.Context, id uint64) error {
	const query = `
		UPDATE sessions
		SET last_used_at = CURRENT_TIMESTAMP(6)
		WHERE id = ?
	`

	if _, err := s.db.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("update last-used time for session %d: %w", id, err)
	}
	return nil
}

func (s *SessionRepository) findByID(ctx context.Context, id uint64) (*domain.Session, error) {
	const query = `
		SELECT id, user_id, access_token_hash, refresh_token_hash,
		       access_expires_at, refresh_expires_at, revoked_at,
		       last_used_at, created_at
		FROM sessions
		WHERE id = ?
	`

	session, err := s.find(ctx, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("find session %d: %w", id, err)
	}
	return session, err
}

func (s *SessionRepository) find(ctx context.Context, query string, args ...any) (*domain.Session, error) {
	session := &domain.Session{}
	var revokedAt sql.NullTime
	var lastUsedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&session.ID,
		&session.UserID,
		&session.AccessTokenHash,
		&session.RefreshTokenHash,
		&session.AccessExpiresAt,
		&session.RefreshExpiresAt,
		&revokedAt,
		&lastUsedAt,
		&session.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if revokedAt.Valid {
		value := revokedAt.Time
		session.RevokedAt = &value
	}
	if lastUsedAt.Valid {
		value := lastUsedAt.Time
		session.LastUsedAt = &value
	}

	return session, nil
}
