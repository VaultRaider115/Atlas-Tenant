package routes

import (
	"net/http"

	health "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/inbound/http/handlers"
)

func Router() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health.Health)
	return mux
}
