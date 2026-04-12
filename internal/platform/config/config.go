package config

import (
	"os"
	"strings"
)

type Config struct {
	Env                    string
	LogLevel               string
	HTTPAddr               string
	AgentHTTPAddr          string
	PostgresURL            string
	PostgresAutoMigrate    bool
	NATSURL                string
	OIDCIssuerURL          string
	OIDCAudience           string
	ArtifactBaseURL        string
	BootBaseURL            string
	MetadataBaseURL        string
	AgentRegistrationToken string
	AgentDefaultSubject    string
	WorkloadTrustDomain    string
	TLSEnabled             bool
	TLSCAFile              string
	TLSCertFile            string
	TLSKeyFile             string
	VaultAddress           string
	VaultToken             string
	SecretEnvPrefix        string
	GroupRoleMapping       map[string]string
}

func Load() Config {
	return Config{
		Env:                    env("SPROUT_ENV", "development"),
		LogLevel:               env("SPROUT_LOG_LEVEL", "info"),
		HTTPAddr:               env("SPROUT_HTTP_ADDR", ":8080"),
		AgentHTTPAddr:          env("SPROUT_AGENT_HTTP_ADDR", ":8081"),
		PostgresURL:            env("SPROUT_POSTGRES_URL", "postgres://sprout:sprout@localhost:5432/sprout?sslmode=disable"),
		PostgresAutoMigrate:    env("SPROUT_POSTGRES_AUTO_MIGRATE", "true") == "true",
		NATSURL:                env("SPROUT_NATS_URL", "nats://localhost:4222"),
		OIDCIssuerURL:          env("SPROUT_OIDC_ISSUER_URL", "http://localhost:8082/realms/sprout"),
		OIDCAudience:           env("SPROUT_OIDC_AUDIENCE", "sprout-api"),
		ArtifactBaseURL:        env("SPROUT_ARTIFACT_BASE_URL", "http://localhost:8081/artifacts"),
		BootBaseURL:            env("SPROUT_BOOT_BASE_URL", "http://localhost:8081"),
		MetadataBaseURL:        env("SPROUT_METADATA_BASE_URL", "http://localhost:8081"),
		AgentRegistrationToken: env("SPROUT_AGENT_REGISTRATION_TOKEN", "sprout-registration-token"),
		AgentDefaultSubject:    env("SPROUT_AGENT_DEFAULT_SUBJECT", "sites.default"),
		WorkloadTrustDomain:    env("SPROUT_WORKLOAD_TRUST_DOMAIN", "sprout.local"),
		TLSEnabled:             env("SPROUT_TLS_ENABLED", "false") == "true",
		TLSCAFile:              env("SPROUT_TLS_CA_FILE", ""),
		TLSCertFile:            env("SPROUT_TLS_CERT_FILE", ""),
		TLSKeyFile:             env("SPROUT_TLS_KEY_FILE", ""),
		VaultAddress:           env("SPROUT_VAULT_ADDRESS", ""),
		VaultToken:             env("SPROUT_VAULT_TOKEN", ""),
		SecretEnvPrefix:        env("SPROUT_SECRET_ENV_PREFIX", "SPROUT_SECRET_DEV_"),
		GroupRoleMapping:       parseGroupRoleMapping(env("SPROUT_OIDC_GROUP_ROLE_MAPPING", "sprout-viewers=viewer,sprout-operators=operator,sprout-admins=admin")),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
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
