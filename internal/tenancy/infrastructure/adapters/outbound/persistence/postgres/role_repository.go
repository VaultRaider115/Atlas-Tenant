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

var _ outbound.RoleRepository = (*RoleRepository)(nil)

type RoleRepository struct {
	pool *pgxpool.Pool
}

func NewRoleRepository(pool *pgxpool.Pool) *RoleRepository {
	return &RoleRepository{pool: pool}
}

func (r *RoleRepository) FindByID(ctx context.Context, organizationID, roleID string) (entities.Role, error) {
	var (
		id        string
		orgID     string
		name      string
		createdAt time.Time
		updatedAt time.Time
	)
	err := querierFromContext(ctx, r.pool).QueryRow(ctx, `
		SELECT id, organization_id, name, created_at, COALESCE(updated_at, created_at)
		FROM role
		WHERE id = $1 AND organization_id = $2`,
		roleID,
		organizationID,
	).Scan(&id, &orgID, &name, &createdAt, &updatedAt)
	if err != nil {
		return entities.Role{}, mapNotFound(err, domainerrors.ErrRoleNotFound)
	}

	parsedID, err := valueobjects.ParseID(id)
	if err != nil {
		return entities.Role{}, err
	}
	parsedOrgID, err := valueobjects.ParseID(orgID)
	if err != nil {
		return entities.Role{}, err
	}

	return entities.ReconstructRole(parsedID, parsedOrgID, name, createdAt, updatedAt), nil
}

func (r *RoleRepository) ListPermissionsByRole(ctx context.Context, organizationID, roleID string) ([]entities.Permission, error) {
	rows, err := querierFromContext(ctx, r.pool).Query(ctx, `
		SELECT p.id, p.organization_id, p.name, p.created_at, COALESCE(p.updated_at, p.created_at)
		FROM permission p
		INNER JOIN role_permission rp ON rp.permission_id = p.id
		INNER JOIN role r ON r.id = rp.role_id
		WHERE rp.role_id = $1
		  AND r.organization_id = $2
		  AND p.organization_id = $2
		ORDER BY p.name ASC`,
		roleID,
		organizationID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	permissions := make([]entities.Permission, 0)
	for rows.Next() {
		var (
			id        string
			orgID     string
			name      string
			createdAt time.Time
			updatedAt time.Time
		)
		if err := rows.Scan(&id, &orgID, &name, &createdAt, &updatedAt); err != nil {
			return nil, err
		}

		parsedID, err := valueobjects.ParseID(id)
		if err != nil {
			return nil, err
		}
		parsedOrgID, err := valueobjects.ParseID(orgID)
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, entities.ReconstructPermission(parsedID, parsedOrgID, name, createdAt, updatedAt))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return permissions, nil
}
