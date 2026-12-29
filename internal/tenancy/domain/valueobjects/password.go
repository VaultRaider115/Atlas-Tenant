package valueobjects

import (
	"unicode/utf8"

	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
	"golang.org/x/text/unicode/norm"
)

type Password struct {
	valor string
}

// NewPassword validates the password policy and normalizes the input to NFC.
// It is used by both login and user creation flows.
func NewPassword(pass string) (Password, error) {
	if !utf8.ValidString(pass) {
		return Password{}, domainerrors.ErrInvalidUtf8Password
	}

	v := norm.NFC.String(pass)

	switch n := utf8.RuneCountInString(v); {
	case n < 15:
		return Password{}, domainerrors.ErrTooShortPassword
	case n > 128:
		return Password{}, domainerrors.ErrTooLongPassword
	}

	return Password{v}, nil
}

func (p Password) GetPassword() string {
	return p.valor
}

func (p Password) String() string   { return "[REDACTED]" }
func (p Password) GoString() string { return "[REDACTED]" }
