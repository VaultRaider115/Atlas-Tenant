package handlers

import (
	"net/http"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/inbound/http/dto"
)

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var request dto.LoginRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	command, err := request.Parse()
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	result, err := h.login.Login(r.Context(), command)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"token": result.Token,
		"user": map[string]string{
			"id":          result.UserID,
			"first_name":  result.FirstName,
			"last_name":   result.LastName,
			"status":      result.Status,
			"global_role": result.GlobalRole,
		},
	})
}
