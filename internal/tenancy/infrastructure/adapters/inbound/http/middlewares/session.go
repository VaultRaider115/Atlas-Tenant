package middlewares

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

func RequireSession(sessions outbound.SessionRunner) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromContext(r.Context())
			if !ok {
				writeJSONError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			globalRole, _ := GlobalRoleFromContext(r.Context())
			organizationID := ""
			if rawID := r.PathValue("id"); rawID != "" {
				if parsedID, err := valueobjects.ParseID(rawID); err == nil {
					organizationID = parsedID.String()
				}
			}

			handlerStarted := false
			err := sessions.Run(r.Context(), userID, valueobjects.IsSuperAdminRole(globalRole), organizationID, func(ctx context.Context) error {
				handlerStarted = true
				next.ServeHTTP(w, r.WithContext(ctx))
				return nil
			})
			if err != nil {
				slog.Error("failed to run database session", "error", err)
				if !handlerStarted {
					writeJSONError(w, http.StatusInternalServerError, "internal server error")
				}
			}
		})
	}
}
