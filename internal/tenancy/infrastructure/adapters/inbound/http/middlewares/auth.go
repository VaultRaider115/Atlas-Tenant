package middlewares

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

type contextKey string

const (
	userIDKey     contextKey = "user_id"
	globalRoleKey contextKey = "global_role"
)

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func RequireAuth(tokens outbound.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			parts := strings.Fields(r.Header.Get("Authorization"))
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				writeJSONError(w, http.StatusUnauthorized, "missing or invalid authorization header")
				return
			}

			claims, err := tokens.Verify(parts[1])
			if err != nil {
				writeJSONError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
			ctx = context.WithValue(ctx, globalRoleKey, claims.GlobalRole)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(userIDKey).(string)
	return value, ok && value != ""
}

func GlobalRoleFromContext(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(globalRoleKey).(string)
	return value, ok && value != ""
}

func IsSuperAdminFromContext(ctx context.Context) bool {
	role, ok := GlobalRoleFromContext(ctx)
	return ok && valueobjects.IsSuperAdminRole(role)
}
