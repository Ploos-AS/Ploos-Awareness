# ADR 0003: Source provenance

Status: Accepted

## Context

Operators must be able to verify items and understand whether upstream
information is current, even when records are filtered or summarized.

## Decision

Keep publisher identity, canonical links, observation times, published
timestamps when available, and derivation with stored items. Carry that
provenance through dashboards, briefings, notifications, and summaries.
Track source health separately and preserve last-known-good data until
expiry when a check fails.

## Consequences

Source metadata becomes a requirement for ingestion and display. Deduplication
preserves attribution and every summary can link to its inputs. Interfaces
must distinguish current checks from cached content. See
[data sources](../data-sources.md).
