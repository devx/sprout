# Security Architecture

## Security Goals

- authenticate human users through an external identity provider
- authenticate services and site agents with strong workload identity
- keep sensitive credentials out of the core data model
- provide auditable records for sensitive actions
- make risky operations explicit, attributable, and policy-aware

## Identity Model

### Human Identity

Sprout should use an external OIDC-compatible identity provider for human authentication. Human users authenticate outside the core platform and present tokens to the API.

This keeps Sprout focused on infrastructure lifecycle rather than becoming an identity system.

### Workload Identity

Sprout should support a SPIFFE-compatible workload identity model for:

- control-plane service-to-service traffic
- site-agent registration and transport protection
- optional mTLS on internal messaging and service calls

SPIFFE is a trust layer, not the human identity system and not the machine lifecycle model.

## Authorization

Authorization should be policy-aware and resource-scoped.

The initial model should support:

- role-aware access to sites and machines
- separation of read, operate, and administrative actions
- stronger control around BMC and destructive operations

## Secrets Handling

Sprout should not store raw BMC passwords, signing keys, or third-party secrets directly as first-class domain data.

Instead, the platform should:

- reference externally managed credentials
- resolve secrets only where needed
- minimize secret lifetime in memory and logs

## Audit and Evidence

Critical actions should create audit events, including:

- site registration
- machine creation and lifecycle changes
- workflow creation and completion
- BMC operations
- Day 2 operations
- policy denials for sensitive actions

## Transport Security

The preferred model is:

- TLS for public API traffic
- mTLS for service-to-service and agent-to-control-plane traffic
- short-lived credentials where practical

## Trust Boundaries

Major trust boundaries include:

- external user to public API
- control plane to site agents
- site agents to hardware-facing services
- services to external identity, secrets, and metadata systems

Each boundary should have explicit authentication, authorization, and logging expectations.

## Security Non-Goals

Sprout should not attempt to become:

- a general-purpose secrets manager
- a replacement for enterprise SSO
- a remote-access free-for-all for arbitrary scripts

The security posture should stay aligned with a narrow, auditable hardware lifecycle product.
