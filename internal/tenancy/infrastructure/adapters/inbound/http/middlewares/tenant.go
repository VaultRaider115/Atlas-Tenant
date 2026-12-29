package middlewares

import (
	"context"
	"net/http"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/entities"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

const tenantKey contextKey = "tenant"

type TenantContext struct {
	Organization  entities.Organization
	MembershipID  string
	Role          *entities.Role
	Permissions   map[string]struct{}
	IsSuperAdmin  bool
}

func (t TenantContext) HasPermission(permission string) bool {
	if t.IsSuperAdmin {
		return true
	}
	_, ok := t.Permissions[permission]
	return ok
}

func (t TenantContext) PermissionNames() []string {
	names := make([]string, 0, len(t.Permissions))
	for name := range t.Permissions {
		names = append(names, name)
	}
	return names
}

func RequireTenant(
	organizations outbound.OrganizationRepository,
	memberships outbound.MembershipRepository,
	roles outbound.RoleRepository,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromContext(r.Context())
			if !ok {
				writeJSONError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			organizationID, err := valueobjects.ParseID(r.PathValue("id"))
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid organization id")
				return
			}

			organization, err := organizations.FindByID(r.Context(), organizationID.String())
			if err != nil {
				writeJSONError(w, http.StatusNotFound, "organization not found")
				return
			}
			if !organization.IsActive() {
				writeJSONError(w, http.StatusForbidden, "organization is inactive")
				return
			}

			if IsSuperAdminFromContext(r.Context()) {
				tenant := TenantContext{
					Organization: organization,
					Permissions:  map[string]struct{}{},
					IsSuperAdmin: true,
				}
				ctx := context.WithValue(r.Context(), tenantKey, tenant)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			membership, err := memberships.FindByUserAndOrganization(r.Context(), userID, organizationID.String())
			if err != nil {
				writeJSONError(w, http.StatusForbidden, "you are not a member of this organization")
				return
			}
			if !membership.IsActive() {
				writeJSONError(w, http.StatusForbidden, "membership is inactive")
				return
			}

			role, err := roles.FindByID(r.Context(), organizationID.String(), membership.RoleID.String())
			if err != nil {
				writeJSONError(w, http.StatusForbidden, "membership role does not belong to this organization")
				return
			}

			granted, err := roles.ListPermissionsByRole(r.Context(), organizationID.String(), role.ID.String())
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "failed to resolve tenant permissions")
				return
			}

			permissionSet := make(map[string]struct{}, len(granted))
			for _, permission := range granted {
				permissionSet[permission.Name] = struct{}{}
			}

			tenant := TenantContext{
				Organization: organization,
				MembershipID: membership.ID.String(),
				Role:         &role,
				Permissions:  permissionSet,
			}

			ctx := context.WithValue(r.Context(), tenantKey, tenant)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func TenantFromContext(ctx context.Context) (TenantContext, bool) {
	tenant, ok := ctx.Value(tenantKey).(TenantContext)
	return tenant, ok
}

func HasPermission(ctx context.Context, permission string) bool {
	tenant, ok := TenantFromContext(ctx)
	if !ok {
		return false
	}
	return tenant.HasPermission(permission)
}
