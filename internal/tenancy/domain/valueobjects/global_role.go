package valueobjects

import "strings"

// Global roles define the platform-level identity of a user. Organization
// roles and permissions live in the tenant model (role + membership).
const (
	GlobalRoleSuperAdmin = "superadmin"
	GlobalRoleAdmin      = "admin"
	GlobalRoleClient     = "cliente"
)

// IsSuperAdminRole reports whether a global role grants platform-wide access.
// "admin" is accepted as an alias of "superadmin".
func IsSuperAdminRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case GlobalRoleSuperAdmin, GlobalRoleAdmin:
		return true
	default:
		return false
	}
}
