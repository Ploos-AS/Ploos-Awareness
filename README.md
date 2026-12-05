# Ploos Awareness

**Know what matters.**

Ploos Awareness is an open-source, local-first situational awareness platform
for small businesses and organizations. It is the first reference application
module for Ploos Edge and is designed to run on its own.

The platform will bring RSS and Atom feeds, website changes, public API
updates, and operational status into situational awareness dashboards.
Teams will be able to filter and prioritize items, subscribe to notifications,
receive daily briefings, and start with industry-specific awareness packs.
Summaries assisted by AI will be optional.

English and Norwegian are launch requirements. The core experience will run
without a cloud account or AI provider.

**Ploos Awareness is not a replacement for official emergency notification
systems.** Follow official alerts and instructions directly.

The standalone reference stack runs on Linux amd64. It includes an English,
Bokmål, and Nynorsk Glance dashboard, persistent FreshRSS subscriptions,
and private feed generators. Its Norway, Sirdal, Church, and Business reference views
use publisher links and feeds with source attribution and explicit freshness
limitations. Start with Docker Engine, Docker Compose v2,
and host timezone data installed.

```sh
cp .env.example .env
./scripts/awareness validate
./scripts/awareness start
```

Open <http://localhost:8080> for the dashboard and <http://localhost:8081>
for the [FreshRSS setup](docs/freshrss.md). See the
[deployment guide](docs/deployment.md) for ports, resources, upgrades,
and Ploos Edge integration.

The optional native Go engine provides a local SQLite store and read-only HTTP API. It has no live adapters or polling in this release. See the [Engine Foundation v0.1 guide](docs/engine/README.md). Enable it explicitly with `docker compose --profile engine up -d --build awareness-engine`; it has no published host port.

## Documentation

- [Architecture](docs/architecture.md)
- [Engine Foundation and API](docs/engine/README.md)
- [Roadmap](ROADMAP.md)
- [Dashboard configuration](docs/dashboard.md)
- [Private feed generators](docs/feed-generators.md)
- [Data sources](docs/data-sources.md)
- [Awareness packs](docs/awareness-packs.md)
- [Pack Specification v0.1](docs/pack-specification.md)
- [Pack Registry v0.1](docs/pack-registry.md)
- [Pack Composition v0.1](docs/pack-composition.md)
- [Norway Pack v0.1](docs/norway-pack.md)
- [Sirdal Pack v0.1](docs/sirdal-pack.md)
- [Church Pack v0.1](docs/church-pack.md)
- [Business Pack v0.1](docs/business-pack.md)
- [Author a municipality pack](docs/municipality-packs.md)
- [Deployment](docs/deployment.md)
- [Third-party licensing](docs/third-party-licensing.md)
- [Privacy](docs/privacy.md)
- [Security design](docs/security.md)
- [Vulnerability reporting](SECURITY.md)
- [Contributing](CONTRIBUTING.md)
- [Changelog](CHANGELOG.md)
- [MIT license](LICENSE)
