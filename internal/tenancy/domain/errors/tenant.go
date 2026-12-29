package errors

import "errors"

var (
	ErrOrganizationNotFound = errors.New("organization not found")
	ErrOrganizationExists   = errors.New("organization already exists")
	ErrInvalidOrganizationName = errors.New("invalid organization name")
	ErrOrganizationInactive = errors.New("organization is inactive")
)

var (
	ErrRoleNotFound      = errors.New("role not found")
	ErrRoleExists        = errors.New("role already exists")
	ErrInvalidRoleName   = errors.New("invalid role name")
	ErrRoleNameReserved  = errors.New("role name is reserved")
)

var (
	ErrPermissionNotFound    = errors.New("permission not found")
	ErrPermissionExists      = errors.New("permission already exists")
	ErrInvalidPermissionName = errors.New("invalid permission name")
)

var (
	ErrMembershipNotFound      = errors.New("membership not found")
	ErrMembershipAlreadyExists = errors.New("user is already a member of the organization")
	ErrCannotRemoveOwner       = errors.New("cannot remove the last owner of the organization")
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserInactive       = errors.New("user is not active")
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrInvalidToken = errors.New("invalid token")
)
