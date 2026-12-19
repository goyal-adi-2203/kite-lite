package auth

import (
	"database/sql"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
)

type AuthService struct {
	db          *sql.DB
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	openingCash string
}

func NewAuthService(db *sql.DB, userRepo repository.UserRepository, sessionRepo repository.SessionRepository) *AuthService {
	return &AuthService{
		db:          db,
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		openingCash: "1000000.00000000",
	}
}
