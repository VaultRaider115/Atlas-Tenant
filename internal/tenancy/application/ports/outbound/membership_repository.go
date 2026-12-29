package outbound

import (
	"context"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/entities"
)

type MembershipRepository interface {
	FindByUserAndOrganization(ctx context.Context, userID, organizationID string) (entities.Membership, error)
}
