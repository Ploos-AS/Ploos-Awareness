# Awareness Pack Composition v0.1

An awareness profile uses versioned local packs to describe a dashboard,
its active sources, and source preferences. The
[profile JSON Schema](../internal/profile/schema.json) describes one
declarative YAML document. The Go CLI validates and composes it offline.

## Author a profile

Declare `schema_version: "0.1"`, a lowercase hyphenated `id`, a
three-component `version`, and `status: deployable` or `illustrative`.
Translate `name` and `description` into the same languages, including
`preferred_language`. Use an IANA `timezone`, such as `Europe/Oslo`,
and the [pack geographic scope conventions](pack-specification.md).

In `packs`, list exact `id` and `version` pairs. Use qualified
`pack-id/local-id` references for categories, sources, and sections.
The selected releases include transitive dependencies and their checksums.

## Precedence and constraints

1. Resolve the entire exact-version dependency graph through the local
   registry. One version is allowed per pack ID across all roots. Missing
   dependencies, cycles, and incompatible exact versions fail. Deployable
   profiles reject illustrative releases, including dependencies.
2. Check every source in the closure before applying preferences. Duplicate
   canonical endpoints across sources fail, including localized endpoints
   and duplicates with conflicting metadata. Neither selection order nor
   disabling a duplicate can make it valid.
3. Use all declared categories when `enabled_categories` is omitted.
   An explicit list is an allowlist, and an empty list enables none.
   `disabled_sources` excludes individual sources after category filtering.
   Unknown references fail. Overrides targeting filtered or disabled sources
   also fail.
4. Start from each active source's declared settings. A
   `source_priority_overrides` value replaces its priority.
   `refresh_interval_overrides` specifies whole minutes and can only slow
   polling from the declared refresh up to the declared stale threshold.
   Manual links cannot receive a refresh interval.
   `retention_preferences.max_days` caps declared retention at the lower
   value. A cap that expires content before the declared freshness
   threshold fails. All original source settings remain in the inventory.
5. `dashboard_section_order` lists visible sections to place first.
   Remaining visible sections follow in qualified ID order.
   Unknown sections and sections with no enabled categories fail if
   explicitly listed.
6. Notifications default to off. With
   `notification_preferences.enabled: true`, include declared pack rules
   at or above the optional `minimum_priority` (default `normal`).
   A rule can include only active, verified sources. Source priority
   overrides do not change rule priority or verification status.

Profile geography describes the deployment scope. When both the profile
and a pack declare a country, their codes must agree. Global packs can be
included in regional or municipal profiles. A profile does not edit
source scope. Preferred language selects a declared endpoint variant
when present and otherwise uses the original endpoint. Exports preserve
pack language declarations and localized URLs without inferring a
publisher's content language.

The override schema has no fields for endpoint URLs, credentials, license
terms, attribution, or verification. The reports retain original
metadata, including license notes, verification evidence, and named
configuration requirements. Profiles give no publisher permissions.
Apply publisher terms and runtime egress policy when using the exports.

## Validate and export

Build the existing CLI with Go 1.25 or later. Run from the repository
root, or repeat `-dir` after the profile subcommand to select explicit
[registry roots](pack-registry.md).

```sh
go build -o bin/awareness-pack ./cmd/awareness-pack
profile=profiles/starter/small-business.yaml
bin/awareness-pack profile validate "$profile"
bin/awareness-pack profile inspect "$profile"
bin/awareness-pack profile resolve "$profile" > resolved.json
bin/awareness-pack profile opml "$profile" > subscriptions.opml
bin/awareness-pack profile inventory "$profile" > sources.json
bin/awareness-pack profile provenance "$profile" > provenance.json
bin/awareness-pack profile licensing "$profile" > licensing.json
bin/awareness-pack profile lock "$profile" > composition.lock.json
bin/awareness-pack profile validate-lock "$profile" composition.lock.json
```

The resolved profile and reports include the profile status and active
source records, including unverified records with their status intact. OPML
uses the FreshRSS exporter and includes only verified direct RSS and Atom
sources without configuration references. Illustrative profiles support
inspection and reporting. OPML export requires a deployable profile. The
reports describe configuration
and preferences. They do not apply settings, schedule requests, or deliver
notifications.

The lockfile records the profile identity, version, status, and SHA-256
digest, plus every resolved pack ID, exact version, and SHA-256 digest.
It covers the exact input bytes, including whitespace. Validation compares the
provided JSON byte for byte to the canonical generated lockfile. Keep the
generated file unedited and regenerate it deliberately when inputs change.
The checksums detect drift and do not authenticate publishers.

## Reference profiles

The [deployable profiles](../profiles/starter/) cover Norway, Small Business,
IT Professional, Church Norway, and Sirdal Church. The
[illustrative profiles](../profiles/examples/) cover Sirdal Tourism, Nonprofit,
Agriculture, Construction, and Local Preparedness. All profiles use exact
existing pack releases.

Ploos Awareness is not a replacement for official emergency notification
systems. Follow official alerts and instructions directly.
