# Sirdal Pack v0.1

The usable [Sirdal release](../packs/starter/sirdal.yaml) is `sirdal@0.1.1`.
The `0.1.0` illustrative release stays in the registry for pinned profiles.
The Sirdal page in Glance is available in English, Bokmål, and Nynorsk.
Its 16 sources are bookmarks, so the dashboard displays publisher names
and links without copying articles, reporting freshness, or polling them.

## Geography

Kartverket records **Sirdal municipality 4228** and **Agder county 42**.
The pack exposes the identifiers as searchable tags alongside a
municipality scope and localized place labels. The pack uses **Tonstad,
Tjørhom, Sinnes, Suleskard, and Øvre Sirdal** as locality names. The
municipality's announcements and news archive corroborate the spelling.
The first four names identify localities and Øvre Sirdal describes the
upper part of the municipality. Operators select the relevant place
manually when opening weather, road or warning services. This pack
supplies no coordinates or provider-specific place or alert IDs.
[Kartverket codes](https://kartverket.no/til-lands/kommunereform/tekniske-endringer-ved-sammenslaing-og-grensejustering/komendr2020),
[municipal announcements](https://www.sirdal.kommune.no/kunngjoringer)
and [municipal news archive](https://www.sirdal.kommune.no/nyhetsarkiv)

```sh
bin/awareness-pack registry search -scope municipality -language nn 4228
```

## Reviewed publisher bookmarks

Reviewed **2026-12-04**. Each link below is the exact source URL.
The evidence is the publisher page itself, including the Sirdal landing
page linked from Avisen Agder's navigation. NRK's regional edition is
also documented in its [district directory](https://info.nrk.no/kontakt/distriktskontor/).
Visit Sirdal's [English site](https://visitsirdal365.no/en/) is the only
localized endpoint variant. The other links use the publisher's default
language. `no` in the manifest means Norwegian without a more specific
language claim. Translated dashboard labels do not imply translated
publisher content.

All rows use the `manual-link` source type. As recorded in the manifest,
keep the publisher name and direct link, and leave content and access
controls at the publisher. `Link-only` records this use policy and
confers no content redistribution permission. Polling interval and
freshness threshold are inapplicable to bookmarks. Follow dates and
validity information on the publisher page.

<!-- markdownlint-disable MD013 -->

| Category | Publisher and exact URL | Geographic relevance | Default language |
| --- | --- | --- | --- |
| Local news | [Sirdal kommune news archive](https://www.sirdal.kommune.no/nyhetsarkiv) | Sirdal municipal news | Norwegian |
| Local news | [SirdalMedia](https://sirdalmedia.no/) | Sirdal local reporting, with subscriber material | Norwegian |
| Local news | [Avisen Agder's Sirdal section](https://www.avisenagder.no/sirdal/) | Sirdal reporting, with subscriber material | Bokmål |
| Municipal announcements | [Sirdal kommune notices](https://www.sirdal.kommune.no/kunngjoringer) | Municipal plans, consultations and notices | Norwegian |
| Regional news | [Agder fylkeskommune updates](https://agderfk.no/aktuelt/) | County-level updates relevant to Sirdal | Bokmål |
| Regional news | [NRK Sørlandet district news](https://tv.nrk.no/serie/distriktsnyheter-soerlandet) | Agder regional edition | Norwegian |
| Business and development | [Sirdalsvekst KF](https://www.sirdal.kommune.no/tjenester/naering/sirdalsvekst) | Sirdal business advice and support | Norwegian |
| Business and development | [Sirdal Næringsforening](https://www.sirdalnaeringsforening.no/) | Local business association and directory | Norwegian |
| Weather | [Meteorologisk institutt weather information](https://www.met.no/vaer-og-klima) | National weather services and guidance | Norwegian |
| Traffic | [Statens vegvesen traffic map](https://www.vegvesen.no/trafikk/hvaskjer) | Road conditions and regional filters, including Agder and roads serving Sirdal | Bokmål |
| Preparedness | [Sirdal kommune preparedness](https://www.sirdal.kommune.no/tjenester/vakttelefoner-og-beredskap) | Municipal preparedness and duty services | Norwegian |
| Preparedness | [Varsom, from NVE and partners](https://www.varsom.no/) | Natural-hazard warnings and advice, with regional selection | Norwegian |
| Events | [Sirdal kommune cinema and cultural centre](https://www.sirdal.kommune.no/tjenester/kultur-idrett-og-fritid/kino-og-kulturhus) | Municipal venue and event information | Norwegian |
| Tourism | [Visit Sirdal 365](https://visitsirdal365.no/) | Destination information for Sirdal | Norwegian |
| Grants | [Sirdal kommune funding](https://www.sirdal.kommune.no/tjenester/kultur-idrett-og-fritid/lag-og-foreninger/tilskuddsordninger) | Municipal grant programs | Norwegian |
| Grants | [Agder fylkeskommune funding](https://agderfk.no/vare-tjenester/tilskudd-stipend-og-priser/oversikt-over-tilskuddsordninger/) | County grant programs and eligibility | Bokmål |

<!-- markdownlint-enable MD013 -->

## Disabled candidates and future integrations

- No local or county RSS or Atom feed was enabled. The municipal,
  county, association, and tourism pages were verified as bookmarks.
  No specific feed endpoint and applicable reuse terms were verified
  for these categories. Generic CMS feed paths remain excluded.
- NRK Sørlandet feed URLs in third-party directories were insufficient
  evidence for enabling a feed. SirdalMedia and Avisen Agder remain
  direct links. The pack never collects subscriber material.
- Future **MET Locationforecast** support needs independently verified
  locality coordinates and the published identification and cache rules.
  Future **MetAlerts** support also needs alert validity and expiry.
  [Forecast documentation](https://api.met.no/weatherapi/locationforecast/2.0/documentation),
  [alert documentation](https://api.met.no/weatherapi/metalerts/2.0/documentation)
  and [MET service terms](https://api.met.no/doc/TermsOfService)
- Future **Statens vegvesen DATEX** support needs approved access,
  Sirdal road or segment mapping, and a DATEX adapter.
  [Official traffic API catalog](https://data.norge.no/nb/data-services/a177275d-782b-345c-a6ec-dded61896d19/trafikkmeldinger)
- Future **NVE and Varsom** API use must retain geographical coverage,
  alert revisions and expiry, and preserve the original attribution and
  the distinction between an unassessed area and low danger.
  [Flood warnings API](https://api.nve.no/doc/flomvarsling/),
  [NVE data terms](https://www.nve.no/vann-og-vassdrag/hydrologiske-data/api/)
  and [Varsom ownership](https://www.varsom.no/om-varsom/dette-er-varsom/)

## Profiles and exports

Sirdal Local, Sirdal Small Business, and Sirdal IT Professional compose
the usable local release with exact releases from the Norway Pack.
Business and IT profiles also select their respective subject pack.
FreshRSS OPML includes verified inherited RSS subscriptions. Local
bookmarks remain in the inventory, provenance and licensing reports
and appear in Glance. Nynorsk profiles keep the existing fallback for
inherited packs without Nynorsk labels.

Sirdal Church, Tourism, Nonprofit, and Preparedness remain illustrative
because each selects an illustrative subject pack. Their reports and
lockfiles retain that status. They cannot generate OPML.

The [reference artifacts](../profiles/exports/) include lockfiles for all
seven profiles. Regenerate from the repository root.

```sh
scripts/generate-profile-exports bin/awareness-pack profiles/exports
mv profiles/exports/starter.opml packs/starter.opml
```

Ploos Awareness is not a replacement for official emergency notification
systems. Follow official alerts and instructions directly.
