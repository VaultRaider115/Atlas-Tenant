package outbound

import "context"

type UserRepository interface {
	FindByHMAC(ctx context.Context, emailHMAC string) (UserCredentials, error)
	FindByID(ctx context.Context, id string) (UserCredentials, error)
}
