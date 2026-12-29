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

var _ outbound.MembershipRepository = (*MembershipRepository)(nil)

type MembershipRepository struct {
	pool *pgxpool.Pool
}

func NewMembershipRepository(pool *pgxpool.Pool) *MembershipRepository {
	return &MembershipRepository{pool: pool}
}

func (r *MembershipRepository) FindByUserAndOrganization(ctx context.Context, userID, organizationID string) (entities.Membership, error) {
	row := querierFromContext(ctx, r.pool).QueryRow(ctx, `
		SELECT id, user_id, organization_id, role_id, status, created_at
		FROM membership
		WHERE user_id = $1 AND organization_id = $2`,
		userID,
		organizationID,
	)

	var (
		id, scannedUserID, scannedOrganizationID, roleID string
		status                                           bool
		createdAt                                        time.Time
	)
	err := row.Scan(&id, &scannedUserID, &scannedOrganizationID, &roleID, &status, &createdAt)
	if err != nil {
		return entities.Membership{}, mapNotFound(err, domainerrors.ErrMembershipNotFound)
	}

	parsedID, err := valueobjects.ParseID(id)
	if err != nil {
		return entities.Membership{}, err
	}
	parsedUserID, err := valueobjects.ParseID(scannedUserID)
	if err != nil {
		return entities.Membership{}, err
	}
	parsedOrganizationID, err := valueobjects.ParseID(scannedOrganizationID)
	if err != nil {
		return entities.Membership{}, err
	}
	parsedRoleID, err := valueobjects.ParseID(roleID)
	if err != nil {
		return entities.Membership{}, err
	}

	return entities.ReconstructMembership(parsedID, parsedUserID, parsedOrganizationID, parsedRoleID, status, createdAt), nil
}
