package errors

import "errors"

var (
	ErrInvalidEmail  = errors.New("invalid email address")
	ErrInvalidFormat = errors.New("invalid input format")
)
