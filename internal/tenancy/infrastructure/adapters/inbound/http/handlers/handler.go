package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/inbound"
	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
)

const maxRequestBodyBytes = 1 << 20

type Handler struct {
	login         inbound.LoginUseCase
	me            inbound.MeUseCase
	organizations inbound.OrganizationUseCase
}

func NewHandler(
	login inbound.LoginUseCase,
	me inbound.MeUseCase,
	organizations inbound.OrganizationUseCase,
) *Handler {
	return &Handler{
		login:         login,
		me:            me,
		organizations: organizations,
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("failed to encode HTTP response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

func writeUseCaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domainerrors.ErrInvalidID),
		errors.Is(err, domainerrors.ErrInvalidEmail),
		errors.Is(err, domainerrors.ErrInvalidFormat),
		errors.Is(err, domainerrors.ErrInvalidUtf8Password),
		errors.Is(err, domainerrors.ErrTooShortPassword),
		errors.Is(err, domainerrors.ErrTooLongPassword):
		writeError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, domainerrors.ErrInvalidCredentials),
		errors.Is(err, domainerrors.ErrInvalidToken),
		errors.Is(err, domainerrors.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, err.Error())

	case errors.Is(err, domainerrors.ErrUserInactive),
		errors.Is(err, domainerrors.ErrForbidden),
		errors.Is(err, domainerrors.ErrOrganizationInactive):
		writeError(w, http.StatusForbidden, err.Error())

	case errors.Is(err, domainerrors.ErrOrganizationNotFound),
		errors.Is(err, domainerrors.ErrRoleNotFound),
		errors.Is(err, domainerrors.ErrPermissionNotFound),
		errors.Is(err, domainerrors.ErrMembershipNotFound),
		errors.Is(err, domainerrors.ErrUserNotFound):
		writeError(w, http.StatusNotFound, err.Error())

	default:
		slog.Error("unhandled use case error", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
