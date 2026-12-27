package errors

import "errors"

var (
	ErrInvalidUtf8Password = errors.New("invalid utf8 password")
	ErrTooShortPassword    = errors.New("invalid password, too short")
	ErrTooLongPassword     = errors.New("invalid password, too long")
)
