# ADR-0004: OIDC for Humans, SPIFFE for Workloads

## Status

Accepted

## Context

Sprout needs a clear separation between human authentication and internal workload trust.

## Decision

Use an external OIDC-compatible identity provider for human users. Use a SPIFFE-compatible workload identity model for service-to-service and agent transport security.

## Consequences

- Sprout does not become its own human identity platform
- internal transport security can evolve without distorting user-facing auth flows
- workload identity is treated as infrastructure trust, not product-domain state
