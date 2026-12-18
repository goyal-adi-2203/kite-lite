package auth

import (
	"database/sql"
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

