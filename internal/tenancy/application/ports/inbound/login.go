package inbound

import (
	"context"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

type LoginCommand struct {
	Email    valueobjects.Email
	Password valueobjects.Password
}

type LoginResult struct {
	Token      string
	UserID     string
	FirstName  string
	LastName   string
	Status     string
	GlobalRole string
}

type LoginUseCase interface {
	Login(ctx context.Context, command LoginCommand) (LoginResult, error)
}
