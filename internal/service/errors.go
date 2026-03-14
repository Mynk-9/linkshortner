package service

import "errors"

var (
	ErrCustomTooShort = errors.New("custom short URL must be at least 5 characters")
	ErrInvalidShort   = errors.New("invalid short URL format")
	ErrBlockedWord    = errors.New("custom short URL is a reserved word")
)
