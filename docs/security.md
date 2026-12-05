# Security design

Restrict ingress to a trusted network by default. Authenticate users and
limit source, pack, credential, and notification configuration to authorized
operators. Require TLS for shared access. Bind administration and persistence
interfaces to private networks.

Store credentials in restricted files mounted as runtime secrets or in a
local secret store. Reference secrets by identifier in configuration. Scope
tokens per service, rotate them independently, and redact them from logs,
exports, notifications, and URLs. Protect backups and document how to
restore credentials separately.

Treat external content as untrusted. Validate response types, timeouts and
size limits, sanitize rendered markup, and disable active content. Restrict
poller egress and validate destinations after DNS resolution and redirects
to block requests to loopback, private and link-local ranges. Run explicitly
authorized internal probes separately from public-source polling.

Use least-privilege service accounts, private service networks, and pinned
images. Keep runtime sockets and credentials out of dashboard containers.
Control access to local storage and test backup restoration. Review
notification payloads and access controls for each topic.

Treat source text as data in AI prompts. Keep summary generation isolated
from credential access and action execution.

See the [security policy](../SECURITY.md) for vulnerability reporting.

## Reference deployment boundaries

The standalone overlay binds Caddy to IPv4 loopback. Its dashboard has no
login and the FreshRSS setup wizard is initially accessible to local users.
Complete setup on a trusted host. Use authenticated TLS ingress for shared
access and keep the Caddy administration API disabled in standalone mode.
The service definitions use no privileged mode or Docker socket mounts.

Only the FreshRSS and Glance polling networks need outbound access at
runtime by default. Permit DNS to trusted resolvers and HTTPS to the
approved publishers in the [source register](../packs/README.md), including
reviewed redirect destinations. Browsers may need HTTPS to open the
publisher links. The host needs registry access to obtain images unless
they are staged locally. There is no cloud account or AI service in the
runtime stack.

Compose isolates the internal networks but does not enforce a destination
allowlist on egress-enabled networks. Apply outbound firewall rules where
appropriate, including denying access to host or LAN management and
link-local metadata addresses. Keep generator outbound access off until
its sources and controls are reviewed. Redis accepts connections only on
the dedicated cache network shared with RSSHub. It has no shared default
password and stores no durable application data.

Protect `.env`, FreshRSS storage, backups, and subscription exports.
A generated feed URL can carry a route credential. Do not put these in
a committed OPML file or a dashboard shared with other users.


## Native engine foundation

The optional Engine Foundation service has no host port and is attached only to the internal Compose `observations` network. It is not routed by Caddy. Its reference configuration disables outbound access and no live adapter is present. Container settings use a non-root UID, read-only root filesystem, dropped capabilities, no Docker socket, and a dedicated persistent data volume. Do not add ingress until API authentication and an access policy are designed. Future network adapters must resolve and re-check destinations through redirects and block loopback, private, link-local, and metadata ranges.
