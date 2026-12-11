package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("SPROUT_HTTP_ADDR", "")
	t.Setenv("SPROUT_AGENT_HTTP_ADDR", "")
	t.Setenv("SPROUT_POSTGRES_URL", "")
	t.Setenv("SPROUT_NATS_URL", "")
	t.Setenv("SPROUT_OIDC_ISSUER_URL", "")
	t.Setenv("SPROUT_OIDC_AUDIENCE", "")
	t.Setenv("SPROUT_AGENT_REGISTRATION_TOKEN", "")

	cfg := Load()

	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("expected default http addr :8080, got %q", cfg.HTTPAddr)
	}
	if cfg.AgentHTTPAddr != ":8081" {
		t.Fatalf("expected default agent http addr :8081, got %q", cfg.AgentHTTPAddr)
	}
	if cfg.PostgresURL != "postgres://sprout:sprout@localhost:5432/sprout?sslmode=disable" {
		t.Fatalf("unexpected postgres url %q", cfg.PostgresURL)
	}
	if cfg.NATSURL != "nats://localhost:4222" {
		t.Fatalf("unexpected nats url %q", cfg.NATSURL)
	}
	if cfg.OIDCIssuerURL != "http://localhost:8082/realms/sprout" {
		t.Fatalf("unexpected issuer url %q", cfg.OIDCIssuerURL)
	}
	if cfg.OIDCAudience != "sprout-api" {
		t.Fatalf("unexpected audience %q", cfg.OIDCAudience)
	}
	if cfg.AgentRegistrationToken != "sprout-registration-token" {
		t.Fatalf("unexpected registration token %q", cfg.AgentRegistrationToken)
	}
	if cfg.NetworkProvider != "builtin" || cfg.IPAMProvider != "builtin" || cfg.DHCPProvider != "builtin" || cfg.DNSProvider != "builtin" || cfg.HWTestProvider != "builtin" || cfg.AllocationProvider != "builtin" {
		t.Fatalf("expected builtin defaults for providers, got %#v", cfg)
	}
	if cfg.ProvisioningDomain != "provisioning.sprout.local" {
		t.Fatalf("unexpected provisioning domain %q", cfg.ProvisioningDomain)
	}
}

func TestLoadStripsMatchingOuterQuotes(t *testing.T) {
	t.Setenv("SPROUT_DNS_PROVIDER", `"builtin"`)
	t.Setenv("SPROUT_DHCP_PROVIDER", `"builtin"`)

	cfg := Load()

	if cfg.DNSProvider != "builtin" || cfg.DHCPProvider != "builtin" {
		t.Fatalf("expected outer quotes stripped, got dns=%q dhcp=%q", cfg.DNSProvider, cfg.DHCPProvider)
	}
}
