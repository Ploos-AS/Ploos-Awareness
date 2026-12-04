# ADR 0001: Local-first operation

Status: Accepted

## Context

Small organizations need access to their operational context during outages
and control over credentials and stored source data.

## Decision

Each deployment owns configuration, credentials, retained items and derived
outputs. Serve the local dashboard and generate deterministic briefings
without a cloud account, uplink, or AI model. Poll configured upstream
sources when connectivity permits. Keep AI summaries and external delivery
explicitly opt-in.

## Consequences

Operators manage local persistence, backup, retention, and recovery. During
source outages the dashboard labels last-known-good data with its age and
enforces expiry. See the [architecture](../architecture.md).
