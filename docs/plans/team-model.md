# Sprout Team Model

## Delivery Assumption

The current plan assumes two parallel teams:

- Team A: Go-heavy core platform team
- Team B: TypeScript plus Go team focused on operator surfaces, contracts, and edge-facing integration layers

## Team A Ownership

Team A should lead:

- API service runtime
- inventory and lifecycle state
- workflow orchestration
- audit service
- PostgreSQL schema ownership
- NATS integration
- core authz hooks
- site-agent protocol definition

## Team B Ownership

Team B should lead:

- CLI
- API contract tooling
- site agent implementation
- netboot and metadata services
- artifact cache path
- later UI work
- docs-as-code and operator experience
- lab and end-to-end harnesses

## Shared Areas with Clear Leads

| Area | Lead | Support |
| --- | --- | --- |
| API design | Team A | Team B |
| OpenAPI contracts | Team B | Team A |
| lifecycle model | Team A | Team B |
| provisioning UX and workflows | Team B | Team A |
| security hardening | Team A | Team B |
| CI and local developer flow | Team B | Team A |
| end-to-end testing | Team B | Team A |

## Why This Split Works

- Team A owns correctness-heavy control-plane semantics.
- Team B can move quickly on operator workflows, edge execution, and contract tooling without waiting on every backend detail.
- Both teams can integrate through explicit APIs and message contracts instead of hidden shared assumptions.

## Coordination Rules

- freeze the API and lifecycle baseline before broad parallel implementation
- require documentation updates for contract changes
- treat the OpenAPI document as a shared integration contract
- keep site-agent protocol changes explicit and versioned
