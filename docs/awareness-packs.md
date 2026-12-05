# Awareness packs

A pack is a versioned, opt-in collection of source definitions, filters,
priority rules, dashboard sections, and briefing topics. Each pack provides
English and Norwegian names and descriptions. Operators preview sources,
choose a region where applicable, and confirm notification rules before
activation.

<!-- markdownlint-disable MD013 -->

| Pack | Candidate signals and priorities |
| --- | --- |
| Norway | National agency notices, weather advisories, transport disruptions, and public consultations. Prioritize notices that affect the selected region. |
| Local | Municipal announcements, local road closures, public works, and community events. Scope by municipality. |
| Business | Regulatory deadlines, tenders, economic releases, and business support programs. Prioritize approaching deadlines and sector matches. |
| Church | Public denominational notices, community calendars, and public service updates. Exclude membership and pastoral records. |
| Nonprofit | Grant calls, filing deadlines, public policy updates, and volunteer opportunities. Prioritize relevant eligibility and deadlines. |
| Tourism | Visitor advisories, route disruptions, seasonal openings, and destination events. Prioritize impacts on active routes and sites. |
| Agriculture | Weather advisories, crop guidance, animal health notices, and subsidy windows. Filter by region and activity. |
| Construction | Planning notices, building standards updates, tenders, and supply disruptions. Filter by geography and trade. |
| IT | Vendor advisories, public service status, and maintenance windows. Rank by relevance to the operator's inventory. |
| Preparedness | Official public preparedness guidance, severe weather notices, and infrastructure disruptions. Surface publisher links and age prominently. |

<!-- markdownlint-enable MD013 -->

These concepts describe source categories. Each endpoint needs review before
activation. Declare the pack identifier, version, supported locales,
geographic scope, source metadata, expected cadence, retention guidance,
and priority rationale. Share [provenance](adr/0003-source-provenance.md)
and deduplicate shared sources across packs. Preview source additions and
preserve operator overrides when upgrading a pack.

Ploos Awareness is not a replacement for official emergency notification
systems. The Preparedness pack directs users to official channels for
urgent updates and instructions.

## Pack Specification v0.1

Use the [authoring and validation guide](pack-specification.md) for the YAML
format, schema, and Go CLI. Packs are reviewed and exported locally.
The illustrative templates declare categories and dashboard sections for
seven scenarios without proposing unreviewed sources.

Use a [versioned awareness profile](pack-composition.md) to compose
local releases with source settings and a reproducible checksum lockfile.

[Sirdal](sirdal-pack.md) is the first usable municipality pack. Use the
[municipality authoring guide](municipality-packs.md) to review local
sources and combine them with the national baseline.

## Reference subscriptions

The runnable stack ships verified RSS subscriptions for Norway, Business,
and IT as [OPML](../packs/starter.opml). Church uses publisher bookmarks and
does not add automated subscriptions. Norway follows national statistics,
Business follows Norwegian labour and wage releases, and IT follows UK NCSC
news and guidance. See the [source register](../packs/README.md) for endpoint
evidence and usage terms. OPML import creates subscriptions and categories.
Dashboard configuration stays in the Glance locale files.
