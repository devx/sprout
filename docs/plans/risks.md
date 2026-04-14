# Sprout Delivery Risks

## 1. Scope Creep

Risk:

- Sprout expands from a lifecycle platform into a patch manager, CMDB, OpenStack distribution, or generalized automation framework.
- Builtin infrastructure providers accumulate feature requests that push them beyond provisioning scope into estate-wide DHCP, DNS, or IPAM authority.

Mitigation:

- enforce explicit scope boundaries in product and architecture docs
- require ADRs for new major subsystems
- enforce the scoping constraints defined in ADR-0006: builtin providers serve provisioning concerns only

## 2. Hardware Integration Sprawl

Risk:

- BMC, vendor, and boot-path differences overwhelm the core architecture early.

Mitigation:

- keep vendor behavior behind adapters
- start with a narrow supported matrix
- prefer Redfish before adding legacy fallbacks

## 3. Control Plane Coupling

Risk:

- hardware-facing logic leaks into central services and makes the control plane brittle.

Mitigation:

- preserve the site-agent boundary
- keep local execution and protocol details behind the delegated execution model

## 4. Security Debt

Risk:

- early shortcuts around identity, secrets, or audit become permanent behavior.

Mitigation:

- require external identity integration
- reference secrets instead of embedding them
- treat audit as part of every sensitive workflow

## 5. Operational Complexity

Risk:

- the platform adopts too much deployment machinery before the core product is proven.

Mitigation:

- keep local development and first production shape container-friendly
- treat Kubernetes as optional until the core lifecycle path is stable

## 6. API Instability

Risk:

- API resources and lifecycle semantics churn without a clear contract.

Mitigation:

- keep OpenAPI current
- prefer additive changes
- document state model decisions explicitly

## 7. Multi-Site Survivability Gaps

Risk:

- control-plane and site failure behavior is vague until late in the project.

Mitigation:

- model site boundaries early
- define degraded-mode expectations before broad production rollout

## 8. Documentation Drift

Risk:

- the repo baseline becomes aspirational prose disconnected from real implementation.

Mitigation:

- update docs and API contracts alongside implementation
- distinguish current state from target design
- prune promises that are no longer realistic

## 9. Builtin Provider Misconfiguration

Risk:

- The builtin DHCP provider runs a network service inside the site agent process. Misconfiguration (wrong interface, overlapping ranges with existing DHCP servers) can disrupt provisioning networks or conflict with estate infrastructure.

Mitigation:

- validate builtin DHCP configuration at startup and refuse to serve if invalid
- scope builtin DHCP to provisioning interfaces only
- log provider selection and configuration at startup for operator visibility
- document the distinction between provisioning-scoped builtins and estate-wide infrastructure

## 10. External Provider API Instability

Risk:

- External provider implementations depend on third-party API stability (NetBox, Nautobot, Kea, PowerDNS). Breaking changes in those APIs can silently break provisioning workflows.

Mitigation:

- each external provider client should handle version differences gracefully
- external provider health is reported through the `/healthz` endpoint
- external provider failures should produce clear, actionable error messages in workflow events
