package entities

import (
	"strings"
	"time"

	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

const maxOrganizationNameLength = 120

type Organization struct {
	ID        valueobjects.ID
	Name      string
	Status    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewOrganization(name string) (Organization, error) {
	clean, err := validateOrganizationName(name)
	if err != nil {
		return Organization{}, err
	}

	return Organization{
		Name:   clean,
		Status: true,
	}, nil
}

func ReconstructOrganization(id valueobjects.ID, name string, status bool, createdAt, updatedAt time.Time) Organization {
	return Organization{
		ID:        id,
		Name:      name,
		Status:    status,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}

func (o Organization) IsActive() bool {
	return o.Status
}

func validateOrganizationName(name string) (string, error) {
	clean := strings.TrimSpace(name)
	if clean == "" || len(clean) > maxOrganizationNameLength {
		return "", domainerrors.ErrInvalidOrganizationName
	}
	return clean, nil
}
