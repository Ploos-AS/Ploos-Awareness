# Awareness Pack Specification v0.1

An Awareness Pack is one declarative YAML manifest. It describes sources,
their provenance, and how an operator could organize them. A manifest cannot
install a pack, configure a service, schedule a fetch, or send notifications.
The normative structure is the
[JSON Schema for v0.1](../internal/pack/schema.json), using draft 2020-12.
The Go validator also checks relationships the schema cannot express.

## Authoring

Start from a [starter](../packs/starter/norway.yaml) or an
[illustrative example](../packs/examples/sirdal.yaml).
Declare `schema_version: "0.1"`, a stable lowercase, hyphenated `id`, a
`version` with three numeric components, a `publisher`, and a pack
`license` identifier. The pack license covers the manifest. Each source
has its own license and terms.

Set `category` to `geographic`, `industry`, `organization`,
`operational`, `preparedness`, `technology`, or `custom`. Declare
`languages` using codes such as `en` and `nb`, with optional uppercase
region subtags such as `en-GB`. Supply exactly those translations in each
localized name or description. Set `geographic_scope.kind` to `global`,
`country`, `region`, `municipality`, or `custom`. Country, region, and
municipality scopes require a two-letter uppercase country code. Region,
municipality, and custom scopes also require a localized scope name.

Declare `status` as `illustrative` or `usable` when publishing to the
[local registry](pack-registry.md). A usable pack has at least one
information source. Status is optional for existing standalone manifests.

Use `information_categories` for topic IDs and translated names. Each
source points to a category. `dashboard_sections` group categories by ID
and `notification_rules` refer to source IDs. Rules may describe
`new-item`, `source-stale`, or `source-unavailable` events on polled
sources. Packs, sources, and notification rules use `low`, `normal`, or
`high` priority. Pack and source `tags` are descriptive IDs. The validator
does not translate priority into escalation or activation.

Use `configuration_requirements` to declare optional integration inputs,
including named `text` or `secret` values, translated help, and a
`required` flag. Sources can refer to those IDs through `configuration`.
Actual values belong in deployment configuration. There are no defaults,
interpolation hooks, shell commands, scripts, or templates in the manifest.

YAML uses a single document and string map keys, with decimal integers and
lowercase booleans. Quote dates and the schema version. Aliases, anchors,
explicit tags, merge keys, duplicate keys, unknown fields, and null values
are rejected. Empty lists are appropriate for unused sections, dependencies,
rules, and sources.

## Sources and timing

- Use `rss` or `atom` for publisher feeds.
- Use `json-api` or `xml-api` for documented API endpoints.
- Use `website-monitoring` for permitted public pages.
- Use `rss-bridge` or `rsshub` for reviewed generator integrations.
- Use `manual-link` for a link that operators open themselves.

The `url` is the default endpoint. Optional `localized_urls` maps declared
languages to publisher variants of the same source. Optional `language`
identifies the default endpoint's content language, independently of pack
translations. Polled sources declare
`refresh_minutes` from 5 to 10,080, `stale_after_minutes` from 5 to
43,200, and `retention_days` from 1 to 365. Set freshness at or beyond
the refresh interval and retention at or beyond the freshness threshold.
Manual links omit all three fields. Honor any stricter publisher limits
when configuring the consumer.

URLs use absolute HTTPS with DNS hostnames. The only HTTP exceptions are
the matching private service endpoints `http://rss-bridge/` and
`http://rsshub:1200/` for their respective source types. Fragments, URL
userinfo, common credential query names, and nested query URLs are rejected.
Opaque values can conceal credentials in ways syntax checks cannot detect.
Never place tokens in URL paths or use signed links. Operators must enforce
destination, redirect, and network policy at fetch time.

## Verification, provenance, and licensing

Record the original publisher and canonical attribution page even when
the endpoint runs through a feed generator. Also record the content license
identifier and terms URL, with any relevant access, reuse, or retention
limits. Public accessibility alone grants no permission to republish.
Treat publisher links, content licenses, and manifest licenses separately.

Use `verification.status: unverified` until someone has verified the
exact endpoint. For `verified`, record an evidence URL, a quoted
`reviewed_on` date in YYYY-MM-DD form, and a `method`. Use
`publisher-documentation` when the publisher explicitly lists the URL.
Use `response-inspected` when a reviewer checked the endpoint's response,
format and publisher identity. Keep evidence for localized variants as well.
The date records the review, rather than a guarantee of present reachability.

The validator performs syntax and consistency checks entirely offline.
It does not verify current ownership, publication rights, DNS, redirect
destinations, response content, or whether a verification claim is true.
See the [source register](../packs/README.md) and
[provenance ADR](adr/0003-source-provenance.md).

## Validation, composition, and exports

Build once with Go 1.25 or later. A first build may need to obtain Go
dependencies. The compiled binary works offline.

```sh
go build -o bin/awareness-pack ./cmd/awareness-pack
bin/awareness-pack validate packs/starter/*.yaml packs/examples/*.yaml
bin/awareness-pack opml -locale nb packs/starter/*.yaml > starter.opml
bin/awareness-pack inventory packs/starter/*.yaml > sources.json
```

Pass every dependency manifest explicitly. `dependencies` names exact
pack IDs and versions. Missing versions, cycles, and duplicate pack IDs
fail validation. References to categories, sources, and configuration
requirements are local to the declaring pack. Compose packs by including
the shared dependency once. Keep one owner for each source endpoint.
Duplicate detection compares default and localized endpoints, ignoring
hostname case, default ports, unreserved percent escapes, and query key
order. The validator does not merge sources or resolve conflicting rules.

Both exports order packs and sources by ID. The JSON inventory includes
all sources and retains attribution, verification, licensing, timing, and
pack identity. OPML includes verified direct RSS and Atom sources that
have no configuration references. It uses the chosen locale for labels
and endpoint variants. Labels fall back to English or the first available
language alphabetically. Feeds fall back to their default URL.

Review the OPML before importing it manually into FreshRSS. Glance still
uses its own configuration, and the validator makes no deployment changes.

## Distribution and updates

Distribute reviewed manifests as versioned repository files. Increase the
pack version when sources, terms, configuration, or behavior change.
Review removed sources and changed permissions or license terms before
adopting an update. Keep local overrides and secrets outside the manifest
and preserve retained content according to its terms. Signing, catalogs,
dependency acquisition, and automatic updates are future work.

Ploos Awareness is not a replacement for official emergency notification
systems. Follow official alerts and instructions directly.
