# Business Pack v0.1

Business Pack `business@0.1.1` is a Norwegian public-information baseline for
small businesses, particularly organizations without dedicated IT or
administrative teams. It adds feeds and bookmarks for business news, tax,
regulation, employment, cybersecurity, grants, procurement, economic context,
energy, and training. The unchanged [`business@0.1.0` manifest](../packs/starter/business.yaml)
remains available. The expanded [`business@0.1.1` manifest](../packs/starter/releases/business-0.1.1.yaml)
is a separate release so profiles can pin versions explicitly.

The pack is declarative. It does not file taxes, report to government services,
calculate compliance obligations, identify eligible grants, generate
procurement notices, or ingest customer financial or personnel data. It is not
legal, accounting, employment, or security advice.

## Source discovery and verification

Publisher websites and their published subscription guidance were reviewed on
2026-12-05. The existing SSB feed verification record remains dated 2026-12-04
from the original Business release. Verification means the publisher documents
the exact feed or the linked publisher page and intended information. It does
not claim a live response check. No explicit live check was run for this
change; normal validation is offline. Live checks must be explicitly requested
with `awareness-pack verify-source -live`.

Refresh and stale thresholds are local operating targets for feed polling, not
publisher guarantees. An empty, delayed, or old feed is not current guidance.
Direct links are not polled and have no freshness measurement. Confirm current
information at its publisher before acting, especially dates, eligibility,
filing requirements, procurement terms, and cybersecurity advisories.

<!-- markdownlint-disable MD013 -->

