package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/opencenter/openCenter-sprout/internal/app/siteagent"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/site"
	"github.com/opencenter/openCenter-sprout/internal/modules/bmc"
	"github.com/opencenter/openCenter-sprout/internal/platform/config"
	"github.com/opencenter/openCenter-sprout/internal/platform/identity"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/observability"
	"github.com/opencenter/openCenter-sprout/internal/platform/secrets"
	"github.com/opencenter/openCenter-sprout/internal/platform/transport"
)

func main() {
	ctx := context.Background()
	cfg := config.Load()
	logger := observability.NewLogger(cfg.LogLevel)
	slog.SetDefault(logger)

	apiURL := getenv("SPROUT_API_URL", "http://localhost:8080")
	siteID := os.Getenv("SPROUT_SITE_ID")
	agentName := getenv("SPROUT_AGENT_NAME", "sprout-agent")
	agentVersion := getenv("SPROUT_AGENT_VERSION", "0.1.0")
	if siteID == "" {
		fatal(logger, "site agent configuration invalid", fmt.Errorf("SPROUT_SITE_ID is required"))
	}

	bus, err := messaging.NewNATS(cfg.NATSURL)
	if err != nil {
		fatal(logger, "connect nats", err)
	}
	defer bus.Close()

	httpClient := http.DefaultClient
	if cfg.TLSEnabled {
		secureClient, err := transport.NewHTTPClient(transport.TLSFiles{
			CAFile:   cfg.TLSCAFile,
			CertFile: cfg.TLSCertFile,
			KeyFile:  cfg.TLSKeyFile,
		})
		if err != nil {
			fatal(logger, "create tls http client", err)
		}
		httpClient = secureClient
	}

	secretResolver := secrets.NewCompositeResolver(cfg.SecretEnvPrefix, cfg.VaultAddress, cfg.VaultToken, httpClient)
	credentialResolver := secretCredentialResolver{resolver: secretResolver}

	agentRecord, err := registerAgent(ctx, httpClient, apiURL, cfg.AgentRegistrationToken, siteID, agentName, agentVersion)
	if err != nil {
		fatal(logger, "register site agent", err)
	}

	agent := siteagent.New(siteagent.AgentConfig{
		AgentID:      agentRecord.ID,
		AgentName:    agentRecord.AgentName,
		SiteID:       agentRecord.SiteID,
		SiteSlug:     agentRecord.SiteSlug,
		Subject:      agentRecord.Subject,
		HTTPAddr:     cfg.AgentHTTPAddr,
		Registration: cfg.AgentRegistrationToken,
	}, bus, siteagent.Handlers{
		PowerCycler: envBMCExecutor{resolver: credentialResolver, httpClient: httpClient},
		BMCExecutor: envBMCExecutor{resolver: credentialResolver, httpClient: httpClient},
		TaskRunner:  execTaskRunner{},
		NetbootURL:  cfg.BootBaseURL,
		MetadataURL: cfg.MetadataBaseURL,
		HTTPClient:  httpClient,
	})
	if err := agent.Start(ctx); err != nil {
		fatal(logger, "start site agent", err)
	}

	go func() {
		server := &http.Server{Addr: cfg.AgentHTTPAddr, Handler: agent.Handler()}
		if cfg.TLSEnabled {
			tlsConfig, err := transport.LoadServerTLSConfig(transport.TLSFiles{
				CAFile:             cfg.TLSCAFile,
				CertFile:           cfg.TLSCertFile,
				KeyFile:            cfg.TLSKeyFile,
				RequireClientCerts: cfg.TLSCAFile != "",
			})
			if err != nil {
				logger.Error("agent tls setup failed", "error", err)
				return
			}
			server.TLSConfig = tlsConfig
			logger.Info("sprout-site-agent listening", "addr", cfg.AgentHTTPAddr, "mtls", true, "spiffe_id", identity.SPIFFEID(cfg.WorkloadTrustDomain, siteID, "agent", agentRecord.ID))
			if err := server.ListenAndServeTLS("", ""); err != nil {
				logger.Error("agent https server stopped", "error", err)
			}
			return
		}
		logger.Info("sprout-site-agent listening", "addr", cfg.AgentHTTPAddr, "mtls", false)
		if err := server.ListenAndServe(); err != nil {
			logger.Error("agent http server stopped", "error", err)
		}
	}()

	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if err := agent.PublishHeartbeat(context.Background()); err != nil {
				logger.Error("heartbeat failed", "error", err)
			}
		}
	}()

	logger.Info("sprout-site-agent subscribed", "subject", agentRecord.Subject, "agent_id", agentRecord.ID, "site_id", siteID)
	select {}
}

