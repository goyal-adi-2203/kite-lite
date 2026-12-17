package domain

import "errors"

var ErrAccountNotFound = errors.New("account not found")
var ErrInstrumentNotFound = errors.New("instrument not found")

type AccountNotFoundError struct {
	ID uint64
}

func (e AccountNotFoundError) Error() string {
	return ErrAccountNotFound.Error()
}

func (e AccountNotFoundError) Unwrap() error {
	return ErrAccountNotFound
}

type InstrumentNotFoundError struct {
	ID uint64
}

func (e InstrumentNotFoundError) Error() string {
	return ErrInstrumentNotFound.Error()
}

func (e InstrumentNotFoundError) Unwrap() error {
	return ErrInstrumentNotFound
}
