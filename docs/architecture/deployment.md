# Deployment Architecture

## Initial Deployment Target

The first usable deployment should work without Kubernetes. A local or small-scale environment should be able to run:

- the API service
- PostgreSQL
- NATS
- a site agent with builtin DHCP and DNS providers
- builtin IPAM and network model backed by PostgreSQL
- optional boot and metadata services for provisioning tests

All six infrastructure providers (DHCP, IPAM, DNS, network model, hardware testing, machine allocation) default to builtin mode. No external infrastructure systems are required for a working provisioning stack.

This keeps the first implementation accessible for development, CI, and small lab environments.

## Local Development Topology

Recommended local baseline:

- Docker Compose for infrastructure dependencies
- direct binaries or containers for Sprout services
- one local site-agent process for end-to-end testing

## Production Topology

For production deployments, the platform should support:

- a central control plane
- one or more sites
- one or more agents per site as needed
- local artifact caching and boot services where practical

The production model should preserve the same architectural boundaries as local development instead of introducing a completely different system shape.

## Site Deployment Model

A site can range from simple to advanced:

### Small site

- one site agent
- shared boot and metadata services
- no local HA

### Larger site

- multiple agents
- local artifact cache
- isolated provisioning network services
- explicit degraded-mode behavior if the control plane is unreachable
- external infrastructure providers (IPAM, DHCP, DNS) configured to delegate to enterprise systems

## Kubernetes Position

Kubernetes may become a supported deployment option later, especially for larger control-plane footprints or organizations already standardized on it. It should remain optional and should not define the public API or domain model.

## Air-Gap and Disconnected Considerations

The deployment model should eventually support:

- mirrored artifacts
- pre-seeded images
- exported configuration bundles
- queue and retry behavior for disconnected sites

These are later hardening goals, not initial prerequisites.

## Upgrade Expectations

Sprout should prefer:

- explicit schema migrations
- durable workflow state
- rolling restarts for stateless services where possible
- clear upgrade notes for stateful changes

Avoid planned operational patterns that require broad coordinated downtime for ordinary upgrades.
