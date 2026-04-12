# Sprout UX/UI Design Strategy

## Document Status

- Status: Approved concept direction, ready to guide product and implementation planning
- Date: 2026-04-11
- Audience: Product, engineering, design, and stakeholder review
- Scope: Full future Sprout web product, not only the first shipped UI slice

## Purpose

This document defines the UX and UI strategy for the future Sprout web product.
It is intended to do two jobs at the same time:

1. give engineering and product teams a concrete interaction model that can be implemented against the API-first platform
2. give stakeholders a clear product narrative that highlights what makes Sprout distinct from a generic hardware inventory console

The approved product direction is:

- topology-led product model
- hybrid operator audience
- site-first information architecture
- green for control-plane intent and trusted state
- blue for infrastructure and physical execution boundaries

## Product Context

Sprout is an API-first bare-metal lifecycle platform for discovering, commissioning, provisioning, operating, and retiring physical infrastructure across one or more sites.

The architecture matters to the UX:

- the control plane owns intent, lifecycle state, workflow state, policy hooks, and audit history
- site-local services own hardware-facing execution, boot services, metadata delivery, BMC actions, and artifact caching
- a site is an execution boundary, not just a label
- the web UI must follow stable API and CLI workflows rather than invent UI-only abstractions

This means the web product should not feel like a flat CRUD console. It should make delegated execution legible.

## Design Outcome

Sprout should feel like the control surface for distributed physical infrastructure operations:

- calm at the global level
- precise at the site level
- evidence-driven before risky actions
- explicit about trust, execution path, and failure domain

The UI should communicate:

- where work will happen
- which agent boundary will execute it
- whether the site is ready
- what lifecycle state is authoritative
- what the next safe action is

## Primary Audience

The primary audience is a hybrid operator who moves between central oversight and local intervention.

This user needs to:

- compare multiple sites from one control plane
- drill into one site quickly when readiness degrades
- launch delegated workflows without losing site context
- understand whether a failure belongs to the control plane, the site, the agent, or the machine
- prove attribution for sensitive actions

Secondary audiences:

- platform engineering teams building internal operational workflows on top of Sprout
- local site operators who care more about one location than the full fleet
- stakeholders evaluating whether Sprout has a coherent product story and a differentiated UI model

## Product Design Principles

### 1. Sites are the primary navigation object

Sprout should be structured around sites first, then agents, services, machines, workflows, and evidence within that site.

### 2. The UI must show execution boundaries clearly

Operators should know whether a workflow is central intent, delegated work, blocked work, or confirmed local execution.

### 3. Evidence comes before risky action

Actions such as reprovision, release, reboot, and maintenance preparation should sit next to trust state, workflow state, and recent evidence. Dangerous actions should not feel casual.

### 4. Cross-site views stay comparative, not cluttered

Global views should summarize posture and exceptions. Dense operational detail belongs inside the site workspace.

### 5. The UI should reflect the API, not replace it

The product should visualize stable backend resources and lifecycle transitions. It should not create concepts that the API cannot represent.

### 6. Trust and audit are product features

Agent trust, authorization boundaries, and operator attribution should be visible and understandable in the interface, not hidden in backend assumptions.

## Information Architecture

### Top-Level Navigation

- `Overview`
- `Sites`
- `Machines`
- `Workflows`
- `Audit`
- `Policies / Access`

### Navigation Roles

#### Overview

Cross-site operational posture for hybrid operators. This is the landing view for understanding:

- site health
- trusted versus degraded agents
- workflow pressure across sites
- provisioning readiness
- unresolved exceptions

This screen should not default to a machine table.

#### Sites

The main operational workspace and the most opinionated part of the product.
Site pages should present a complete execution boundary, including:

- agent trust and health
- boot and metadata service readiness
- artifact/cache readiness
- machine lifecycle distribution
- active workflows
- recent audit events
- safe local actions

#### Machines

Global or site-scoped machine inventory. This area should support fast filtering and lifecycle inspection, but site context must remain visible so machines do not appear detached from execution reality.

#### Workflows

A product area for understanding active, queued, completed, and failed work. Workflows should always retain site context, machine target, operator attribution, and returned evidence.

#### Audit

An evidence surface, not only a compliance log. Operators should be able to understand who acted, on what resource, in which site, with what result.

#### Policies / Access

Role-aware access, approval boundaries, and site-scoped permissions. The product should explain who can act where.

## Core Screen Architecture

### 1. Cross-Site Overview

Purpose:

- compare site posture across the fleet
- surface degraded trust or capacity
- identify where intervention is required

Primary content:

- site cards or rows with trust, agent health, and readiness state
- global workflow pressure
- unresolved exceptions
- drill-down pathways into site detail

