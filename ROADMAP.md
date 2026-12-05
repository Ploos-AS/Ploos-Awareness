# Roadmap

## Design baseline

- Document shared behavior for standalone and Ploos Edge deployments.
- Review candidate services, source rights, pack concepts, and privacy defaults.

## Reference deployment

- Run the first reference stack with Glance, FreshRSS, private feed generators,
  and a separate Caddy ingress configuration.
- Validate Ploos Edge installation against its module contract.
- Maintain Church and Business Pack source registers and review publisher terms.
- Apply the Sirdal source verification and authoring pattern to other
  Norwegian municipality packs. Exercise backup, restore,
  retention, and degraded-source behavior during network outages.

## Pack specification and distribution

- Validate v0.1 manifests and generate a source inventory and importable OPML.
- Discover and inspect versioned releases through the local registry.
- Compose and review offline profiles with exact-version lockfiles.
- Evaluate profile imports and integration with the Ploos Edge module.
- Maintain the Norway Pack using publisher evidence and opt-in feed checks.
- Evaluate alert expiry and publisher access rules before adding MET, NVE,
  traffic, or public-register adapters.
- Review and populate illustrative packs using publisher evidence and terms.
- Add verified organization and business feeds only when publisher
  documentation, terms, and runtime support are available.
- Evaluate supported integrations for grant, procurement, regulatory, tax
  reporting, economic indicator, and business-specific monitoring needs.
- Explore remote registries, signed metadata, and customer-specific
  update channels before implementing automated installation.

## Native information engine

- Add live RSS/Atom and public API adapters after source-specific SSRF,
  rate-limit, attribution, and freshness policies are implemented.
- Add ingestion scheduling, source-health retention, briefings, and
  notifications with explicit local controls.
- Establish API authentication and access policy before any Caddy or Ploos Edge
  ingress.
- Exercise SQLite backup/restore, migration upgrades, and retention under real
  deployments.

## Awareness workflows

- Add website change monitoring, public API integration, and operational status.
- Introduce explainable filtering, daily briefings, and scoped notifications.
- Validate English and Norwegian presentation and expand the pack catalog.
- Evaluate automation engines independently and prototype opt-in AI summaries.
