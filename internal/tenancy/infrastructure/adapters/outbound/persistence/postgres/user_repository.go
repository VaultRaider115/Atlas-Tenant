package postgres

import (
	"context"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ outbound.UserRepository = (*UserRepository)(nil)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) UserRepository {
	return UserRepository{
		pool,
	}
}

func (u *UserRepository) FindByHMAC(ctx context.Context, emailHmac string) (outbound.UserCredentials, error) {
	row := u.pool.QueryRow(ctx, `SELECT id, email_ciphertext, first_name, last_name, password_hash, status 
		FROM users 
		WHERE email_hmac = $1`,
		emailHmac,
	)

	var record outbound.UserCredentials

	err := row.Scan(
		&record.ID,
		&record.Email,
		&record.FirstName,
		&record.LastName,
		&record.Password,
		&record.Status,
	)
	if err != nil {
		return outbound.UserCredentials{}, err
	}

	return record, nil
}
