package config

import (
	"os"
	"strings"
)

type Config struct {
	Env                     string
	LogLevel                string
	HTTPAddr                string
	AgentHTTPAddr           string
	ArtifactDir             string
	PostgresURL             string
	PostgresAutoMigrate     bool
	NATSURL                 string
	OIDCIssuerURL           string
	OIDCAudience            string
	ArtifactBaseURL         string
	BootBaseURL             string
	MetadataBaseURL         string
	AgentRegistrationToken  string
	AgentDefaultSubject     string
	WorkloadTrustDomain     string
	TLSEnabled              bool
	TLSCAFile               string
	TLSCertFile             string
	TLSKeyFile              string
	VaultAddress            string
	VaultToken              string
	SecretEnvPrefix         string
	GroupRoleMapping        map[string]string
	NetworkProvider         string
	NetworkExternalURL      string
	NetworkExternalToken    string
	IPAMProvider            string
	IPAMExternalURL         string
	IPAMExternalToken       string
	DHCPProvider            string
	DHCPExternalURL         string
	DHCPExternalToken       string
	DNSProvider             string
	DNSExternalURL          string
	DNSExternalToken        string
	HWTestProvider          string
	HWTestExternalURL       string
	HWTestExternalToken     string
	AllocationProvider      string
	AllocationExternalURL   string
	AllocationExternalToken string
	DHCPBindInterface       string
	DHCPBindAddr            string
	DNSBindAddr             string
	ProvisioningDomain      string
}

func Load() Config {
	return Config{
		Env:                     env("SPROUT_ENV", "development"),
		LogLevel:                env("SPROUT_LOG_LEVEL", "info"),
		HTTPAddr:                env("SPROUT_HTTP_ADDR", ":8080"),
		AgentHTTPAddr:           env("SPROUT_AGENT_HTTP_ADDR", ":8081"),
		ArtifactDir:             env("SPROUT_ARTIFACT_DIR", ""),
		PostgresURL:             env("SPROUT_POSTGRES_URL", "postgres://sprout:sprout@localhost:5432/sprout?sslmode=disable"),
		PostgresAutoMigrate:     env("SPROUT_POSTGRES_AUTO_MIGRATE", "true") == "true",
		NATSURL:                 env("SPROUT_NATS_URL", "nats://localhost:4222"),
		OIDCIssuerURL:           env("SPROUT_OIDC_ISSUER_URL", "http://localhost:8082/realms/sprout"),
		OIDCAudience:            env("SPROUT_OIDC_AUDIENCE", "sprout-api"),
		ArtifactBaseURL:         env("SPROUT_ARTIFACT_BASE_URL", "http://localhost:8081/artifacts"),
		BootBaseURL:             env("SPROUT_BOOT_BASE_URL", "http://localhost:8081"),
		MetadataBaseURL:         env("SPROUT_METADATA_BASE_URL", "http://localhost:8081"),
		AgentRegistrationToken:  env("SPROUT_AGENT_REGISTRATION_TOKEN", "sprout-registration-token"),
		AgentDefaultSubject:     env("SPROUT_AGENT_DEFAULT_SUBJECT", "sites.default"),
		WorkloadTrustDomain:     env("SPROUT_WORKLOAD_TRUST_DOMAIN", "sprout.local"),
		TLSEnabled:              env("SPROUT_TLS_ENABLED", "false") == "true",
		TLSCAFile:               env("SPROUT_TLS_CA_FILE", ""),
		TLSCertFile:             env("SPROUT_TLS_CERT_FILE", ""),
		TLSKeyFile:              env("SPROUT_TLS_KEY_FILE", ""),
		VaultAddress:            env("SPROUT_VAULT_ADDRESS", ""),
		VaultToken:              env("SPROUT_VAULT_TOKEN", ""),
		SecretEnvPrefix:         env("SPROUT_SECRET_ENV_PREFIX", "SPROUT_SECRET_DEV_"),
		GroupRoleMapping:        parseGroupRoleMapping(env("SPROUT_OIDC_GROUP_ROLE_MAPPING", "sprout-viewers=viewer,sprout-operators=operator,sprout-admins=admin")),
		NetworkProvider:         env("SPROUT_NETWORK_PROVIDER", "builtin"),
		NetworkExternalURL:      env("SPROUT_NETWORK_EXTERNAL_URL", ""),
		NetworkExternalToken:    env("SPROUT_NETWORK_EXTERNAL_TOKEN", ""),
		IPAMProvider:            env("SPROUT_IPAM_PROVIDER", "builtin"),
		IPAMExternalURL:         env("SPROUT_IPAM_EXTERNAL_URL", ""),
		IPAMExternalToken:       env("SPROUT_IPAM_EXTERNAL_TOKEN", ""),
		DHCPProvider:            env("SPROUT_DHCP_PROVIDER", "builtin"),
		DHCPExternalURL:         env("SPROUT_DHCP_EXTERNAL_URL", ""),
		DHCPExternalToken:       env("SPROUT_DHCP_EXTERNAL_TOKEN", ""),
		DNSProvider:             env("SPROUT_DNS_PROVIDER", "builtin"),
		DNSExternalURL:          env("SPROUT_DNS_EXTERNAL_URL", ""),
		DNSExternalToken:        env("SPROUT_DNS_EXTERNAL_TOKEN", ""),
		HWTestProvider:          env("SPROUT_HWTEST_PROVIDER", "builtin"),
		HWTestExternalURL:       env("SPROUT_HWTEST_EXTERNAL_URL", ""),
		HWTestExternalToken:     env("SPROUT_HWTEST_EXTERNAL_TOKEN", ""),
		AllocationProvider:      env("SPROUT_ALLOCATION_PROVIDER", "builtin"),
		AllocationExternalURL:   env("SPROUT_ALLOCATION_EXTERNAL_URL", ""),
		AllocationExternalToken: env("SPROUT_ALLOCATION_EXTERNAL_TOKEN", ""),
		DHCPBindInterface:       env("SPROUT_DHCP_BIND_INTERFACE", ""),
		DHCPBindAddr:            env("SPROUT_DHCP_BIND_ADDR", ""),
		DNSBindAddr:             env("SPROUT_DNS_BIND_ADDR", ""),
		ProvisioningDomain:      env("SPROUT_PROVISIONING_DOMAIN", "provisioning.sprout.local"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
			value = value[1 : len(value)-1]
		}
		if value != "" {
			return value
		}
	}
	return fallback
}

func parseGroupRoleMapping(raw string) map[string]string {
	values := map[string]string{}
	for _, item := range strings.Split(raw, ",") {
		if item == "" {
			continue
		}
		parts := strings.SplitN(item, "=", 2)
		if len(parts) != 2 {
			continue
		}
		values[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}
	return values
}
