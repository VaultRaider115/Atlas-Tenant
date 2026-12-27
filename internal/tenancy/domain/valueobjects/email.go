package valueobjects

import (
	"fmt"
	"net/mail"

	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
)

type Email struct {
	value string
}

func NewEmail(email string) (Email, error) {
	address, err := mail.ParseAddress(email)
	if err != nil {
		return Email{}, fmt.Errorf("%w: %v", domainerrors.ErrInvalidEmail, err)
	}

	if address.Name != "" || address.Address != email {
		return Email{}, domainerrors.ErrInvalidFormat
	}

	return Email{
		value: address.Address,
	}, nil
}

func (e Email) GetAddress() string {
	return e.value
}
