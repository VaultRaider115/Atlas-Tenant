package outbound

import (
	"context"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/entities"
)

type RoleRepository interface {
	FindByID(ctx context.Context, organizationID, roleID string) (entities.Role, error)
	ListPermissionsByRole(ctx context.Context, organizationID, roleID string) ([]entities.Permission, error)
}
