package domain

import "errors"

var ErrAccountNotFound = errors.New("account not found")
var ErrInstrumentNotFound = errors.New("instrument not found")

// Account Not Found Error
type AccountNotFoundError struct {
	ID uint64
}

func (e AccountNotFoundError) Error() string {
	return ErrAccountNotFound.Error()
}

func (e AccountNotFoundError) Unwrap() error {
	return ErrAccountNotFound
}

// Instrument Not Found Error
type InstrumentNotFoundError struct {
	ID uint64
}

func (e InstrumentNotFoundError) Error() string {
	return ErrInstrumentNotFound.Error()
}

func (e InstrumentNotFoundError) Unwrap() error {
	return ErrInstrumentNotFound
}



var (
	ErrUserNotFound			= errors.New("User Not Found")
	ErrEmailAlreadyUsed		= errors.New("Email already in use")
	ErrInvalidCredentials	= errors.New("Invalid Email or Password")
)

// User Not Found Error
type UserNotFoundError struct {
	ID uint64
}

func (e UserNotFoundError) Error() string {
	return ErrUserNotFound.Error()
}

func (e UserNotFoundError) Unwrap() error {
	return ErrUserNotFound
}

// EmailAlreadyUsedError
type EmailAlreadyUsedError struct {
	ID uint64
}

func (e EmailAlreadyUsedError) Error() string {
	return ErrEmailAlreadyUsed.Error()
}

func (e EmailAlreadyUsedError) Unwrap() error {
	return ErrEmailAlreadyUsed
}


// InvalidCredentials Error
type InvalidCredentialsError struct {
	ID uint64
}

func (e InvalidCredentialsError) Error() string {
	return ErrInvalidCredentials.Error()
}

func (e InvalidCredentialsError) Unwrap() error {
	return ErrInvalidCredentials
}



var ErrInvalidSearchQuery = errors.New("invalid instrument search query")

var ErrInvalidOrderPagination = errors.New("invalid order pagination")

var (
	ErrWatchlistItemExists   = errors.New("watchlist item already exists")
	ErrWatchlistItemNotFound = errors.New("watchlist item not found")
	ErrInstrumentNotActive   = errors.New("instrument is not active")
)

var ErrInvalidInstrumentID = errors.New("invalid instrument ID")
