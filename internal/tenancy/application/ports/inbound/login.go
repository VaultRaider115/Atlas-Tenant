package inbound

import "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"

type LoginCommand struct {
	Email    valueobjects.Email
	Password valueobjects.Password
}
