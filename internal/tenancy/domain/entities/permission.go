package entities

import (
	"strings"
	"time"

	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

const maxPermissionNameLength = 80

type Permission struct {
	ID             valueobjects.ID
	OrganizationID valueobjects.ID
	Name           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewPermission(organizationID valueobjects.ID, name string) (Permission, error) {
	clean := strings.TrimSpace(name)
	if clean == "" || len(clean) > maxPermissionNameLength {
		return Permission{}, domainerrors.ErrInvalidPermissionName
	}

	return Permission{
		OrganizationID: organizationID,
		Name:           clean,
	}, nil
}

func ReconstructPermission(id, organizationID valueobjects.ID, name string, createdAt, updatedAt time.Time) Permission {
	return Permission{
		ID:             id,
		OrganizationID: organizationID,
		Name:           name,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	}
}
