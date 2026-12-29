package outbound

import "time"

type TokenClaims struct {
	UserID     string
	GlobalRole string
	ExpiresAt  time.Time
}

type TokenService interface {
	Generate(userID, globalRole string) (string, error)
	Verify(token string) (TokenClaims, error)
}
