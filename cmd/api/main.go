package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/usecases"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/inbound/http/handlers"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/inbound/http/routes"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/outbound/cryptography"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/adapters/outbound/persistence/postgres"
	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/infrastructure/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load application configuration", "Error", err)
		panic(err)
	}

	aesCypher, err := cryptography.NewAES(cfg.AESKey)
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

	hmacAdapter := cryptography.NewHMAC(cfg.HMACKey)
	passwordHasher := cryptography.NewArgon2id(1, 64*1024, 4, 32)
	tokenService := cryptography.NewJWT(cfg.JWTKey, 24*time.Hour)

	userRepository := postgres.NewUserRepository(pool)
	organizationRepository := postgres.NewOrganizationRepository(pool)
	membershipRepository := postgres.NewMembershipRepository(pool)
	roleRepository := postgres.NewRoleRepository(pool)

	loginUseCase := usecases.NewLoginUseCase(hmacAdapter, userRepository, passwordHasher, tokenService)
	meUseCase := usecases.NewMeUseCase(userRepository, aesCypher)
	organizationUseCase := usecases.NewOrganizationUseCase(organizationRepository)

	handler := handlers.NewHandler(loginUseCase, meUseCase, organizationUseCase)

	sessionManager := postgres.NewSessionManager(pool)

	mux := routes.Router(handler, tokenService, sessionManager, organizationRepository, membershipRepository, roleRepository)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("Starting Atlas-Tenant server", "address", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	shutdownSignal, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErrors:
		slog.Error("HTTP server error", "Error", err)
		return
	case <-shutdownSignal.Done():
		slog.Info("Shutting down Atlas-Tenant server")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("HTTP server shutdown error", "Error", err)
		os.Exit(1)
	}
}
