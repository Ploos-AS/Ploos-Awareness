# Deployment

The reference host is Linux amd64 with Docker Engine, Docker Compose v2
supporting `up --wait`, and the host's `tzdata` installed. Use a current
Engine with loopback port isolation. Run from a checkout on that host.

## Quick start

```sh
cp .env.example .env
./scripts/awareness validate
./scripts/awareness start
./scripts/awareness status
```

Open <http://localhost:8080> for Glance and <http://localhost:8081> for
FreshRSS. Complete the [FreshRSS setup](freshrss.md) before importing the
starter subscriptions. The launcher waits for container health checks.
Use `./scripts/awareness stop` to stop containers while keeping their data.
`validate` renders Compose without starting or pulling containers.

## Standalone

The launcher combines `compose.yaml` and `compose.standalone.yaml`.
Caddy routes Glance and FreshRSS on two distinct IPv4 loopback ports. Change
their host ports and hostnames in `.env` and rerun `start`. Use hostnames
that resolve to loopback on the browser host, such as separate names under
`.localhost` or entries in your hosts file. Keep them as bare DNS names
without schemes or ports.

The reference uses local HTTP. For remote administration, use a trusted
tunnel to the loopback listeners. For broader access, arrange authenticated
HTTPS in a separate ingress configuration after completing initial setup.
The default Glance dashboard has no login because it is available only
to local users. Access to the loopback listeners confers that same trust.

FreshRSS uses named volumes for configuration, its SQLite database, and
extensions. Stop FreshRSS before backing up these volumes to obtain a
consistent on-disk copy. Back up the local configuration and protect
credentials and exported feeds. Retain copies of the previous image
references and backups before upgrading. Restore onto a compatible version
and check feed retention before resuming ingestion.

Glance configuration persists in read-only bind mounts. Its cache is
process-local. RSS-Bridge uses a disposable cache and Redis uses a bounded
in-memory cache dedicated to RSSHub. For offline installation, stage the
pinned images with `docker compose pull` using both Compose files, transfer
them using `docker save` and `docker load`, and then start the stack locally.

## Optional native engine

The Engine Foundation is separate from the current Glance/FreshRSS ingestion
path. Start it only when needed with
`docker compose --profile engine up -d --build awareness-engine`. It has no
published port or Caddy route and stores its SQLite database in the persistent
`awareness-engine-data` volume. See the [engine guide](engine/README.md) for
configuration, API, backup, and resource details.

## Ploos Edge integration

`compose.yaml` provides the application boundary with zero host port
mappings. A future Edge module runs the base file with an Edge-owned overlay.
Attach Edge ingress to the app's `frontend` network, route Glance on
`glance:8080` and FreshRSS on `freshrss:80`, and set
`AWARENESS_FRESHRSS_URL` to the browser-facing reader URL. Prefer dedicated
hostnames with authentication and TLS at Edge ingress.

Keep `observations` and `cache` private to this module and preserve the
FreshRSS volumes across upgrades. Edge can own lifecycle operations using
the Compose health checks and set locale and timezone in its module
configuration. An Edge module manifest and an exercised installation
contract are future work.

## Resource requirements

Start with 2 vCPUs, 2 GiB RAM, and 5 GiB of free disk for a small site.
This is a planning estimate. Container memory ceilings total 1,472 MiB
and Redis evicts cached data at 64 MiB. The deployment uses SQLite and
the RSSHub image without a bundled browser. Monitor `docker stats` and
disk growth once feeds are loaded. Use FreshRSS archiving settings to
bound retained entries and limit installed extensions.
