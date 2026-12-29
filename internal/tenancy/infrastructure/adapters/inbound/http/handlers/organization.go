package handlers

import (
	"net/http"
	"sort"

	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/inbound/http/dto"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/inbound/http/middlewares"
)

func (h *Handler) ListOrganizations(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.UserIDFromContext(r.Context())
	if !ok {
		writeUseCaseError(w, domainerrors.ErrUnauthorized)
		return
	}
	globalRole, _ := middlewares.GlobalRoleFromContext(r.Context())

	organizations, err := h.organizations.List(r.Context(), userID, globalRole)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	response := make([]dto.OrganizationResponse, 0, len(organizations))
	for _, organization := range organizations {
		response = append(response, dto.NewOrganizationResponse(organization))
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) GetOrganization(w http.ResponseWriter, r *http.Request) {
	tenant, ok := middlewares.TenantFromContext(r.Context())
	if !ok {
		writeUseCaseError(w, domainerrors.ErrUnauthorized)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewOrganizationResponse(tenant.Organization))
}

func (h *Handler) GetTenantContext(w http.ResponseWriter, r *http.Request) {
	tenant, ok := middlewares.TenantFromContext(r.Context())
	if !ok {
		writeUseCaseError(w, domainerrors.ErrUnauthorized)
		return
	}

	permissions := tenant.PermissionNames()
	sort.Strings(permissions)

	response := dto.TenantContextResponse{
		Organization: dto.NewOrganizationResponse(tenant.Organization),
		SuperAdmin:   tenant.IsSuperAdmin,
		Permissions:  permissions,
	}
	if tenant.Role != nil {
		role := dto.NewRoleResponse(*tenant.Role)
		response.Role = &role
	}

	writeJSON(w, http.StatusOK, response)
}
