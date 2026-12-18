package domain

import "time"


type UserStatus string
const (
	UserStatusActive	UserStatus = "ACTIVE"
	UserStatusInactive	UserStatus = "INACTIVE"
	UserStatusLocked	UserStatus = "LOCKED"
)

type User struct {
	ID				uint64    `db:"id"`
	Email			string    `db:"email"`
	PasswordHash	string    `db:"password_hash"`
	Status			UserStatus`db:"status"`
	EmailVerified 	bool      `db:"email_verified"`
	CreatedAt     	time.Time `db:"created_at"`
	UpdatedAt     	time.Time `db:"updated_at"`
}


