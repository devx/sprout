# ADR-0005: API and CLI Before Web UI

## Status

Accepted

## Context

Sprout is a lifecycle platform whose earliest adopters will need automation-friendly interfaces and a stable control-plane contract before a polished UI matters.

## Decision

Prioritize a documented public API and CLI workflows before building a web UI.

## Consequences

- interface decisions remain grounded in stable operator workflows
- early adopters can integrate through automation first
- UI work can follow once the control-plane behavior is clearer and more stable