| Publisher and source | Exact URL / type | Category and language | Evidence and reviewed date | Attribution and restrictions | Poll / stale threshold |
| --- | --- | --- | --- | --- | --- |
| Statistics Norway (SSB), labour and wages | [`/rss/arbeid-og-lonn`](https://www.ssb.no/rss/arbeid-og-lonn) · RSS; English profile URL [`/en/rss/arbeid-og-lonn`](https://www.ssb.no/en/rss/arbeid-og-lonn) | Employment and workplace safety · Bokmål / English variant | Existing SSB publisher feed documentation, reviewed 2026-12-04: [RSS instructions](https://www.ssb.no/en/diverse/rss) | Credit SSB, link [CC BY 4.0](https://www.ssb.no/en/diverse/lisens), indicate changes, and check confidential or third-party exceptions. | 30 min / 120 min |
| Norwegian Tax Administration, press and news | [`/rss/presse/pressemeldinger/`](https://www.skatteetaten.no/rss/presse/pressemeldinger/) · RSS | Business news · Bokmål | Exact link listed in [Skatteetaten's RSS subscription instructions](https://www.skatteetaten.no/rss/), reviewed 2026-12-05 | Publisher attribution and original item link. RSS instructions allow reading in an RSS reader but do not grant blanket commercial republication. Check item-specific rights. | 60 min / 360 min |
| Norwegian Tax Administration, business tax calendar | [`/rss/skattekalender-for-bedrift/`](https://www.skatteetaten.no/rss/skattekalender-for-bedrift/) · RSS | Tax and accounting · Bokmål | Exact link listed in [Skatteetaten's RSS subscription instructions](https://www.skatteetaten.no/rss/), reviewed 2026-12-05 | Publisher attribution and original item link. Dates and applicability must be confirmed at Skatteetaten; the pack does not calculate or generate deadline reminders. | 120 min / 720 min |
| Norwegian Tax Administration, legal statements | [`/rss/rettskilder/uttalelser/`](https://www.skatteetaten.no/rss/rettskilder/uttalelser/) · RSS | Regulatory updates · Bokmål | Exact link listed in [Skatteetaten's RSS subscription instructions](https://www.skatteetaten.no/rss/), reviewed 2026-12-05 | Publisher attribution and link to each item. Check item-specific rights. The feed is not legal advice or a compliance determination. | 120 min / 720 min |
| Altinn / Norwegian Digitalisation Agency | [`info.altinn.no/starte-og-drive/`](https://info.altinn.no/starte-og-drive/) · manual link | Business administration · Bokmål | [Official start-and-run-business directory](https://info.altinn.no/starte-og-drive/), reviewed 2026-12-05 | Link-only; no permission to collect or republish. Follow current publisher terms. | Not polled; freshness not measured |
| Brønnøysund Register Centre | [`RSS subscription guidance`](https://www.brreg.no/driftsmeldinger/abonnere-pa-driftsmeldinger-eller-andre-nyheter-rss/) · manual link | Business administration · Bokmål | Publisher says users select a category and copy its generated URL; no specific generated feed URL was assumed. [RSS instructions](https://www.brreg.no/driftsmeldinger/abonnere-pa-driftsmeldinger-eller-andre-nyheter-rss/), reviewed 2026-12-05 | Link-only. The dashboard opens the publisher instructions; it does not generate or scrape an endpoint. | Not polled; freshness not measured |
| Norwegian Labour Inspection Authority | [`/nyheter/`](https://www.arbeidstilsynet.no/nyheter/) · manual link | Employment and workplace safety · Bokmål | [Publisher news page](https://www.arbeidstilsynet.no/nyheter/), reviewed 2026-12-05 | Direct publisher link; no scraping or republication. Check current publisher and item terms. | Not polled; freshness not measured |
| NAV | [`/arbeidsgiver`](https://www.nav.no/arbeidsgiver) · manual link | Employment and workplace safety · Bokmål | [Employer information directory](https://www.nav.no/arbeidsgiver), reviewed 2026-12-05 | Link-only. Some employer services require authenticated access; pack stores no credential. | Not polled; freshness not measured |
| NAV | [`/arbeidsgiver/soknader`](https://www.nav.no/arbeidsgiver/soknader) · manual link | Grants and employer support · Bokmål | [Employer application and form directory](https://www.nav.no/arbeidsgiver/soknader), reviewed 2026-12-05 | Link-only; eligibility and deadlines must be confirmed at NAV. No deadline data is generated. | Not polled; freshness not measured |
| Norwegian Data Protection Authority | [`/aktuelt/`](https://www.datatilsynet.no/aktuelt/) · manual link | Privacy and cybersecurity · Bokmål | [Publisher news page](https://www.datatilsynet.no/aktuelt/), reviewed 2026-12-05 | Direct link only; no scraping or republication. Follow item-specific terms. | Not polled; freshness not measured |
| Norwegian National Security Authority (NSM) | [`nsm.no`](https://nsm.no/) · manual link | Privacy and cybersecurity · Bokmål | Official publisher homepage links to warning and cybersecurity sections; [publisher directory](https://nsm.no/hold-deg-oppdatert/), reviewed 2026-12-05 | Link-only; this bookmark is not an emergency notification channel. | Not polled; freshness not measured |
| NorSIS | [`/fakta-og-veiledninger/`](https://norsis.no/fakta-og-veiledninger/) · manual link | Privacy and cybersecurity · Bokmål | [Publisher facts and guidance page](https://norsis.no/fakta-og-veiledninger/) and [reuse notice](https://norsis.no/gjenbruk/), reviewed 2026-12-05 | Rights vary by contributor; direct links only and follow each item’s terms. | Not polled; freshness not measured |
| Innovation Norway | [`innovasjonnorge.no`](https://www.innovasjonnorge.no/) · manual link | Grants, development, training · Bokmål / English site option | Homepage identifies funding, advice, competence, and digital courses; [publisher homepage](https://www.innovasjonnorge.no/), reviewed 2026-12-05 | Link-only. Eligibility, live calls, dates, and item-specific rights must be checked with the publisher. | Not polled; freshness not measured |
| Doffin | [`doffin.no`](https://www.doffin.no/) · manual link | Public procurement · Norwegian interface | [Official procurement portal](https://www.doffin.no/), reviewed 2026-12-05. Browser rendering requires JavaScript. | Direct link only; the pack does not query, mirror, or redistribute notices. Review each notice and its documents. | Not polled; freshness not measured |
| Norges Bank | [`/tema/Statistikk/Valutakurser/`](https://www.norges-bank.no/tema/Statistikk/Valutakurser/) · manual link | Economic indicators · Bokmål | [Exchange-rate page](https://www.norges-bank.no/tema/Statistikk/Valutakurser/), reviewed 2026-12-05; publisher states rates are indicative mid-rates published around 16:00. | Direct link only. Rates are indicative; follow dataset terms if data reuse is added later. | Not polled; freshness not measured |
| Government of Norway | [`/no/aktuelt/`](https://www.regjeringen.no/no/aktuelt/) · manual link | Regulatory updates · Bokmål | Official current-affairs page, reviewed 2026-12-05. The government RSS is already enabled by Norway Pack, not duplicated in this pack. | Link-only; check each item and media rights. | Not polled; freshness not measured |
| Norwegian Water Resources and Energy Directorate (NVE) | [`/energi/`](https://www.nve.no/energi/) · manual link | Energy · Bokmål / English navigation | [NVE energy directory](https://www.nve.no/energi/), reviewed 2026-12-05 | Direct link only. No API data is collected; future dataset use must follow the dataset terms. | Not polled; freshness not measured |
| Statistics Norway | [`ssb.no`](https://www.ssb.no/) · manual link | Economic indicators · Bokmål | Official statistics portal, reviewed 2026-12-05. The Norway profile separately composes SSB national feeds. | Link-only here; any later reuse follows [SSB CC BY 4.0](https://www.ssb.no/en/diverse/lisens), including attribution and third-party exceptions. | Not polled; freshness not measured |

<!-- markdownlint-enable MD013 -->

The pack manifest uses verification status `verified` for publisher-documented
feeds and reviewed official links. For sources without a separate usage-terms page
that was reviewed, the required manifest `terms_url` points to the publisher
source/context page; it does not imply a reuse grant. Every manual source has the
local policy `Link-only; rights not granted`. The verification method is publisher
documentation, not a live HTTP test. Feed timestamps and publisher update
cadence are not guaranteed by the refresh configuration. The Glance view
labels automated feeds and direct bookmarks separately and warns users that a
missing or stale feed is not current information. The English interface includes
one documented English SSB feed; other publisher content is predominantly
Bokmål even when the dashboard labels are in English or Nynorsk.

## Excluded and inactive candidates

- **Lovdata feeds:** the publisher has an RSS index at
  <https://lovdata.no/info/rss>, but its terms restrict its services to private,
  noncommercial purposes. The feed is therefore not enabled in this pack for
  business use. Any future commercial use needs permission and a legal review.
- **Brønnøysundregistrene API:** the publisher documents its Enhetsregisteret
  API at <https://data.brreg.no/enhetsregisteret/api/dokumentasjon/no/>. The
  current reference runtime has no JSON API adapter, and registry data could
  include person-related records. Keep it inactive pending adapter and privacy
  review. The RSS selector does not publish a fixed endpoint, so none is
  invented here.
- **Doffin structured feeds and procurement APIs:** no supported public
  integration contract was verified for this runtime. Search and notice
  automation remain inactive.
- **Norges Bank APIs and SSB APIs:** both publishers provide datasets and API
  documentation, but the current runtime cannot consume them. The dashboard
  links to the public publisher pages instead.
- **Altinn, NAV, Arbeidstilsynet, Datatilsynet, NSM, NorSIS, Innovation Norway,
  and NVE automated feeds:** direct public pages were reviewed, but a usable
  feed with publisher documentation and appropriate reuse terms was not
  established for this pack. They remain bookmarks.

No source URL was generated from a third-party feed directory or guessed from
URL patterns. Publisher availability is not a grant of commercial reuse rights.
The manifest’s link-only entries do not fetch page content, cache it, or
redistribute it.

## Reference profiles and exports

- [Small Business Norway](../profiles/starter/small-business.yaml) composes
  Business `0.1.1`, IT `0.1.0`, and Norway `0.1.1`.
- [Sirdal Small Business](../profiles/starter/sirdal-small-business.yaml)
  composes Sirdal `0.1.1`, Norway `0.1.1`, and Business `0.1.1`.
- [Business IT Professional](../profiles/starter/business-it-professional.yaml)
  composes Business `0.1.1`, IT `0.1.0`, and Norway `0.1.1`.

All three profiles are deployable under the current pack status and
verification rules. They retain exact pack checksums and source-level
attribution, verification, and license records. Generated OPML excludes
bookmarks and contains only verified RSS/Atom subscriptions. JSON inventories,
provenance, licensing reports, and lockfiles are in
[`profiles/exports`](../profiles/exports/).

Regenerate and review the artifacts offline:

```sh
scripts/generate-profile-exports bin/awareness-pack profiles/exports
```

## Dashboard and freshness

Open **Business awareness / Næringsliv** in Glance. Feed widgets are publisher
RSS data. Direct bookmarks open publisher pages and do not imply that Ploos
Awareness polled them. Glance polling and cache behavior are not configured by
the profile refresh metadata. FreshRSS polling is configured separately.

## Future integration inventory

<!-- markdownlint-disable MD013 -->

These are candidate work items, not live deadline or opportunity data:

| Need | Candidate publisher or interface | Current status |
| --- | --- | --- |
| Grant deadlines and funding opportunities | Innovation Norway; NAV employer schemes; other public funding authorities | Direct links; no deadline extraction. Consider a reviewed source adapter only after API/terms and eligibility semantics are documented. |
| Public procurement opportunities | Doffin | Direct portal bookmark; no query or alert integration. Investigate official subscription/export mechanisms and notice licensing. |
| Regulatory change notifications | Regjeringen and Skatteetaten RSS; possible Lovdata feeds | Regjeringen is covered by the Norway Pack and Skatteetaten feeds are enabled. Lovdata is excluded for commercial use without permission. No legal interpretation. |
| Tax reporting deadlines | Skatteetaten business tax calendar RSS | Feed is enabled; no deadline completeness, applicability, or reminder guarantees. |
| Economic indicators | SSB feeds, Norges Bank statistics and rates | SSB feeds are in Norway and Business packs; Norges Bank is a bookmark. No API adapter. |
| Business-specific monitoring | Operator-selected publisher or official regulator pages | No website scraping or automatic change monitoring is added here. |

<!-- markdownlint-enable MD013 -->

Future adapters must use documented public endpoints, respect rate and reuse
terms, avoid customer financial data, and preserve publisher attribution,
source verification, freshness, and failure state. Keep publisher checks opt-in
and offline validation independent of external services.
