package outbound

import (
	"context"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/entities"
)

type OrganizationRepository interface {
	FindByID(ctx context.Context, id string) (entities.Organization, error)
	ListByUser(ctx context.Context, userID string) ([]entities.Organization, error)
	ListAll(ctx context.Context) ([]entities.Organization, error)
}
