package usecases

import (
	"context"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/inbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/entities"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

type OrganizationUseCase struct {
	organizations outbound.OrganizationRepository
}

var _ inbound.OrganizationUseCase = (*OrganizationUseCase)(nil)

func NewOrganizationUseCase(organizations outbound.OrganizationRepository) *OrganizationUseCase {
	return &OrganizationUseCase{organizations: organizations}
}

func (u *OrganizationUseCase) List(ctx context.Context, userID, globalRole string) ([]entities.Organization, error) {
	id, err := valueobjects.ParseID(userID)
	if err != nil {
		return nil, err
	}

	if valueobjects.IsSuperAdminRole(globalRole) {
		return u.organizations.ListAll(ctx)
	}

	return u.organizations.ListByUser(ctx, id.String())
}
