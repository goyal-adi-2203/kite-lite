package mysql

import (
	"context"
	"database/sql"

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


// Create implements [repository.UserRepository].
func (u *UserRepository) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	panic("unimplemented")
}

// FindByEmail implements [repository.UserRepository].
func (u *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	panic("unimplemented")
}

// FindByID implements [repository.UserRepository].
func (u *UserRepository) FindByID(ctx context.Context, id uint64) (*domain.User, error) {
	panic("unimplemented")
}