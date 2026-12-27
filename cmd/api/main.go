package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/inbound/http/routes"
	aes "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/outbound/cryptography"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/outbound/persistence/postgres"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load application configuration", "Error", err)
		panic(err)
	}

	aesCypher, err := aes.NewAES(cfg.AESKey)
	if err != nil {
		slog.Error("Failed to start cipher aes", "Error", err)
		panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, cfg.URIPostgres)
	if err != nil {
		slog.Error("Failed to connect to postgres", "Error", err)
		panic(err)
	}
	defer pool.Close()
	_ = aesCypher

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
