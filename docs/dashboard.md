# Dashboard configuration

Set `AWARENESS_LOCALE=en` for English, `nb` for Norwegian Bokmål, or `nn`
for Norwegian Nynorsk in `.env`. The configurations live under
`config/glance/en`, `config/glance/nb`, and `config/glance/nn`. Set
`AWARENESS_TZ` to an IANA timezone and rerun
`./scripts/awareness start`. It defaults to `Europe/Oslo`. The clock labels
the site timezone alongside the browser clock. Glance's built-in controls
and upstream feed items keep their original language.

- **Today** presents a clock, calendar, reader link, and recent public updates.
- **News** shows national statistical releases.
- **Local** links to the published municipal updates for Oslo as an example.
  Substitute a verified link or feed for your municipality.
- **Business** follows labour and wage statistics from the initial starter view.
- **Business awareness / Næringsliv** separates documented RSS feeds by
  information category and direct publisher bookmarks. It distinguishes feed
  timestamps from bookmark links and warns that missing or stale entries are
  not current information. See the [Business Pack source register](business-pack.md).
- **Technology** follows public cybersecurity guidance and news.
- **Norway / Norge** groups publisher excerpts and direct links for
  national news, government, business, digital security and public
  information. It marks freshness as unconfirmed.
  [Norway source register](norway-pack.md)
- **Sirdal** links to local, municipal and regional news, business and
  funding resources, events, weather, traffic and public preparedness.
  [Sirdal source register](sirdal-pack.md)
- **Operational status** checks local HTTP reachability for FreshRSS,
  RSS-Bridge, and RSSHub. Use the lifecycle status command for Redis and
  container health.

Glance displays publisher names, publication ages when supplied, and
links to original items. Feed widgets refresh on demand with a per-widget cache (30 minutes by default;
the Business Pack reference widgets use 60 minutes). A widget outage does not take down the navigation or other pages.
Use FreshRSS for subscriptions and durable history, including articles
already fetched when an upstream source goes offline.

Share feed changes across both language configurations where appropriate.
See [source configuration](data-sources.md) and
[Glance's configuration reference](https://github.com/glanceapp/glance/blob/v0.8.8/docs/configuration.md).
