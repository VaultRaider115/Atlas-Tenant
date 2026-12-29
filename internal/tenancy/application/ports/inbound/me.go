package inbound

import "context"

type MeResult struct {
	ID         string
	Email      string
	FirstName  string
	LastName   string
	Status     string
	GlobalRole string
}

type MeUseCase interface {
	Me(ctx context.Context, userID string) (MeResult, error)
}
