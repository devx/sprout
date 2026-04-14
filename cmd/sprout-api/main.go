package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/opencenter/openCenter-sprout/internal/app/api"
	"github.com/opencenter/openCenter-sprout/internal/app/controlplane"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
	platformauth "github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/config"
	"github.com/opencenter/openCenter-sprout/internal/platform/identity"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/observability"
	"github.com/opencenter/openCenter-sprout/internal/platform/outbox"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
	"github.com/opencenter/openCenter-sprout/internal/platform/transport"
	allocationprovider "github.com/opencenter/openCenter-sprout/internal/providers/allocation"
	dnsprovider "github.com/opencenter/openCenter-sprout/internal/providers/dns"
	providerhealth "github.com/opencenter/openCenter-sprout/internal/providers/health"
	ipamprovider "github.com/opencenter/openCenter-sprout/internal/providers/ipam"
	networkprovider "github.com/opencenter/openCenter-sprout/internal/providers/network"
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

	providers, reports, err := buildProviders(cfg, repo, http.DefaultClient)
	if err != nil {
		fatal(logger, "build infrastructure providers", err)
	}

	service := controlplane.NewService(repo, controlplane.Config{
		RoleMappings:       roleMappings,
		Allocation:         providers.Allocation,
		DNS:                providers.DNS,
		Network:            providers.Network,
		IPAM:               providers.IPAM,
		ProvisioningDomain: cfg.ProvisioningDomain,
	})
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
		ProviderHealth:    reports,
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

type providerStore interface {
	networkprovider.Provider
	ListMachines(ctx context.Context, siteID string) ([]machine.Machine, error)
	CreateIPAllocation(ctx context.Context, item corenetwork.IPAllocation) error
	UpdateIPAllocation(ctx context.Context, item corenetwork.IPAllocation) error
	FindActiveIPAllocation(ctx context.Context, networkID, machineID string) (corenetwork.IPAllocation, error)
	ListIPAllocations(ctx context.Context, networkID, machineID string) ([]corenetwork.IPAllocation, error)
}

type providers struct {
	Allocation allocationprovider.Provider
	DNS        dnsprovider.Provider
	Network    networkprovider.Provider
	IPAM       ipamprovider.Provider
}

func buildProviders(cfg config.Config, repo providerStore, client *http.Client) (providers, []providerhealth.Report, error) {
	result := providers{}
	reports := make([]providerhealth.Report, 0, 4)
	switch cfg.NetworkProvider {
	case "", "builtin":
		result.Network = networkprovider.NewBuiltin(repo)
		reports = append(reports, providerhealth.Report{Name: "network", Mode: "builtin", Status: providerhealth.StatusHealthy})
	case "external":
		if cfg.NetworkExternalURL == "" {
			return providers{}, nil, fmt.Errorf("SPROUT_NETWORK_EXTERNAL_URL is required when SPROUT_NETWORK_PROVIDER=external")
		}
		result.Network = networkprovider.NewExternal(cfg.NetworkExternalURL, cfg.NetworkExternalToken, client)
		reports = append(reports, providerhealth.Report{Name: "network", Mode: "external", Status: providerhealth.StatusHealthy})
	default:
		return providers{}, nil, fmt.Errorf("unknown network provider: %s", cfg.NetworkProvider)
	}
	switch cfg.IPAMProvider {
	case "", "builtin":
		result.IPAM = ipamprovider.NewBuiltin(repo)
		reports = append(reports, providerhealth.Report{Name: "ipam", Mode: "builtin", Status: providerhealth.StatusHealthy})
	case "external":
		if cfg.IPAMExternalURL == "" {
			return providers{}, nil, fmt.Errorf("SPROUT_IPAM_EXTERNAL_URL is required when SPROUT_IPAM_PROVIDER=external")
		}
		result.IPAM = ipamprovider.NewExternal(cfg.IPAMExternalURL, cfg.IPAMExternalToken, client)
		reports = append(reports, providerhealth.Report{Name: "ipam", Mode: "external", Status: providerhealth.StatusHealthy})
	default:
		return providers{}, nil, fmt.Errorf("unknown ipam provider: %s", cfg.IPAMProvider)
	}
	switch cfg.AllocationProvider {
	case "", "builtin":
		result.Allocation = allocationprovider.NewBuiltin(repo)
		reports = append(reports, providerhealth.Report{Name: "allocation", Mode: "builtin", Status: providerhealth.StatusHealthy})
	case "external":
		if cfg.AllocationExternalURL == "" {
			return providers{}, nil, fmt.Errorf("SPROUT_ALLOCATION_EXTERNAL_URL is required when SPROUT_ALLOCATION_PROVIDER=external")
		}
		result.Allocation = allocationprovider.NewExternal(cfg.AllocationExternalURL, cfg.AllocationExternalToken, client)
		reports = append(reports, providerhealth.Report{Name: "allocation", Mode: "external", Status: providerhealth.StatusHealthy})
	default:
		return providers{}, nil, fmt.Errorf("unknown allocation provider: %s", cfg.AllocationProvider)
	}
	switch cfg.DNSProvider {
	case "", "builtin":
		reports = append(reports, providerhealth.Report{Name: "dns", Mode: "builtin", Status: providerhealth.StatusHealthy, Message: "builtin DNS is served by the site agent"})
	case "external":
		if cfg.DNSExternalURL == "" {
			return providers{}, nil, fmt.Errorf("SPROUT_DNS_EXTERNAL_URL is required when SPROUT_DNS_PROVIDER=external")
		}
		result.DNS = dnsprovider.NewExternal(cfg.DNSExternalURL, cfg.DNSExternalToken, client)
		reports = append(reports, providerhealth.Report{Name: "dns", Mode: "external", Status: providerhealth.StatusHealthy})
	default:
		return providers{}, nil, fmt.Errorf("unknown dns provider: %s", cfg.DNSProvider)
	}
	return result, reports, nil
}
