# ADR-0003: PostgreSQL and NATS JetStream

## Status

Accepted

## Context

Sprout needs a durable system of record plus an asynchronous messaging layer for workflows and site-agent communication.

## Decision

Use PostgreSQL as the durable system of record and NATS JetStream as the primary asynchronous messaging layer.

## Consequences

- relational state and workflow history remain easy to inspect and reason about
- asynchronous execution does not force the API into synchronous hardware operations
- the platform avoids coupling its architecture to Kubernetes-native CRDs in the first implementation
