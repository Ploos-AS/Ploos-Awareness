# Architecture

## Deployment boundary

A single site owns source configuration, credentials, retained records,
briefings, and notification rules. The same application contract applies on a
standalone host and in Ploos Edge. Standalone mode supplies its own local
ingress and administration. Edge mode may supply ingress and lifecycle
management through explicit interfaces. See [deployment](deployment.md).

Native components will use Go. The initial deployment format will be Compose.
The project [records its decisions](adr/0001-local-first.md) in ADRs.

## Information flow

1. Poll configured RSS or Atom feeds, approved public APIs, and monitored
   pages. Accept operational observations such as service availability
   from separately configured probes.
2. Validate and normalize records. Store accepted items and source health
   locally, with provenance and timestamps. Update a source's last-known-good
   snapshot only after a valid retrieval or confirmed unchanged response.
3. Deduplicate items while preserving their source links. Filter and rank
   using explicit rules for geography, topics, recency, and operator priority.
   Present the trigger for important items so operators can adjust the rules.
4. Show source health and freshness in the dashboard. Build daily briefings
   on the site's configured schedule and time zone, with source links and
   a coverage note for degraded sources. Apply notification opt-ins,
   duplicate suppression, and quiet hours.
5. If enabled, attach clearly labeled AI summaries with citations to the
   underlying records. Use deterministic briefings whenever summarization
   is disabled or unavailable. Generated summaries cannot set alert severity.

Store timestamps in UTC and display them in the user's time zone and locale.
Localize interface labels, source state, briefing templates, and pack metadata
for English and Norwegian Bokmål. Preserve source text and its language.

## Failure and retention

Track last attempt, last successful check, and expected refresh interval.
An individual source failure leaves other sources and the dashboard available.
Show cached items with their age and a degradation indicator, and show when
no usable cache exists. Retry with bounded backoff.

Operators set retention for items, snapshots, briefings, and logs. Expiry
also applies to last-known-good data. A briefing built from incomplete data
explicitly names the affected scope. See [data sources](data-sources.md)
and [privacy](privacy.md).

## Candidate reference stack

Evaluate Glance first for a feed-oriented dashboard and Homepage as an
alternative for service-oriented views. Compare both against the source
attribution, freshness, and localization requirements before choosing.

Evaluate FreshRSS for aggregation, RSS-Bridge and RSSHub for approved sources
without native feeds, and ChangeDetection.io for page diffs. Evaluate ntfy for
local notifications, Uptime Kuma for operational probes, and Caddy for
standalone ingress. Keep components replaceable through documented interfaces.
See the [licensing evaluation](third-party-licensing.md) for adoption gates.
