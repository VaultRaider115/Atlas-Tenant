package routes

import (
	"net/http"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/inbound/http/handlers"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/inbound/http/middlewares"
)

func Router(
	handler *handlers.Handler,
	tokens outbound.TokenService,
	sessions outbound.SessionRunner,
	organizations outbound.OrganizationRepository,
	memberships outbound.MembershipRepository,
	roles outbound.RoleRepository,
) *http.ServeMux {
	mux := http.NewServeMux()

	requireAuth := middlewares.RequireAuth(tokens)
	requireSession := middlewares.RequireSession(sessions)
	requireTenant := middlewares.RequireTenant(organizations, memberships, roles)

	authenticated := func(next http.HandlerFunc) http.Handler {
		return requireAuth(requireSession(next))
	}
	tenantScoped := func(next http.HandlerFunc) http.Handler {
		return requireAuth(requireSession(requireTenant(next)))
	}

	mux.HandleFunc("GET /health", handlers.Health)
	mux.Handle("POST /auth/login", http.HandlerFunc(handler.Login))
	mux.Handle("GET /auth/me", authenticated(handler.Me))

	mux.Handle("GET /organizations", authenticated(handler.ListOrganizations))
	mux.Handle("GET /organizations/{id}", tenantScoped(handler.GetOrganization))
	mux.Handle("GET /organizations/{id}/context", tenantScoped(handler.GetTenantContext))

	return mux
}
