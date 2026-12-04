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
