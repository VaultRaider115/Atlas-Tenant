package valueobjects

import "strings"

type UserStatus string

// Atlas-Core stores user statuses using these capitalized values.
const (
	UserStatusActive    UserStatus = "Active"
	UserStatusPending   UserStatus = "Pending"
	UserStatusInactive  UserStatus = "Inactive"
	// UserStatusSuspended is kept as an alias for compatibility.
	UserStatusSuspended UserStatus = UserStatusInactive
)

// IsActive reports whether the status represents an active account. The
// comparison is case-insensitive so lowercase values are also accepted.
func (s UserStatus) IsActive() bool {
	return strings.EqualFold(strings.TrimSpace(string(s)), string(UserStatusActive))
}
