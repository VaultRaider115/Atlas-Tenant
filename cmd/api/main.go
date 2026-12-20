package main

import (
	"log/slog"
	"net/http"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/inbound/http/routes"
	aes "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/outbound/cryptography"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load application configuration", "Error", err)
		panic(err)
	}

	aesCipher, err := aes.NewAES(cfg.AESKey)
	if err != nil {
		slog.Error("Failed to start cipher aes", "Error", err)
		panic(err)
	}

	mux := routes.Router()
	slog.Info("Starting Atlas-Tenant server", "address", ":8080")

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	err = server.ListenAndServe()
	if err != nil {
		slog.Error("HTTP starting server error", "Error", err)
		panic(err)
	}
}
