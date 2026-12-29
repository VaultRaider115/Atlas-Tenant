package handlers

import (
	"net/http"

	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/inbound/http/middlewares"
)

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.UserIDFromContext(r.Context())
	if !ok {
		writeUseCaseError(w, domainerrors.ErrUnauthorized)
		return
	}

	result, err := h.me.Me(r.Context(), userID)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"id":          result.ID,
		"email":       result.Email,
		"first_name":  result.FirstName,
		"last_name":   result.LastName,
		"status":      result.Status,
		"global_role": result.GlobalRole,
	})
}
