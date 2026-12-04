# Norway Pack v0.1

Release `norway@0.1.1` covers Norway and builds on the original SSB starter.
The original `0.1.0` release remains available to profiles pinned to it.
The [manifest](../packs/starter/norway.yaml) records publisher attribution,
languages, review evidence, and terms for each source. All new source
reviews below are dated **2026-12-04** and use publisher documentation.
The existing SSB review record is carried forward.

## Enabled feeds

Recommended polling intervals and freshness thresholds below are pack
settings. They are local operating targets, rather than publisher guarantees.
A quiet feed can be valid. Follow the original source for time-sensitive
decisions.

<!-- markdownlint-disable MD013 -->

| Category and publisher | Source and language | Poll / stale after | Evidence and restrictions |
| --- | --- | --- | --- |
| Statistics · Statistics Norway | `https://www.ssb.no/rss/` (Bokmål), `https://www.ssb.no/en/rss/` (English) | 30 min / 2 h | SSB documents recent releases from the last three days. Credit SSB, link CC BY 4.0, identify modifications, and check third-party exceptions. [Norwegian feed documentation](https://www.ssb.no/diverse/rss), [English feed documentation](https://www.ssb.no/en/diverse/rss), [terms](https://www.ssb.no/en/diverse/lisens). |
| Economy · Statistics Norway | `https://www.ssb.no/rss/statkal` (Bokmål), `https://www.ssb.no/en/rss/statkal` (English) | 60 min / 24 h | SSB publishes upcoming releases, so the entries concern future dates. The same SSB terms apply. [Norwegian feed documentation](https://www.ssb.no/diverse/rss), [English feed documentation](https://www.ssb.no/en/diverse/rss), [terms](https://www.ssb.no/en/diverse/lisens). |
| Government · Regjeringen.no | `https://www.regjeringen.no/no/rss/Rss/2581966/` (Norwegian) | 30 min / 2 h | The official subscription link covers ministry updates, including calendar entries. Use original links for local reading. The subscription guidance does not grant blanket commercial redistribution rights. Check item and media rights separately. [Publisher feed link](https://www.regjeringen.no/no/aktuelt/rss/id2581966/), [subscription guidance](https://www.regjeringen.no/no/om-nettstedet/hjelp/rss/id476715/), [media rights](https://www.regjeringen.no/no/om-nettstedet/bruk-av-bilder-og-videomateriale/id2715005/). |
| Preparedness · Direktoratet for samfunnssikkerhet og beredskap (DSB) | `https://www.dsb.no/rss/rss-dsb---aktuelt/` (Bokmål) | 60 min / 24 h | Publisher news. Clearly credit DSB by full name, visibly link to dsb.no, and separate DSB material from other content. [Publisher feed link and terms](https://www.dsb.no/rss/). |
| Regulatory updates · DSB | `https://www.dsb.no/rss/rss-dsb---horinger/` (Bokmål) | 120 min / 24 h | Covers DSB consultations. Follow the same attribution and separation terms. [Publisher feed link and terms](https://www.dsb.no/rss/). |

<!-- markdownlint-enable MD013 -->

## Publisher bookmarks

The Norway dashboard opens these publisher pages directly. No polling,
freshness threshold, or local content redistribution applies. The
manifest uses `Link-only` as an operator policy, rather than a license
grant. These sources appear in inventory and provenance reports.

- **National news, NRK.** Open the NRK home page for its news service.
  [Publisher help](https://info.nrk.no/nyheter/)
- **Public administration, Brønnøysundregistrene.** Open its service
  status and maintenance notices. [Publisher page](https://www.brreg.no/driftsmeldinger/)
- **Digital security, NSM.** Open the national advisories page directly.
  [Publisher directory](https://nsm.no/hold-deg-oppdatert/)
- **Weather, Meteorologisk institutt.** Open official information about
  warning levels and warning services. [Publisher guidance](https://www.met.no/vaer-og-klima/ekstremvaervarsler-og-andre-farevarsler/deling-av-farevarsel)
- **Traffic, Statens vegvesen.** Open the publisher's traffic service
  for current road conditions. [Publisher announcement](https://www.vegvesen.no/om-oss/presse/aktuelt/2021/08/slar-sammen-veimeldingstjenester-pa-vegvesen.no)
- **Grants, Tilskudd.no.** Open the grants directory for nonprofit and
  volunteer organizations. [Publisher directory](https://tilskudd.lottstift.no/ordninger)

## Excluded automated candidates

These integrations stay out of the manifest, dashboard polling, and OPML.

- **NRK and NSM RSS.** Review exact feed endpoints and applicable terms
  from the publishers before enabling feeds. Third-party directories
  alone were insufficient. [NRK](https://info.nrk.no/nyheter/) and [NSM](https://nsm.no/hold-deg-oppdatert/)
- **Brønnøysundregistrene RSS and registry data.** The official RSS form
  generates a subscription address from selected categories. A specific
  generated URL was not verified in this review. The documented
  Enhetsregisteret API needs an adapter and a privacy review before use.
  [RSS instructions](https://www.brreg.no/driftsmeldinger/abonnere-pa-driftsmeldinger-eller-andre-nyheter-rss/)
  and [API documentation](https://data.brreg.no/enhetsregisteret/api/dokumentasjon/en/index.html)
- **NorSIS.** Its guidance is public and reuse varies by contributor.
  No specific publisher-documented feed was verified. [Reuse terms](https://norsis.no/gjenbruk/)
- **Meteorologisk institutt MetAlerts and NVE flood warnings.** The
  publishers document RSS listings and CAP. Treat these as inactive until
  the runtime can retain validity and expiry, handle alert revisions and
  incomplete data, and meet identification, caching, and attribution
  requirements. [MET product](https://api.met.no/weatherapi/metalerts/2.0/documentation),
  [MET terms](https://api.met.no/doc/TermsOfService), [NVE API](https://api.nve.no/doc/flomvarsling/),
  and [NVE terms](https://www.nve.no/vann-og-vassdrag/hydrologiske-data/api/)
- **Statens vegvesen DATEX.** Traffic messages have documented XML and
  NLOD terms. Access must be requested. A DATEX adapter is future work.
  [Official data catalog](https://data.norge.no/nb/data-services/a177275d-782b-345c-a6ec-dded61896d19/trafikkmeldinger)
- **Lovdata.** Publisher RSS exists. Open-service terms restrict use to
  private, noncommercial purposes and restrict copying and distribution.
  [RSS index](https://lovdata.no/info/rss) and [terms](https://lovdata.no/artikkel/brukervilkar_for_lovdatas_tjenester/1324)
- **Tilskudd.no.** The public directory was verified. No documented
  feed or supported automation contract was identified. [About the directory](https://tilskudd.lottstift.no/om-tilskudd-no)

## Verification and maintenance

Publisher documentation verifies the published feed identity and the
intended access method. It does not prove live delivery or the legality
of a different use. The shipped records do not claim live response
verification. Review exact URLs, language, current terms, and the scope
of individual items before enabling a publisher or republishing content.

An operator can explicitly check a reviewed endpoint once with the
compiled CLI. Normal pack, profile and registry validation stays offline.

```sh
bin/awareness-pack verify-source -live https://www.ssb.no/rss/
```

The command accepts up to 20 HTTPS feed URLs and emits JSON with the
requested URL, final URL and status when available, format and item count,
or an error. It uses no proxy or cookies. Each target and redirect must
use public DNS names on standard HTTPS. Resolved private and special-use
addresses are refused and connections use the validated IP. It allows
three redirects, starts requests at least one second apart, and limits
each check to 15 seconds and 2 MiB of uncompressed response. XML
directives are rejected. Failed checks exit nonzero, and there are no
automatic retries. A successful check leaves the review record unchanged.

For maintenance, confirm publisher terms and any publisher-specific polling
restrictions, run an explicit feed check, then inspect sample entries at
the source. Update the evidence and review date only for the review you
performed. When a source moves or fails repeatedly, investigate before
using a replacement. Disable the failing source if its provenance or
permissions can no longer be established. Bump the pack release and
affected profile versions, regenerate artifacts, and review the diff.

## Dashboard and export limitations

Open the **Norway / Norge** tab in Glance. It labels feeds as publisher
excerpts with unconfirmed freshness, and hides relative times because
Glance can use the fetch time for undated items. A missing or old feed
entry is not a current status reading. Glance polls on demand with a
per-widget cache. FreshRSS has its own polling and retention settings,
so profile timing metadata does not configure either application.

The Norway and Small Business profiles include the broad catalog. IT
Professional includes digital security and national statistics. The
[generated artifacts](../profiles/exports/) include OPML, source
inventories, provenance and licensing reports, and lockfiles for review
and manual import. The OPML excludes manual links. To regenerate artifacts, run
following from the checkout with the compiled CLI.

```sh
scripts/generate-norway-exports bin/awareness-pack profiles/exports
mv profiles/exports/starter.opml packs/starter.opml
```

Ploos Awareness is not a replacement for official emergency notification
systems. Follow official alerts and instructions directly.
