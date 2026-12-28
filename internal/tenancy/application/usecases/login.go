package usecases

import (
	"context"
	"fmt"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/inbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

type LoginUseCase struct {
	hmac           outbound.HMAC
	userRepository outbound.UserRepository
	passwordHasher outbound.PasswordHasher
}

func NewLoginUseCase(hmac outbound.HMAC, userRepository outbound.UserRepository, passwordHasher outbound.PasswordHasher) *LoginUseCase {
	return &LoginUseCase{
		hmac,
		userRepository,
		passwordHasher,
	}
}

func (l *LoginUseCase) Login(cfx context.Context, login inbound.LoginCommand) (outbound.UserCredentials, error) {
	emailHMAC := string(l.hmac.Generate([]byte(login.Email.GetAddress())))
	result, err := l.userRepository.FindByHMAC(cfx, emailHMAC)
	if err != nil {
		return outbound.UserCredentials{}, err
	}

	if result.Status != string(valueobjects.UserStatusActive) {
		return outbound.UserCredentials{}, fmt.Errorf("the user aren't active")
	}

	if valid, err := l.passwordHasher.Validate([]byte(login.Password.GetPassword()), result.Password); err != nil {
		return outbound.UserCredentials{}, err
	} else if !valid {
		return outbound.UserCredentials{}, fmt.Errorf("the credentials are incorrect")
	}

	return result, nil
}
