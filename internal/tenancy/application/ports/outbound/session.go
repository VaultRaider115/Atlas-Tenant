package outbound

import "context"

type SessionRunner interface {
	Run(ctx context.Context, userID string, isSuperAdmin bool, organizationID string, fn func(context.Context) error) error
}
