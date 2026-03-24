package domain

import "errors"

var (
	ErrContactRequired  = errors.New("email or phone is required")
	ErrNameRequired     = errors.New("name is required")
	ErrPasswordTooShort = errors.New("password must be at least 8 characters")
	ErrInvalidEmail     = errors.New("email is invalid")
	ErrInvalidPhone     = errors.New("phone is invalid")
	ErrEmailTaken       = errors.New("email is already registered")
	ErrPhoneTaken       = errors.New("phone is already registered")
)
