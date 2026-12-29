package entities

import (
	"time"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

type Membership struct {
	ID             valueobjects.ID
	UserID         valueobjects.ID
	OrganizationID valueobjects.ID
	RoleID         valueobjects.ID
	CreatedAt      time.Time
}

func NewMembership(userID, organizationID, roleID valueobjects.ID) Membership {
	return Membership{
		UserID:         userID,
		OrganizationID: organizationID,
		RoleID:         roleID,
	}
}

func ReconstructMembership(id, userID, organizationID, roleID valueobjects.ID, createdAt time.Time) Membership {
	return Membership{
		ID:             id,
		UserID:         userID,
		OrganizationID: organizationID,
		RoleID:         roleID,
		CreatedAt:      createdAt,
	}
}
