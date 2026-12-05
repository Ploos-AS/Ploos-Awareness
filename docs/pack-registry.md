# Awareness Pack Registry v0.1

The registry discovers versioned [Awareness Packs](pack-specification.md)
on the local filesystem. The compiled CLI needs no network access.
Each invocation scans and validates the catalog before displaying results.

## Use the registry

Run from the repository root after building the pack CLI.

```sh
go build -o bin/awareness-pack ./cmd/awareness-pack
bin/awareness-pack registry list
bin/awareness-pack registry inspect -version 0.1.0 norway
bin/awareness-pack registry versions norway
bin/awareness-pack registry search -language nb "næringsliv"
bin/awareness-pack registry resolve norway
bin/awareness-pack registry validate
bin/awareness-pack registry export > registry.json
```

The default root is `packs`. To override it, pass `-dir` after the
subcommand and before any pack ID or search term. Repeat the flag for
multiple distinct roots.

```sh
bin/awareness-pack registry validate -dir packs/starter -dir packs/examples
bin/awareness-pack registry list -status illustrative -scope municipality
bin/awareness-pack registry list -country NO -verification verified
```

The CLI scans `.yaml` and `.yml` files recursively and ignores other
regular files. Choose non-overlapping roots. The registry rejects paths
with `..` components, symlinked roots and entries, and nonregular
manifest files. Reads stay within the opened root. Keep the configured
directories under operator control while scanning. The containment
boundary does not isolate privileged filesystem mounts.

## Releases and dependencies

A release is identified by the manifest's `id` and `version`. Every
discovered release participates in validation, including older versions.
One bad manifest or broken dependency blocks the catalog. Duplicate IDs
are allowed at different versions. Duplicate ID and version pairs fail
even when the manifest bytes match.

Results sort by pack ID and then newest version first using numeric
major, minor, and patch comparison. The v0.1 pack specification allows
those three components and excludes prerelease and build suffixes.
`inspect` and `resolve` choose the newest release unless `-version` is
given. `versions` lists the versions for one ID.

`resolve` reports the dependency closure with prerequisites before the
requested release. Dependencies require exact local versions. Missing
releases, cycles, and conflicting versions of the same dependency in one
closure fail validation. Resolution does not merge sources, combine
rules, or install packs. Use [profiles](pack-composition.md) to compose
a selected closure and review its effective settings.

## Status, filters, and export

A registry manifest declares `status: illustrative` or `status: usable`.
Illustrative packs describe examples. Usable packs must declare at least
one source and remain subject to operator review. Pack status and
source verification are separate. The existing manifest commands still
accept v0.1 manifests without a status field.

`list` and `search` return every matching release as JSON. Combine these
filters to narrow results.

- `-category` matches the pack category.
- `-scope` matches the geographic scope kind, such as `municipality`.
- `-country` matches an explicitly declared two-letter country code.
- `-scope-name` matches a localized geographic name, ignoring case.
- `-language` matches a declared language code.
- `-status` matches the declared pack status.
- `-verification` matches releases with at least one source of the
  requested status. Use `none` for releases with no sources.

`search` also matches a case-insensitive substring across pack IDs,
localized names and descriptions, publisher names, and tags.

`export` includes release metadata, source verification records, relative
manifest paths, and lowercase SHA-256 digests of the validated file bytes.
Digests identify bytes, including comments and whitespace. They do not
authenticate the publisher. JSON includes no timestamps or absolute paths.
Statistics count distinct pack IDs and total releases separately. Source
counts sum source records across all versions, and languages, geographic
coverage, and categories are reported as sorted sets of declared values.

The bundled registry includes usable starter releases for Business, IT,
Norway, and Sirdal, alongside illustrative releases. Source endpoints and
verification evidence are carried through from their manifests without
rechecking the upstream publisher.

## Future distribution and integration

Remote pack registries could distribute the same manifests and index format.
Signed registry metadata could bind release identities to checksums and
publisher trust policies. Community-contributed and commercially maintained
packs would need clear ownership, licensing, review, and support terms.

Update channels could expose release tracks with human review of source,
license, and permission changes. Customer-specific catalogs could use
separate roots and access controls. A future Ploos Edge module could supply
catalog roots and consume the exported metadata while leaving trust and
activation decisions with the operator.
