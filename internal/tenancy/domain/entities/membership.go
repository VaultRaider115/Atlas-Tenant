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
	Status         bool
	CreatedAt      time.Time
}

func NewMembership(userID, organizationID, roleID valueobjects.ID) Membership {
	return Membership{
		UserID:         userID,
		OrganizationID: organizationID,
		RoleID:         roleID,
		Status:         true,
	}
}

func ReconstructMembership(id, userID, organizationID, roleID valueobjects.ID, status bool, createdAt time.Time) Membership {
	return Membership{
		ID:             id,
		UserID:         userID,
		OrganizationID: organizationID,
		RoleID:         roleID,
		Status:         status,
		CreatedAt:      createdAt,
	}
}

func (m Membership) IsActive() bool {
	return m.Status
}
