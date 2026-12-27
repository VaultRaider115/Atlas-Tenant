package dto

import (
	inbound "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/inbound"
	valueobjects "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r LoginRequest) Parse() (inbound.LoginCommand, error) {
	email, err := valueobjects.NewEmail(r.Email)
	if err != nil {
		return inbound.LoginCommand{}, err
	}

	password, err := valueobjects.NewPassword(r.Password)
	if err != nil {
		return inbound.LoginCommand{}, err
	}

	return inbound.LoginCommand{
		Email:    email,
		Password: password,
	}, nil
}
