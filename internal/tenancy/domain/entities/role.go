package entities

import (
	"strings"
	"time"

	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

const maxRoleNameLength = 80

type Role struct {
	ID             valueobjects.ID
	OrganizationID valueobjects.ID
	Name           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewRole(organizationID valueobjects.ID, name string) (Role, error) {
	clean := strings.TrimSpace(name)
	if clean == "" || len(clean) > maxRoleNameLength {
		return Role{}, domainerrors.ErrInvalidRoleName
	}

	return Role{
		OrganizationID: organizationID,
		Name:           clean,
	}, nil
}

func ReconstructRole(id, organizationID valueobjects.ID, name string, createdAt, updatedAt time.Time) Role {
	return Role{
		ID:             id,
		OrganizationID: organizationID,
		Name:           name,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	}
}
