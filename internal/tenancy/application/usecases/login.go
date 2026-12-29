package usecases

import (
	"context"
	"encoding/hex"
	"errors"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/inbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

type LoginUseCase struct {
	hmac           outbound.HMAC
	userRepository outbound.UserRepository
	passwordHasher outbound.PasswordHasher
	tokenService   outbound.TokenService
}

var _ inbound.LoginUseCase = (*LoginUseCase)(nil)

func NewLoginUseCase(hmac outbound.HMAC, userRepository outbound.UserRepository, passwordHasher outbound.PasswordHasher, tokenService outbound.TokenService) *LoginUseCase {
	return &LoginUseCase{
		hmac:           hmac,
		userRepository: userRepository,
		passwordHasher: passwordHasher,
		tokenService:   tokenService,
	}
}

func (l *LoginUseCase) Login(ctx context.Context, login inbound.LoginCommand) (inbound.LoginResult, error) {
	// Atlas-Core stores email_hmac as the lowercase hex representation of
	// HMAC-SHA256(email), so the lookup key must use the same encoding.
	emailHMAC := hex.EncodeToString(l.hmac.Generate([]byte(login.Email.GetAddress())))

	result, err := l.userRepository.FindByHMAC(ctx, emailHMAC)
	if err != nil {
		if errors.Is(err, domainerrors.ErrUserNotFound) {
			return inbound.LoginResult{}, domainerrors.ErrInvalidCredentials
		}
		return inbound.LoginResult{}, err
	}

	if !valueobjects.UserStatus(result.Status).IsActive() {
		return inbound.LoginResult{}, domainerrors.ErrUserInactive
	}

	valid, err := l.passwordHasher.Validate([]byte(login.Password.GetPassword()), result.Password)
	if err != nil {
		return inbound.LoginResult{}, err
	}
	if !valid {
		return inbound.LoginResult{}, domainerrors.ErrInvalidCredentials
	}

	token, err := l.tokenService.Generate(result.ID, result.GlobalRole)
	if err != nil {
		return inbound.LoginResult{}, err
	}

	return inbound.LoginResult{
		Token:      token,
		UserID:     result.ID,
		FirstName:  result.FirstName,
		LastName:   result.LastName,
		Status:     result.Status,
		GlobalRole: result.GlobalRole,
	}, nil
}
