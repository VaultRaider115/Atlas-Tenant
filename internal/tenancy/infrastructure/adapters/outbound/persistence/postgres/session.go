package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type txKey struct{}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func querierFromContext(ctx context.Context, pool *pgxpool.Pool) querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return pool
}

type SessionManager struct {
	pool *pgxpool.Pool
}

func NewSessionManager(pool *pgxpool.Pool) *SessionManager {
	return &SessionManager{pool: pool}
}

func (s *SessionManager) Run(ctx context.Context, userID string, isSuperAdmin bool, organizationID string, fn func(context.Context) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	superAdminValue := "false"
	if isSuperAdmin {
		superAdminValue = "true"
	}
	if _, err := tx.Exec(ctx,
		`SELECT set_config('app.current_user_id', $1, true), set_config('app.current_organization_id', $2, true), set_config('app.is_superadmin', $3, true)`,
		userID, organizationID, superAdminValue,
	); err != nil {
		return err
	}

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
