package usecases

import (
	"context"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/inbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

type MeUseCase struct {
	users outbound.UserRepository
	aes   outbound.AES
}

var _ inbound.MeUseCase = (*MeUseCase)(nil)

func NewMeUseCase(users outbound.UserRepository, aes outbound.AES) *MeUseCase {
	return &MeUseCase{
		users: users,
		aes:   aes,
	}
}

func (u *MeUseCase) Me(ctx context.Context, userID string) (inbound.MeResult, error) {
	id, err := valueobjects.ParseID(userID)
	if err != nil {
		return inbound.MeResult{}, err
	}

	user, err := u.users.FindByID(ctx, id.String())
	if err != nil {
		return inbound.MeResult{}, err
	}

	emailBytes, err := u.aes.Decrypt([]byte(user.Email))
	if err != nil {
		return inbound.MeResult{}, err
	}

	return inbound.MeResult{
		ID:         user.ID,
		Email:      string(emailBytes),
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		Status:     user.Status,
		GlobalRole: user.GlobalRole,
	}, nil
}
