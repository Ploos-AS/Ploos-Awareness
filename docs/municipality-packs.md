# Author a Norwegian municipality pack

Use [Sirdal](sirdal-pack.md) as the first municipality example. The same
[pack specification](pack-specification.md), [registry](pack-registry.md),
and [profile composition](pack-composition.md) apply to other municipalities.

1. Confirm the municipality and county against Kartverket or SSB. Keep
   official place names in localized labels. Use existing country,
   municipality scope, and tags to make the pack discoverable. Verify
   provider-specific coordinates, region identifiers, or road segments
   separately before using them in an integration.
2. Start with municipal announcements, county information, and publisher
   pages for gaps in the national baseline. Record the exact original
   endpoint, publisher, evidence, review date, declared language, local
   relevance, applicable rights, and attribution. Keep excluded candidates
   in the source register until access, format, and terms are established.
3. Prefer publisher-documented RSS or Atom. A bookmark is sufficient for
   material that cannot be collected or for time-sensitive information
   whose validity the runtime cannot assess. Carry subscriber access
   requirements through to the publisher. Use the explicit verifier for
   feed candidates only after reviewing terms.

   ```sh
   bin/awareness-pack verify-source -live https://www.ssb.no/rss/
   ```

   The example checks the existing national feed. A successful fetch does
   not confer reuse rights or automatically change verification records.
   Normal validation and the publisher-isolated dashboard smoke test
   require no live publisher responses.

4. Use scoped source and category IDs. Compose the municipality release
   with exact national or sector releases. Prefer inheriting an existing
   endpoint to declaring it again. Keep a profile illustrative when any
   selected pack is illustrative.
5. Add publisher labels in each Glance locale. Treat manual links as
   navigation and feed excerpts according to their known freshness.
   Use provider pages for current warnings and expiration. Regenerate
   exports, review licensing and provenance, and verify the lockfile.
6. When evidence or terms change, disable the source pending review.
   Publish a new release when changing sources, leave older exact versions
   available when their terms permit, and update profile pins deliberately.
