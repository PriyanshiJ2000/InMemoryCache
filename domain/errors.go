package domain

import "errors"

var (
	ErrKeyNotFound   = errors.New("key not found")
	ErrKeyExpired    = errors.New("key expired")
	ErrInvalidKey    = errors.New("key cannot be empty")
	ErrInvalidConfig = errors.New("invalid configuration")
	ErrNilValue      = errors.New("value cannot be nil")
)

