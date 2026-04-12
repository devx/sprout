package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/opencenter/openCenter-sprout/internal/app/api"
	"github.com/opencenter/openCenter-sprout/internal/app/controlplane"
	platformauth "github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/config"
	"github.com/opencenter/openCenter-sprout/internal/platform/identity"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/observability"
	"github.com/opencenter/openCenter-sprout/internal/platform/outbox"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
	"github.com/opencenter/openCenter-sprout/internal/platform/transport"
)

func main() {
	ctx := context.Background()
	cfg := config.Load()
	logger := observability.NewLogger(cfg.LogLevel)
	slog.SetDefault(logger)

	repo, err := store.OpenPostgres(ctx, cfg.PostgresURL)
	if err != nil {
		fatal(logger, "open postgres", err)
	}
	defer repo.Close()

	if cfg.PostgresAutoMigrate {
		if err := store.ApplyMigrations(ctx, repo.Pool()); err != nil {
			fatal(logger, "apply migrations", err)
		}
	}

	bus, err := messaging.NewNATS(cfg.NATSURL)
	if err != nil {
		fatal(logger, "connect nats", err)
	}
	defer bus.Close()

	verifier, err := platformauth.NewOIDCVerifier(ctx, cfg.OIDCIssuerURL, cfg.OIDCAudience)
	if err != nil {
		fatal(logger, "build oidc verifier", err)
	}

	roleMappings := map[string]platformauth.Role{}
	for group, role := range cfg.GroupRoleMapping {
		switch role {
		case "admin":
			roleMappings[group] = platformauth.RoleAdmin
		case "operator":
			roleMappings[group] = platformauth.RoleOperator
		default:
			roleMappings[group] = platformauth.RoleViewer
		}
	}

	service := controlplane.NewService(repo, controlplane.Config{RoleMappings: roleMappings})
	if err := service.Subscribe(bus); err != nil {
		fatal(logger, "subscribe bus handlers", err)
	}

	dispatcher := outbox.NewDispatcher(repo, bus)
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			if err := dispatcher.FlushOnce(context.Background()); err != nil {
				logger.Error("outbox flush failed", "error", err)
			}
		}
	}()

	handler := api.NewServer(service, api.Config{
		Verifier:          verifier,
		RegistrationToken: cfg.AgentRegistrationToken,
	})
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: handler}
	if cfg.TLSEnabled {
		tlsConfig, err := transport.LoadServerTLSConfig(transport.TLSFiles{
			CAFile:             cfg.TLSCAFile,
			CertFile:           cfg.TLSCertFile,
			KeyFile:            cfg.TLSKeyFile,
			RequireClientCerts: cfg.TLSCAFile != "",
		})
		if err != nil {
			fatal(logger, "load tls config", err)
		}
		server.TLSConfig = tlsConfig
		logger.Info("sprout-api listening", "addr", cfg.HTTPAddr, "mtls", true, "spiffe_id", identity.SPIFFEID(cfg.WorkloadTrustDomain, "control-plane", "service", "api"))
		if err := server.ListenAndServeTLS("", ""); err != nil {
			fatal(logger, "serve https", err)
		}
		return
	}
	logger.Info("sprout-api listening", "addr", cfg.HTTPAddr, "mtls", false)
	if err := server.ListenAndServe(); err != nil {
		fatal(logger, "serve http", err)
	}
}

func fatal(logger *slog.Logger, message string, err error) {
	logger.Error(message, "error", err)
	os.Exit(1)
}