This screen should answer:

- Which sites are healthy?
- Which sites are blocked or degraded?
- Where is active work happening?
- Which site needs attention now?

### 2. Site Detail

Purpose:

- make a single site understandable as an execution boundary
- support both central review and local intervention

Primary content:

- site metadata and status
- agent trust and connectivity
- boot service and metadata service health
- artifact cache status
- machine lifecycle summary
- active workflows and queued operations
- recent audit evidence
- contextual action panel

This is the center of the product and should be the densest operational screen.

### 3. Machine Detail

Purpose:

- make machine identity, lifecycle, site placement, recent activity, and next safe action obvious

Primary content:

- hardware facts and identifiers
- site association
- lifecycle state
- recent workflow history
- recent audit trail
- action drawer for commission, provision, reboot, reprovision, release, and maintenance-related operations

### 4. Workflow Detail

Purpose:

- show operator intent, delegated execution path, evidence returned, current authoritative state, and failure location

Primary content:

- initiating user or system actor
- target machine and site
- workflow timeline
- execution updates from the site agent
- success or failure evidence
- current safe recovery actions

### 5. Audit and Access Views

Purpose:

- keep attribution and authorization understandable
- connect policy decisions to real actions and outcomes

Primary content:

- event stream with filtering by site, actor, resource, and action type
- readable action narratives
- permission and role explanation
- approval or denial evidence where applicable

## Primary Product Flows

### Flow A: Register and Trust a New Site

Goal:

- create a site
- connect a site agent
- confirm trust and readiness

The UI should guide the operator through:

1. site creation
2. agent connection and trust validation
3. service readiness checks
4. clear next steps if boot or metadata dependencies are missing

Success state:

- site appears as healthy and trusted
- the operator can safely target future workflows there

### Flow B: Assess a Site Before Action

Goal:

- determine whether the site is safe for provisioning or maintenance work

The site detail page should let the operator inspect:

- agent health
- service readiness
- active work
- recent failures
- machine distribution and current state

Before the user launches work, the UI should make scope and readiness explicit.

### Flow C: Launch and Monitor Delegated Work

Goal:

- trigger commission, provision, reboot, reprovision, release, or maintenance-oriented actions
- monitor progress through delegated execution

The UI should always display:

- target resource
- target site
- responsible execution path
- live or recent workflow state
- evidence and errors as they arrive

### Flow D: Investigate Failure and Prove Attribution

Goal:

- move from a failed workflow or suspicious action to the right evidence quickly

The interface should make it easy to move between:

- workflow detail
- machine detail
- site detail
- audit event history

without losing filters or context.

## Interaction Model

Sprout should use a consistent interaction pattern:

`overview -> boundary -> object -> evidence -> action`

This model means:

- users enter through summary views
- they move into a site boundary before acting
- they inspect the affected machine or workflow object
- they review evidence and current state
- they then take a safe next action

This interaction model should be visible across the full product.

## Layout Strategy

### Global Views

Global screens should optimize for scanning and comparison:

- concise cards, tables, and summary modules
- strong filters
- limited action density
- obvious site drill-down paths

### Site Views

Site detail should optimize for operational density:

- multiple modules on one screen
- fixed site context
- compact but readable status blocks
- nearby actions with clear safety framing

### Detail Views

Machine and workflow detail should optimize for narrative clarity:

- important facts first
- timeline or evidence stream second
- risky actions last and contextual

## Component Strategy

Core reusable primitives should include:

- site cards
- site readiness banners
- agent health blocks
- machine lifecycle tables
- workflow timelines
- audit event streams
- evidence drawers
- confirmation drawers for risky actions

Every state-heavy component should expose these fields when relevant:

- current state
- last update time
- site scope
- authoritative source
- next safe action

Empty states should be instructional, not decorative.
Examples:

- `No trusted agent connected to this site`
- `Metadata service not configured for provisioning`
- `No machines assigned to this site`
- `No recent audit events for this filter`

## Visual System

### Color Tokens

#### Core Palette

| Token | Hex | Usage |
| --- | --- | --- |
| `sprout.green.primary` | `#3CAF5F` | Sprout identity, growth, highlight, trusted positive state |
| `sprout.green.layer` | `#3E8E6F` | Top slab, control-plane layer surfaces, approved active state |
| `sprout.blue.primary` | `#2169B7` | Bottom slab, infrastructure layer, site boundary surfaces |
| `sprout.blue.dark` | `#174A82` | Depth, hover, dense infrastructure chrome, dark mode anchor |
| `sprout.gray.900` | `#1F2933` | Primary text and dark UI text |
| `sprout.gray.100` | `#F5F7FA` | Background canvas |

