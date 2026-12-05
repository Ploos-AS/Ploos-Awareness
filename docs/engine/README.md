# Ploos Awareness Engine Foundation v0.1

The engine adds a native Go service that owns a local normalized information
store and a read-only HTTP API. It is an optional Compose profile named
`engine`. It does not replace Glance, FreshRSS, or feed generators and is not
yet connected to their data paths. It performs no polling, notifications, AI
summarization, or outbound network requests.

## Architecture and data flow

`internal/engine` defines configuration, source/item models, source health,
and freshness. Configuration composes a selected deployable profile through
the existing pack registry and composition packages, then validates its exact
composition lockfile. The source registry records the declared source,
source provenance, attribution, licensing, verification state, and whether an
operator enabled it. No source becomes enabled unless named in configuration.

`internal/engine/adapter` defines the cancellable adapter contract, rate-limit
hint, capabilities, fetch result and typed source error. Its fixture adapter
produces deterministic, explicitly labeled fixture items only. No live adapter
is registered. Glance, Homepage and FreshRSS are not dependencies of the
engine packages.

`internal/engine/storage` stores source metadata, separate source-health state,
and normalized items in SQLite. SQLite schema version is tracked with
`PRAGMA user_version`; initialization runs transactionally. Item writes are
validated and transactional. Stable identity uses SHA-256 over source identity
and adapter-provided stable identity; repeated IDs update the same record.

`internal/engine/api` provides GET-only liveness/readiness, status, source and
item endpoints. It serves JSON only and never renders publisher HTML. API reads
do not initiate fetches. Source health describes adapter availability;
item freshness is based on each item's retrieval/expiry data and source policy.
Fixture items are always labeled `fixture` and never presented as live.

## Configuration

The checked-in `config/engine.yaml` selects the deployable Norway profile,
validates its generated lockfile, uses English and `Europe/Oslo`, stores the
database under `/var/lib/awareness`, and explicitly disables engine network
access. Change `language` to `nb` or `nn` to select Bokmål or Nynorsk for
engine metadata. Set `sources.enabled` to qualified IDs from the resolved
profile to enable them; an empty list enables none. Unknown IDs fail startup.

`network_access.mode` is required. `disabled` is the default reference mode.
`restricted` requires an explicit host allowlist, but v0.1 has no network
adapter and does not use that allowlist to perform requests. Selecting it does
not cause outbound traffic. Future network adapters must enforce DNS and
redirect-aware SSRF protections, destination allowlists, private/link-local
address denial, response and redirect bounds, content-type checks, rate limits,
and cancellation before they are enabled.

Profiles with status `illustrative`, invalid profile composition, missing
packs, or a mismatched composition lock are rejected. Configuration paths must
be relative to the read-only application root and may not escape through
symlinks. Database path must be absolute and clean. Credentials and executable
hooks are not configuration fields.

## HTTP API

The service listens on the configured address (reference `0.0.0.0:8080`) but
has no published host port. Compose attaches it only to the private internal
`observations` network. It is not routed by Caddy and no Edge ingress is
configured. Establish an explicit authentication and access policy before
adding any ingress.

- `GET /healthz`: process liveness.
- `GET /readyz`: SQLite readiness.
- `GET /api/v1/status`: instance identity, locale, timezone and counts.
- `GET /api/v1/sources`: stable, ID-sorted source list.
- `GET /api/v1/sources/{id}`: one source or a stable `not_found` error. URL
  encode qualified source IDs such as `norway/source-id` as one path value.
- `GET /api/v1/items`: items ordered by retrieval time descending then ID;
  query filters `source`, `category`, `language`, `geographic_relevance`,
  and `severity`; `limit` defaults to 50 and is bounded by configuration,
  `offset` defaults to zero and is capped at 100000.
- `GET /api/v1/items/{id}`: item plus computed freshness.

Successful collection envelopes use `data` and, for item lists,
`pagination: {limit, offset, total, next_offset}`. Each item list entry and item
detail wraps the normalized `item` with computed `freshness` (`fresh`, `stale`,
`unknown`, or `fixture`). Errors use
`{"error":{"code":"…","message":"…"}}`. API versioning is in the path.
Only GET and HEAD are allowed. Requests, headers, read time, write time, and
idle time have fixed/configured bounds. There are no public write endpoints.

Unknown values are represented with `known: false`, not inferred. Publication
timestamps, severity, geography, language and summaries are not fabricated.
Source availability states are `never_checked`, `healthy`, `degraded`,
`failed`, `stale`, `disabled`, and `unknown`; with no live adapters, enabled
sources start as `unknown`. Individual item freshness is distinct from source
availability.

## Storage, retention and backups

SQLite uses the pure-Go `modernc.org/sqlite` v1.59.0 driver, which supports the
project's Go 1.25 baseline and avoids CGO for Linux amd64 and arm64. The driver
is BSD-3-Clause; its dependency notices and other third-party terms remain
applicable. The database uses foreign keys, a busy timeout, WAL mode, and full
synchronous writes. Container persistence is the named volume
`awareness-engine-data`.

The process removes items older than `storage.retention_days` and items whose
explicit expiration has passed during startup. This v0.1 cleanup is not a
scheduled worker. Source-health retention is configured for forward-compatible
use but health pruning is not yet implemented.

For consistent backups, stop the engine service before copying the database
volume, or use SQLite's online backup API from a trusted maintenance tool.
When copying a live WAL database, include the database, `-wal`, and `-shm`
files as one consistent snapshot; never copy only the main database file while
writes are active. Protect backups with the same access controls as the host.
Test restoration using a copy and a compatible engine version before upgrades.

## Deployment and resources

Start only the native engine alongside the base stack:

```sh
docker compose --profile engine up -d --build awareness-engine
docker compose --profile engine ps awareness-engine
```

The service has a 256 MiB memory and 0.5 CPU limit, runs as UID/GID 65532,
uses a read-only root filesystem, drops all Linux capabilities, has no socket
mount, and has no published ports. Storage is the only writable persistent
mount. Docker image acquisition requires registry access at build/deployment
time; engine runtime has no outbound access. Compose `internal` networking
keeps the engine private, but host access to Docker remains privileged.

The Dockerfile builds for the current build platform. Buildx can target
`linux/amd64` and `linux/arm64`; amd64 is the reference deployment. Alpine is
the runtime base; the pure-Go driver avoids a compiler and SQLite shared
library at runtime.

## Known limitations

This foundation does not ingest Glance, FreshRSS, RSS-Bridge or RSSHub data.
There are no live adapters, poll scheduler, change detection, briefing,
notifications, user accounts, authentication, API ingress, Edge changes, or
source-specific expiry rules. It does not enforce the configured restricted
host list because no adapter makes requests. Use current publisher sites and
official emergency communication channels for live information. Ploos
Awareness is not a replacement for official emergency notification systems.
