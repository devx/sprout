# ADR-0001: Go-First Control Plane

## Status

Accepted

## Context

Sprout needs a core implementation language that supports small deployable binaries, predictable concurrency, operational simplicity, and a low-friction contributor model for infrastructure teams.

## Decision

Use Go as the default language for the control plane, site agents, and core services.

TypeScript remains the preferred choice for a later web UI. Python is reserved for narrow integration-heavy adapters where it provides a clear advantage.

## Consequences

- deployment stays simple for central services and site agents
- the project avoids an unnecessary polyglot core
- contributors should justify exceptions instead of treating language choice as open-ended
