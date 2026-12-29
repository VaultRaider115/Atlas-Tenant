package dto

import (
	"time"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/entities"
)

type OrganizationResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Status    bool      `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewOrganizationResponse(organization entities.Organization) OrganizationResponse {
	return OrganizationResponse{
		ID:        organization.ID.String(),
		Name:      organization.Name,
		Status:    organization.Status,
		CreatedAt: organization.CreatedAt,
		UpdatedAt: organization.UpdatedAt,
	}
}

type RoleResponse struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	Name           string    `json:"name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func NewRoleResponse(role entities.Role) RoleResponse {
	return RoleResponse{
		ID:             role.ID.String(),
		OrganizationID: role.OrganizationID.String(),
		Name:           role.Name,
		CreatedAt:      role.CreatedAt,
		UpdatedAt:      role.UpdatedAt,
	}
}

type TenantContextResponse struct {
	Organization OrganizationResponse `json:"organization"`
	SuperAdmin   bool                 `json:"superadmin"`
	Role         *RoleResponse        `json:"role,omitempty"`
	Permissions  []string             `json:"permissions"`
}
