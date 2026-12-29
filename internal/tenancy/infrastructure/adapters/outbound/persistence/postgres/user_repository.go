package postgres

import (
	"context"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ outbound.UserRepository = (*UserRepository)(nil)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (u *UserRepository) FindByHMAC(ctx context.Context, emailHmac string) (outbound.UserCredentials, error) {
	row := querierFromContext(ctx, u.pool).QueryRow(ctx, `
		SELECT u.id, u.email_ciphertext, u.first_name, u.last_name, u.password_hash,
		       u.status, COALESCE(u.global_role_id::text, ''), COALESCE(gr.name, '')
		FROM users u
		LEFT JOIN global_roles gr ON gr.id = u.global_role_id
		WHERE u.email_hmac = $1`,
		emailHmac,
	)

	record, err := scanUser(row)
	if err != nil {
		return outbound.UserCredentials{}, mapNotFound(err, domainerrors.ErrUserNotFound)
	}
	return record, nil
}

func (u *UserRepository) FindByID(ctx context.Context, id string) (outbound.UserCredentials, error) {
	row := querierFromContext(ctx, u.pool).QueryRow(ctx, `
		SELECT u.id, u.email_ciphertext, u.first_name, u.last_name, u.password_hash,
		       u.status, COALESCE(u.global_role_id::text, ''), COALESCE(gr.name, '')
		FROM users u
		LEFT JOIN global_roles gr ON gr.id = u.global_role_id
		WHERE u.id = $1`,
		id,
	)

	record, err := scanUser(row)
	if err != nil {
		return outbound.UserCredentials{}, mapNotFound(err, domainerrors.ErrUserNotFound)
	}
	return record, nil
}

type userScanner interface {
	Scan(dest ...any) error
}

func scanUser(row userScanner) (outbound.UserCredentials, error) {
	var record outbound.UserCredentials
	err := row.Scan(
		&record.ID,
		&record.Email,
		&record.FirstName,
		&record.LastName,
		&record.Password,
		&record.Status,
		&record.GlobalRoleID,
		&record.GlobalRole,
	)
	if err != nil {
		return outbound.UserCredentials{}, err
	}
	return record, nil
}
