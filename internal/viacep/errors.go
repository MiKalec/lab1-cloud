package viacep

import "errors"

var (
	ErrNotFound      = errors.New("CEP not found")
	ErrInvalidFormat = errors.New("invalid CEP format")
)
