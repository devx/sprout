<!-- markdownlint-disable MD013 -->

# Sprout Comparison: MAAS and UnderStack

## Scope and Assumptions

This document compares Sprout with:

- [Canonical MAAS](https://canonical.com/maas)
- [Rackspace UnderStack](https://rackerlabs.github.io/understack/)

It reflects the current Sprout repository direction as of April 14, 2026. It is intentionally not a feature-parity scorecard. The more useful question is where Sprout sits in the problem space, what it is trying to own, and what it is deliberately refusing to own.

## Executive Summary

Sprout is not trying to clone either MAAS or UnderStack.

Compared with MAAS, Sprout is intentionally narrower and more modular. Sprout focuses on API-first bare-metal lifecycle management, delegated site-local execution, auditable workflows, and clean integration boundaries for identity, secrets, and metadata. It ships builtin provisioning-scoped DHCP, IPAM, and DNS providers that work out of the box, but these are intentionally narrower than MAAS's estate-wide network authority. Each infrastructure capability can be replaced by an external system through runtime configuration. Sprout does not try to manage virtual machines or become a general-purpose infrastructure platform.

Compared with UnderStack, Sprout is much smaller in scope. UnderStack is an opinionated OpenStack and Ironic environment with Kubernetes-hosted services, GitOps deployment, DCIM/IPAM, networking, authentication, and observability components as part of the platform. Sprout is a bare-metal lifecycle core, not an OpenStack distribution, not a Kubernetes platform, and not a full data-center management stack.

The shortest version is:

- MAAS is a mature bare-metal management system with a broad integrated surface area.
- UnderStack is a broader, opinionated platform for OpenStack-centric bare-metal environments.
- Sprout is a smaller lifecycle control plane with site agents, pluggable infrastructure providers, and replaceable edges.

## High-Level Positioning

| Area | Sprout | MAAS | UnderStack |
| --- | --- | --- | --- |
| Primary goal | Manage bare-metal lifecycle through a small API-first control plane and site-local execution model | Provide cloud-like bare-metal provisioning and infrastructure management | Deliver an opinionated OpenStack and Ironic environment for multi-data-center bare-metal operations |
| Control-plane shape | Go API, PostgreSQL, NATS JetStream, site agents | Region controller plus rack controllers | Management, global, and site clusters with Kubernetes-hosted services |
| Deployment assumption | First usable deployment should work without Kubernetes | Integrated controller model with local rack services | Kubernetes is part of the core deployment model |
| Multi-site model | One control plane, multiple sites, one or more agents per site | One region can manage multiple racks and sites | Management cluster can control multiple global and site clusters across partitions |
| Network ownership | Builtin provisioning-scoped DHCP, IPAM, and DNS providers that work out of the box; each can be replaced by an external system through runtime configuration. Full estate-wide DCIM/IPAM is not a goal. | Integrated DHCP, DNS, IPAM, VLAN and network modeling | Includes Nautobot DCIM/IPAM and OpenStack networking components |
| Work execution | Async workflows delegated to site agents | Controllers directly coordinate provisioning and local services | OpenStack, Ironic, and adjacent platform services coordinated through a larger platform |
| VM and cloud services | Explicitly out of scope for the core product | Can manage KVM-backed VM hosts in addition to bare metal | Includes OpenStack compute, networking, storage, load balancer, and object services |
| Day 2 stance | Narrow, explicit, auditable operations surface with hardware testing during commissioning | Broader provisioning and lifecycle management, plus testing and machine repurposing workflows | Day 2 exists in the context of a larger OpenStack platform and multi-cluster operations model |
| Identity and secrets | External OIDC, external secrets, optional SPIFFE and mTLS | RBAC and identity integration, with Vault support in newer versions | Dex authentication plus broader platform integrations |
| Product intent | Clean lifecycle core with replaceable edges | Full-featured bare-metal automation system | Opinionated infrastructure platform for OpenStack-centric environments |

## What Sprout Is Optimizing For

Sprout is designed around a few consistent choices that explain most of the differences:

1. Keep the core small.
2. Keep hardware-facing behavior behind site boundaries.
3. Keep identity, secrets, and metadata as integrations instead of platform-owned subsystems.
4. Make the HTTP API the durable expression of operator intent.
5. Prefer auditable workflow and policy boundaries over convenience features that expand the blast radius of the core.

That produces a platform with less built-in breadth than MAAS and dramatically less breadth than UnderStack, but it also gives Sprout a cleaner operating model for teams that want a lifecycle product instead of a full infrastructure stack.

## Detailed Comparison with MAAS

### 1. Product Boundary

MAAS is a mature bare-metal management product with a wide built-in surface area. Canonical describes it as a system that discovers, inventories, commissions, deploys, and repurposes physical servers, while also exposing integrated network management, power control, testing, and automation features. MAAS also supports multiple operating systems, richer storage configuration, and KVM-backed VM hosts.

Sprout is intentionally narrower. The repository scope says the initial product should own site management, machine inventory, lifecycle state, commissioning and provisioning workflows, audited operator actions, limited Day 2 operations, and a narrow set of integrations. It explicitly excludes full DCIM/IPAM replacement, broad hypervisor or VM lifecycle management, switch and network fabric orchestration, and OpenStack service management.

This is the most important difference: Sprout is trying to be the lifecycle core, not the entire data-center control surface.

### 2. Architecture and Site Model

MAAS uses a tiered controller model. Its region controller owns the central API and database-facing logic, while rack controllers provide local services such as DHCP, PXE, TFTP, and power-control adjacency. This is a strong fit when MAAS itself is expected to be the system delivering those local infrastructure functions.

Sprout uses a different boundary. The control plane owns inventory, lifecycle, workflow, policy hooks, and audit context. Site agents receive delegated work over NATS JetStream and run hardware-facing activities near the site. Netboot, metadata, BMC operations, artifact caching, and task execution belong to site-local components and remain replaceable.

In practice, MAAS distributes a larger portion of the platform through its controller architecture. Sprout distributes execution, while trying to keep the central domain model smaller and the site-local modules more swappable.

### 3. Network and Infrastructure Ownership

MAAS includes integrated DHCP, DNS, and IPAM, plus network topology modeling for VLANs, fabrics, bonds, subnets, and addressing. It can act as a much more authoritative provisioning network system.

Sprout now ships builtin providers for provisioning-scoped DHCP, IPAM, and DNS. These are intentionally narrower than MAAS: the builtin DHCP serves PXE options on provisioning interfaces only, the builtin IPAM allocates IPs within operator-defined provisioning subnets, and the builtin DNS serves an authoritative zone for the provisioning domain. Each provider can be replaced by an external system (NetBox, Kea, PowerDNS, etc.) through runtime configuration.

That means Sprout is now a stronger fit for teams that want a self-contained provisioning stack without assembling external infrastructure first. It remains a weaker fit than MAAS for teams that want one product to own the entire estate network and its address-management model, since Sprout's builtins are scoped to provisioning concerns and do not attempt to model the full network fabric.

### 4. Provisioning Depth and Lifecycle Surface

MAAS has the broader lifecycle surface today. Its documented capabilities include broad OS deployment, commissioning, storage configuration, machine testing, repurposing, and VM-host management. It is built for mature operator workflows where MAAS is often the primary operating interface for provisioning.

Sprout is earlier and tighter by design. The MVP scope is headless, API and CLI oriented, and limited to one supported provisioning path and one supported site-agent execution path. However, Sprout now includes hardware testing during commissioning through a pluggable provider, constraint-based machine allocation, and a complete provisioning network stack (DHCP, IPAM, DNS) that works out of the box. The current repository also emphasizes explicit approval flows, action evidence, integration jobs, and narrow Day 2 tasks such as reboot, reprovision, release, and remote task execution.

So even where both products cover "lifecycle management," the character of that lifecycle differs:

- MAAS aims for a broad operational surface with more built-in infrastructure behavior.
- Sprout aims for a smaller lifecycle surface with stronger audit and delegation boundaries, plus pluggable infrastructure providers that can be replaced by enterprise systems.

### 5. Security and Integration Model

Sprout treats external identity and external secrets as core design constraints. Human authentication is expected to come from an external OIDC provider. Sensitive credentials should remain in an external secrets system. Workload trust is intended to use mTLS and SPIFFE-style identities where appropriate. The security model is built around explicit trust boundaries between users, API, site agents, hardware-facing modules, and adjacent enterprise systems.

MAAS also has strong security features, including RBAC and support for identity-provider-backed authentication, and its security documentation covers Vault-backed secrets handling in newer versions. The difference is not that MAAS lacks security primitives. The difference is that Sprout uses security boundaries to justify a smaller product shape and fewer platform-owned subsystems.

### 6. Operational Footprint and Team Fit

Sprout is designed to be usable without Kubernetes from the start: API, PostgreSQL, NATS, and one or more site agents. That makes the first deployment model comparatively small.

MAAS also avoids Kubernetes as a prerequisite, but it brings a richer integrated management surface, which is an advantage when that breadth is wanted and a cost when it is not.

Sprout is the better fit when a team wants:

- an API-first lifecycle control plane
- explicit site-local execution boundaries
- strong auditability for sensitive operations
- clean integration with existing identity, secrets, and metadata systems
- to avoid adopting a larger all-in-one infrastructure manager

MAAS is the better fit when a team wants:

- a mature and feature-rich bare-metal management product
- integrated DHCP, DNS, and IPAM
- broader provisioning depth across operating systems and infrastructure concerns
- built-in VM-host support and stronger out-of-the-box infrastructure features

## Detailed Comparison with UnderStack

### 1. Product Category

UnderStack is not just another bare-metal lifecycle manager. Its own documentation describes it as an opinionated deployment of OpenStack focused on bare-metal provisioning through Ironic and related services. Its repository describes it as a "bare stack of OpenStack Ironic based environment" intended to make hardware consumable by the broader Genestack and OpenStack ecosystem.

Sprout is not in that category. Sprout explicitly states that it should not become an OpenStack distribution and should not take on full OpenStack service management.

That makes the comparison asymmetric:

- Sprout competes with a slice of UnderStack's lifecycle concerns.
- UnderStack owns a much larger platform envelope than Sprout intends to own.

### 2. Platform Breadth

UnderStack includes or expects a much larger set of platform concerns:

- OpenStack compute
- OpenStack bare metal through Ironic
- networking
- load balancing
- block storage
- object storage
- Nautobot DCIM/IPAM
- Dex authentication
- OVN networking
- Prometheus monitoring
- ArgoCD-driven deployment workflows

Sprout does not bundle or standardize that platform breadth. Its focus is inventory, lifecycle, workflow orchestration, audit, policy boundaries, site-local execution, and selected integrations like metadata export or inventory import. Sprout's model is to integrate outward instead of absorbing adjacent infrastructure systems into the core.

### 3. Deployment and Topology Model

UnderStack's deployment guide divides the system into management, global, and site clusters. The management cluster is responsible for GitOps deployment and observation tooling. The global cluster hosts partition-wide services such as DCIM/IPAM. Site clusters host services that need to live close to hardware. The docs also describe multiple partitions, such as separate staging and production footprints.

Sprout's topology is materially simpler. It uses one central control plane with one or more sites, and each site can run one or more agents plus local provisioning helpers as needed. That is still a multi-site architecture, but it is not a multi-cluster platform framework.

This is a major philosophical difference:

- UnderStack assumes a platform team that is comfortable operating a layered infrastructure platform.
- Sprout assumes a team that wants a smaller lifecycle product that can sit beside the rest of the platform.

### 4. Relationship to Kubernetes

UnderStack requires infrastructure nodes capable of hosting a Kubernetes cluster for the necessary services, and its deployment model leans heavily on GitOps and ArgoCD.

Sprout explicitly says the first usable deployment should work without Kubernetes, and that Kubernetes may become a supported option later without defining the product's domain model.

This difference matters operationally:

- UnderStack is a better fit if Kubernetes-hosted platform services are already part of the operating model.
- Sprout is a better fit if the team wants to avoid pulling Kubernetes into the critical path for a bare-metal lifecycle core.

### 5. System of Record and Control Surface

UnderStack's control surface spans multiple domains: OpenStack services, DCIM/IPAM, network services, deployment automation, and monitoring. That gives it more power, but also creates more product-to-product coupling.

Sprout's system of record is much tighter: PostgreSQL for durable lifecycle, workflow, and audit state, with NATS JetStream for asynchronous execution. OpenAPI defines the public HTTP contract. The goal is to keep "intent" centralized while keeping hardware effects delegated and bounded.

In other words, UnderStack is designed to make a larger platform coherent. Sprout is designed to keep a smaller lifecycle core coherent.

### 6. Operational Tradeoff

If the goal is to operate an OpenStack-centric bare-metal estate with a standardized surrounding platform, UnderStack is closer to that destination out of the box.

If the goal is to manage machine lifecycle across sites without inheriting the operational cost and architectural assumptions of OpenStack, Kubernetes platform clusters, and integrated DCIM/IPAM, Sprout is the cleaner fit.

## Where Sprout Is Intentionally Smaller Today

Sprout should be described honestly against both products:

- It is still a headless MVP-oriented platform with API and CLI first, and no completed web UI.
- It currently targets one supported provisioning path rather than the breadth available in MAAS or the full platform surface available in UnderStack.
- It ships builtin provisioning-scoped DHCP, IPAM, and DNS providers, but these are intentionally narrower than MAAS's estate-wide network authority. Sprout does not attempt to model the full network fabric.
- Its hardware-facing integrations are narrower and more adapter-oriented, with Redfish-first behavior and IPMI fallback where needed.
- Its value proposition is cleanliness of boundaries, pluggable infrastructure providers, and a self-contained provisioning stack that defers to enterprise systems when they exist.

## Practical Positioning

Sprout makes the most sense when an organization wants:

- a permissively licensed bare-metal lifecycle core
- a smaller deployment and cognitive footprint
- a self-contained provisioning stack that works out of the box (builtin DHCP, IPAM, DNS, hardware testing, machine allocation)
- the ability to replace any infrastructure provider with an existing enterprise system through runtime configuration
- strong workflow, audit, and site-boundary semantics
- clear interfaces to existing enterprise systems
- a path that does not require adopting MAAS's broader integrated surface or UnderStack's OpenStack-centered platform model

MAAS makes the most sense when an organization wants:

- a mature, integrated bare-metal management product
- built-in network and provisioning infrastructure ownership
- broad provisioning features and testing workflows
- a product that already acts like a private-cloud bare-metal manager

UnderStack makes the most sense when an organization wants:

- an opinionated OpenStack and Ironic environment
- Kubernetes and GitOps as foundational operational choices
- integrated DCIM/IPAM, networking, auth, and observability as part of the platform
- a broader infrastructure platform rather than a focused lifecycle core

## Bottom Line

Sprout differs from MAAS by being intentionally smaller, more modular, and more explicit about delegation boundaries. It differs from UnderStack by being a lifecycle product rather than a full infrastructure platform.

If MAAS represents "integrated bare-metal management" and UnderStack represents "opinionated OpenStack platform for bare metal," Sprout represents "API-first lifecycle control plane with site-local agents, pluggable infrastructure providers, and replaceable edges."

## Sources

### Internal Sprout Sources

- [README](/README.md)
- [Product Vision](/docs/product/vision.md)
- [Product Scope](/docs/product/scope.md)
- [Product Requirements](/docs/product/requirements.md)
- [Use Cases](/docs/product/use-cases.md)
- [Architecture Overview](/docs/architecture/overview.md)
- [Architecture Components](/docs/architecture/components.md)
- [Security Architecture](/docs/architecture/security.md)
- [Deployment Architecture](/docs/architecture/deployment.md)
- [Headless Operator Guide](/docs/operator/headless.md)

### External Official Sources

- [Canonical MAAS product page](https://canonical.com/maas)
- [Canonical MAAS: What MAAS can do](https://canonical.com/maas/docs/what-maas-can-do)
- [Canonical MAAS: How MAAS works](https://canonical.com/maas/how-maas-works)
- [Canonical MAAS: About MAAS security](https://canonical.com/maas/docs/about-maas-security)
- [UnderStack documentation](https://rackerlabs.github.io/understack/)
- [UnderStack deployment guide](https://rackerlabs.github.io/understack/deploy-guide/welcome/)
- [UnderStack GitHub repository](https://github.com/rackerlabs/understack)