func fatal(logger *slog.Logger, message string, err error) {
	logger.Error(message, "error", err)
	os.Exit(1)
}

func registerAgent(ctx context.Context, client *http.Client, apiURL, registrationToken, siteID, agentName, version string) (site.Agent, error) {
	payload, err := json.Marshal(map[string]any{
		"siteId":       siteID,
		"agentName":    agentName,
		"version":      version,
		"capabilities": []string{"commission", "provision", "image", "power-on", "power-off", "power-cycle", "boot-source", "release", "reboot", "maintenance-enter", "maintenance-exit", "remote-task", "artifact-sync"},
	})
	if err != nil {
		return site.Agent{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL+"/v1/agents/registrations", bytes.NewReader(payload))
	if err != nil {
		return site.Agent{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Sprout-Registration-Token", registrationToken)

	resp, err := client.Do(req)
	if err != nil {
		return site.Agent{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return site.Agent{}, fmt.Errorf("agent registration failed with %s", resp.Status)
	}

	var item site.Agent
	if err := json.NewDecoder(resp.Body).Decode(&item); err != nil {
		return site.Agent{}, err
	}
	return item, nil
}

type envBMCExecutor struct {
	resolver   bmc.CredentialResolver
	httpClient *http.Client
}

func (e envBMCExecutor) PowerOn(ctx context.Context, endpoint machine.BMC) error {
	return e.executorFor(endpoint).PowerOn(ctx, toEndpoint(endpoint))
}

func (e envBMCExecutor) PowerOff(ctx context.Context, endpoint machine.BMC) error {
	return e.executorFor(endpoint).PowerOff(ctx, toEndpoint(endpoint))
}

func (e envBMCExecutor) PowerCycle(ctx context.Context, endpoint machine.BMC) error {
	return e.executorFor(endpoint).PowerCycle(ctx, toEndpoint(endpoint))
}

func (e envBMCExecutor) SetBootSource(ctx context.Context, endpoint machine.BMC, source machine.BootSource) error {
	return e.executorFor(endpoint).SetBootSource(ctx, toEndpoint(endpoint), source)
}

func (e envBMCExecutor) AttachVirtualMedia(ctx context.Context, endpoint machine.BMC, mediaURL string) error {
	return e.executorFor(endpoint).AttachVirtualMedia(ctx, toEndpoint(endpoint), mediaURL)
}

func (e envBMCExecutor) executorFor(endpoint machine.BMC) bmc.Executor {
	switch strings.ToLower(endpoint.Protocol) {
	case "ipmi":
		return bmc.NewIPMIClient(e.resolver, execCommandRunner{})
	default:
		return bmc.NewRedfishClient(e.resolver, e.httpClient)
	}
}

func toEndpoint(endpoint machine.BMC) bmc.Endpoint {
	return bmc.Endpoint{
		Address:        endpoint.Address,
		SystemID:       endpoint.SystemID,
		ManagerID:      endpoint.ManagerID,
		VirtualMediaID: endpoint.VirtualMediaID,
		CredentialRef:  endpoint.CredentialRef,
	}
}

type execCommandRunner struct{}

func (execCommandRunner) Run(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

type execTaskRunner struct{}

func (execTaskRunner) Run(ctx context.Context, command string) (string, error) {
	args := strings.Fields(command)
	if len(args) == 0 {
		return "", fmt.Errorf("task command is required")
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

type secretCredentialResolver struct {
	resolver secrets.Resolver
}

func (r secretCredentialResolver) Resolve(ctx context.Context, ref string) (bmc.Credentials, error) {
	secret, err := r.resolver.Resolve(ctx, ref)
	if err != nil {
		return bmc.Credentials{}, err
	}
	return bmc.Credentials{
		Username: secret["username"],
		Password: secret["password"],
	}, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
