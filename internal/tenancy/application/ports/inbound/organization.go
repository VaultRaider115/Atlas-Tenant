package inbound

import (
	"context"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/entities"
)

type OrganizationUseCase interface {
	List(ctx context.Context, userID, globalRole string) ([]entities.Organization, error)
}
