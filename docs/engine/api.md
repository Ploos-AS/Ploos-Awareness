# Engine HTTP API v1

The detailed endpoint and envelope contract is documented in
[Engine Foundation](README.md#http-api). The API is read-only and is private to
the Compose `observations` network. No Caddy route or host port is configured.

Item JSON follows schema version `0.1`; optional facts use an explicit
`known` boolean. Source provenance, attribution, and licensing are retained in
each record. Lists are deterministic and pagination is bounded. Clients must
not treat `unknown` source state or `fixture` item freshness as current
publisher data.
