# Starter awareness packs

The [Norway](starter/norway.yaml), [Business](starter/business.yaml),
[IT](starter/it.yaml), and [Church](starter/church.yaml) manifests are usable
starter packs. The Norway, original Business `0.1.0`, and IT feeds generate
[starter.opml](starter.opml). Business `0.1.1` is stored under
[starter/releases](starter/releases/business-0.1.1.yaml) so the earlier release
remains available and profiles can select the expanded version exactly.
Profile OPML exports include subscriptions from the selected Business release.
The Church Pack contains direct public publisher links and adds no automated
subscriptions.
The endpoints are taken from publisher documentation. The Glance locale
files use the corresponding SSB language feeds and the original UK NCSC
feed. No publisher articles are bundled here.

## Norway

The [Norway Pack source register](../docs/norway-pack.md) documents the
expanded release, excluded candidates, and review procedure.

**Statistics Norway (SSB)** publishes recent statistical releases. Subscribe
to `https://www.ssb.no/rss/` in Norwegian or `https://www.ssb.no/en/rss/`
in English. Use this feed for an overview of national releases. SSB notes
that the source covers the last three days.
[Publisher instructions in Norwegian](https://www.ssb.no/diverse/rss) and
[English](https://www.ssb.no/en/diverse/rss)

SSB describes its published material as CC BY 4.0, subject to exceptions
such as confidential personal data and third-party rights. Credit
Statistics Norway, link the license, and identify material changes when
reusing covered content. [SSB license](https://www.ssb.no/en/diverse/lisens)

## Business

**Statistics Norway (SSB)** publishes public labour and wage releases.
Use `https://www.ssb.no/rss/arbeid-og-lonn` in Norwegian or
`https://www.ssb.no/en/rss/arbeid-og-lonn` in English. Use the source to
follow the Norwegian labour market. The same SSB attribution and reuse
terms apply. [Publisher instructions](https://www.ssb.no/en/diverse/rss)
and [SSB license](https://www.ssb.no/en/diverse/lisens)

## IT

**UK National Cyber Security Centre (NCSC)** publishes news, guidance,
and threat reports. The publisher links the combined feed at
`https://www.ncsc.gov.uk/api/1/services/v1/all-rss-feed.xml`.
[Publisher feed index](https://www.ncsc.gov.uk/information/rss-feeds)

The NCSC generally permits Crown copyright reuse under the Open Government
Licence v3.0 with acknowledgment and a license link. Check individual
notices for other terms. Exclude logos and separately licensed material
from republication without appropriate permission.
[NCSC terms](https://www.ncsc.gov.uk/section/about-this-website/terms-and-conditions)

## Local dashboard link

The Local page links to the Oslo municipality news and press releases
website. It is a bookmark and does not retrieve or redistribute content.
[Oslo municipality](https://aktuelt.oslo.kommune.no/)

## Church

The [Church Pack source register](../docs/church-pack.md) documents publisher
evidence, direct-link-only use, and the Church Norway and Sirdal Church
profiles.

## Illustrative packs

The [examples](examples/sirdal.yaml) cover Sirdal, Church, Nonprofit, Tourism,
Agriculture, Construction, and Preparedness. They have empty source lists
until local publishers and terms are reviewed. See
[Pack Specification v0.1](../docs/pack-specification.md) to validate
manifests and regenerate the starter OPML.
