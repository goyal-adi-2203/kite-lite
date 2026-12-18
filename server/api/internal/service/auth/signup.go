package auth

import (
	"context"
	"database/sql"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
)

type AuthService struct {
	db          *sql.DB
	userRepo    repository.UserRepository
	openingCash string
}

func NewAuthService(db *sql.DB, userRepo repository.UserRepository) *AuthService {
	return &AuthService{
		db:          db,
		userRepo:    userRepo,
		openingCash: "1000000.00000000",
	}
}


func (s *AuthService) Signup(ctx context.Context, input SignupInput) (*SignupResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := input.Password

	if _, err := mail.ParseAddress(email); err != nil {
		return nil, fmt.Errorf("invalid email")
	}
	if len(password) < 12 {
		return nil, fmt.Errorf("password must be at least 12 characters")
	}

	passwordHash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin signup: %w", err)
	}
	defer tx.Rollback()

	user, err := s.userRepo.Create(ctx, tx, &domain.User{
		Email:         email,
		PasswordHash:  passwordHash,
		Status:        domain.UserStatusActive,
		EmailVerified: false,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	})
	if err != nil {
		return nil, err
	}

	externalID := fmt.Sprintf("account-%d", user.ID)
	result, err := tx.ExecContext(ctx, `
		INSERT INTO accounts (
			user_id, external_id, currency, available_balance, status
		)
		VALUES (?, ?, 'INR', ?, 'ACTIVE')
	`, user.ID, externalID, s.openingCash)
	if err != nil {
		return nil, fmt.Errorf("create trading account: %w", err)
	}

	accountID, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get trading account ID: %w", err)
	}

	reference := fmt.Sprintf("SIGNUP_OPENING_BALANCE_%d", accountID)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO cash_ledger_entries (
			account_id, order_id, execution_id, entry_type,
			amount, currency, reference_id
		)
		VALUES (?, NULL, NULL, 'OPENING_BALANCE', ?, 'INR', ?)
	`, accountID, s.openingCash, reference); err != nil {
		return nil, fmt.Errorf("create opening ledger entry: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit signup: %w", err)
	}

	user.PasswordHash = ""
	return &SignupResult{User: user, AccountID: uint64(accountID)}, nil
}
