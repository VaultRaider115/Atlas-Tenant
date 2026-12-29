package valueobjects

import (
	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
	"github.com/google/uuid"
)

type ID struct {
	value uuid.UUID
}

func NewID(id uuid.UUID) (ID, error) {
	if id != uuid.Nil {
		return ID{
			value: id,
		}, nil
	}

	return ID{}, domainerrors.ErrInvalidID
}

func ParseID(raw string) (ID, error) {
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return ID{}, domainerrors.ErrInvalidID
	}
	return NewID(parsed)
}

func (i ID) GetID() uuid.UUID {
	return i.value
}

func (i ID) String() string {
	return i.value.String()
}
