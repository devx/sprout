# Headless Operator Guide

Sprout’s headless flow is intended to be usable end to end without a web UI. The control plane, site agent, and CLI expose the same operator workflows.

## Bootstrap

1. Run `make bootstrap` to download Go modules and create `.env` from `.env.example` if it does not already exist.
2. Run `make dev-up` to start PostgreSQL, NATS, and Keycloak.
3. Start the API with `make run-api`.
4. Obtain a Keycloak token for the `sprout-api` client and export it as `SPROUT_API_TOKEN`.
5. Create a site with `go run ./cmd/sprout-cli sites create --name "Lab A" --slug lab-a`.
6. Set `SPROUT_SITE_ID` in `.env` and start the agent with `make run-agent`.

## Core Flows

- Discovery and adoption: `discoveries list`, `discoveries accept`
- Provisioning assets: `artifacts`, `images`, `profiles`
- Lifecycle operations: `machines commission`, `machines provision`, `machines image`, `machines power-on`, `machines power-off`, `machines boot-source`
- Day 2 operations: `approvals`, `machines reboot`, `machines reprovision`, `machines remote-task`, `action-executions evidence`
- Multi-agent coordination: `workflows events`, `sites health`, `sync-jobs create`, `sync-jobs list`

## Integration Jobs

Integration jobs cover export and migration-style import workflows.

- Metadata export:
  `go run ./cmd/sprout-cli integration-jobs create --name lab-a-export --site-id <site-id> --kind metadata-export --provider webhook --endpoint https://ops.example.com/hooks/sprout`
- OpenMetadata export:
  `go run ./cmd/sprout-cli integration-jobs create --name lab-a-openmetadata --site-id <site-id> --kind metadata-export --provider openmetadata --endpoint https://metadata.example.com/api/v1/sprout`
- Inventory import:
  `go run ./cmd/sprout-cli integration-jobs create --name lab-a-import --site-id <site-id> --kind inventory-import --provider http --endpoint https://inventory.example.com/api/v1/machines`
- Run a job:
  `go run ./cmd/sprout-cli integration-jobs run <job-id>`

Inventory import expects either a JSON array of machine records or an object with an `items` array. Each record can include `hostname`, `serialNumber`, `architecture`, `assetTag`, and `labels`.

## Observability

- `GET /metrics` exports Prometheus-style counters for HTTP requests and integration job runs.
- Every API response includes `X-Request-Id`; use it to correlate operator requests with API logs.
- API and agent binaries emit structured JSON logs and honor `SPROUT_LOG_LEVEL`.

## Security and Site Scope

- Global groups remain available for coarse roles.
- Site-scoped groups follow `sprout-site:<site-id>:viewer|operator|admin`.
- Optional hardening stays headless-friendly: Vault-backed secret resolution, mTLS, and SPIFFE-style workload IDs are configured through environment variables in `.env.example`.