The previously incorrect `sprout.green.secondary` token should not be used.

### Semantic Color Rules

- green = growth, control plane, trust, approvals, progress, successful lifecycle transitions
- blue = infrastructure, physical layer, site boundary, hardware-facing context
- never swap meanings
- neutrals carry most layout weight so green and blue remain semantic, not decorative

### Surface Hierarchy

- blue surfaces: site navigation, topology panels, infrastructure summaries, hardware context regions
- green accents: trusted state, action confirmations, active approvals, lifecycle progress
- neutral surfaces: content background, tables, evidence areas, forms, empty states

### Status Use

Avoid using green and blue as generic substitutes for all statuses.
Warnings, degraded states, and destructive actions should use separate status tokens at implementation time.
Do not overload the brand colors with meanings they do not own.

## Spacing Rules

### Clear Space Definition

Use `X` as the height of the Sprout leaf.

Minimum spacing:

- all sides: `>= 1X`
- tight UI: `0.5X`, never less

### Layout Rules

Correct:

- icon left, text right
- center-aligned vertically
- consistent internal padding

Incorrect:

- icon floating without alignment
- uneven spacing between icon and text
- inconsistent horizontal rhythm across modules

## Logo Usage Rules

### Do

- use official colors only
- maintain proportions
- use SVG whenever possible
- use the simplified icon for very small sizes

### Do Not

- stretch or compress
- rotate the logo
- add shadows, gradients, or effects
- change colors arbitrarily
- place it on low-contrast backgrounds

## Typography Direction

Typography should balance product trust and operational density.

Guidance:

- use a clean, modern sans-serif for primary UI copy
- use a monospaced style selectively for machine identifiers, workflow IDs, timestamps, and technical evidence
- keep visual hierarchy strong enough for stakeholder-facing overview screens but compact enough for operational use

Typography should support:

- fast scanning in dense tables
- clear differentiation between operator-facing labels and infrastructure identifiers
- restrained visual polish rather than marketing-style flourish

## Safety, Trust, and Confirmation UX

Before any sensitive action, the UI should show:

- target resource
- target site
- responsible execution boundary
- expected effect
- operator attribution
- current blockers or readiness issues

If a trust prerequisite is missing, the action should be blocked with a precise reason.
Examples:

- agent not trusted
- site services degraded
- machine metadata incomplete
- workflow already active for this target

Risky actions should require confirmation with:

- repeated scope
- repeated site context
- clear consequence statement
- operator attribution capture if required by workflow

## Error Handling Strategy

Sprout should distinguish between four failure domains:

1. control-plane failure
2. site readiness issue
3. agent execution failure
4. target machine problem

The UI should never collapse these into a single generic failure message.

Each failure surface should answer:

- what failed
- where it failed
- what evidence was returned
- what state is now authoritative
- what the operator can safely do next

## Accessibility and Readability Expectations

The product should be designed for long-running operational use, not only first impressions.

Requirements:

- strong contrast on all data-bearing surfaces
- keyboard-usable navigation and primary workflows
- visible focus states
- status communication that does not depend on color alone
- plain-language error and empty-state copy

Readable operational UX is a product requirement, not a refinement pass.

## Implementation Guidance

### API Alignment

The future UI should follow stable API resources and actions:

- sites
- machines
- workflows
- agents
- audit events

The UI should visualize existing backend concepts clearly and avoid UI-only domain models that create translation gaps with the API and CLI.

### Delivery Sequencing

Recommended implementation order:

1. cross-site overview and site detail
2. machine detail and workflow detail
3. audit and access views
4. higher-polish summaries, saved filters, and advanced operational affordances

This sequencing preserves the product narrative while aligning with the architecture and current API-first strategy.

### What The UI Should Not Become

Sprout should avoid becoming:

- a generic CMDB-style inventory console
- an overstuffed infrastructure admin panel
- a UI that hides delegated execution boundaries
- a design system that treats brand colors as decoration only

## Validation Checklist

Every major screen should pass these checks:

- Does the user understand the current site scope?
- Is the execution boundary visible before action?
- Is the authoritative lifecycle or workflow state obvious?
- Are trust blockers or readiness issues explicit?
- Can the user move to evidence without losing context?
- Are risky actions framed with consequence and attribution?
- Does the screen reinforce the site-first product model?

## Conclusion

The Sprout web product should be a topology-led operational interface that makes multi-site delegated execution visible, trustworthy, and understandable.

It should not imitate a generic hardware inventory product.
Its differentiation comes from treating sites as real execution boundaries, making trust and evidence visible, and giving hybrid operators one coherent product that supports both fleet oversight and local intervention.
