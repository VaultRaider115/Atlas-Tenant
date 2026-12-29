package postgres

import (
	"context"
	"time"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/entities"
	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ outbound.OrganizationRepository = (*OrganizationRepository)(nil)

type OrganizationRepository struct {
	pool *pgxpool.Pool
}

func NewOrganizationRepository(pool *pgxpool.Pool) *OrganizationRepository {
	return &OrganizationRepository{pool: pool}
}

func (r *OrganizationRepository) FindByID(ctx context.Context, id string) (entities.Organization, error) {
	var (
		organizationID string
		name           string
		status         bool
		createdAt      time.Time
		updatedAt      time.Time
	)
	err := querierFromContext(ctx, r.pool).QueryRow(ctx, `
		SELECT id, name, status, created_at, COALESCE(updated_at, created_at)
		FROM organization
		WHERE id = $1`,
		id,
	).Scan(&organizationID, &name, &status, &createdAt, &updatedAt)
	if err != nil {
		return entities.Organization{}, mapNotFound(err, domainerrors.ErrOrganizationNotFound)
	}

	parsedID, err := valueobjects.ParseID(organizationID)
	if err != nil {
		return entities.Organization{}, err
	}
	return entities.ReconstructOrganization(parsedID, name, status, createdAt, updatedAt), nil
}

func (r *OrganizationRepository) ListByUser(ctx context.Context, userID string) ([]entities.Organization, error) {
	rows, err := querierFromContext(ctx, r.pool).Query(ctx, `
		SELECT o.id, o.name, o.status, o.created_at, COALESCE(o.updated_at, o.created_at)
		FROM organization o
		INNER JOIN membership m ON m.organization_id = o.id
		WHERE m.user_id = $1
		  AND m.status
		ORDER BY o.created_at ASC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanOrganizations(rows)
}

func (r *OrganizationRepository) ListAll(ctx context.Context) ([]entities.Organization, error) {
	rows, err := querierFromContext(ctx, r.pool).Query(ctx, `
		SELECT id, name, status, created_at, COALESCE(updated_at, created_at)
		FROM organization
		ORDER BY created_at ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanOrganizations(rows)
}

type organizationRows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

func scanOrganizations(rows organizationRows) ([]entities.Organization, error) {
	organizations := make([]entities.Organization, 0)
	for rows.Next() {
		var (
			organizationID string
			name           string
			status         bool
			createdAt      time.Time
			updatedAt      time.Time
		)
		if err := rows.Scan(&organizationID, &name, &status, &createdAt, &updatedAt); err != nil {
			return nil, err
		}

		parsedID, err := valueobjects.ParseID(organizationID)
		if err != nil {
			return nil, err
		}
		organizations = append(organizations, entities.ReconstructOrganization(parsedID, name, status, createdAt, updatedAt))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return organizations, nil
}
