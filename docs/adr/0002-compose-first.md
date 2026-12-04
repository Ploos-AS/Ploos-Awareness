# ADR 0002: Compose-first deployment

Status: Accepted

## Context

Standalone operators and Ploos Edge need a common packaging model that can
be operated on a single host using open-source tooling.

## Decision

Use Compose for the reference deployment. Share service, storage, and
configuration conventions across standalone and Ploos Edge modes. Provide
standalone ingress and define explicit integrations for Edge ingress and
lifecycle management. Use Go for native components.

## Consequences

Operators can stage and update pinned images per host. Plan capacity,
backup, and recovery on that host. Evaluate packaging and integration
details before shipping configurations. See [deployment](../deployment.md).
