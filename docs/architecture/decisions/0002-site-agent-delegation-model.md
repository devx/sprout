# ADR-0002: Site-Agent Delegation Model

## Status

Accepted

## Context

Sprout must interact with hardware, provisioning traffic, and local execution environments across one or more sites. Centralizing every hardware-facing concern would increase blast radius and operational coupling.

## Decision

Use a site-agent model for delegated execution. The control plane owns intent, workflow state, and audit context. Site agents receive work, perform local execution, and report status back to the control plane.

## Consequences

- multi-site operation becomes a natural extension of the model
- provisioning and hardware operations can stay close to the hardware
- agent trust bootstrap and transport security become first-class concerns
