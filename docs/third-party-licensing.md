# Third-party licensing

Ploos Awareness is MIT-licensed. This review covers the reference stack and
future candidates. Each upstream software license applies to its own
component. Before release, review the exact version, image, base layers,
dependencies, plugins, and bundled assets.
Record SPDX identifiers and artifact digests, retain required license and
notice files, and document how corresponding source will be supplied when
required. Review source content terms separately from software licenses.

## Reference stack candidates

<!-- markdownlint-disable MD013 -->

| Candidate | Published upstream terms | Adoption consideration |
| --- | --- | --- |
| Homepage | GPL-3.0 | Evaluate as a separately deployed dashboard. Account for corresponding source and notices on redistribution. [Upstream](https://github.com/gethomepage/homepage) |
| Glance | AGPL-3.0 | Evaluate for feed dashboards. Modified versions offered over a network carry a corresponding-source offer obligation. [Upstream](https://github.com/glanceapp/glance) |
| FreshRSS | AGPL-3.0 | Evaluate for feed aggregation. Review extensions separately and plan corresponding-source delivery. [Upstream](https://github.com/FreshRSS/FreshRSS) |
| RSS-Bridge | Unlicense | Permissive upstream terms. Review bundled libraries and each source's terms before enabling a bridge. [Upstream](https://github.com/RSS-Bridge/rss-bridge) |
| RSSHub | AGPL-3.0 | Evaluate routes individually for access terms and upstream dependencies. Plan corresponding-source delivery. [Upstream](https://github.com/DIYgod/RSSHub) |
| ChangeDetection.io | Apache-2.0 on upstream master | Verify the pinned tag because licensing can change. Check the separate font, reserved brand assets, and browser image terms. [License](https://github.com/dgtlmoon/changedetection.io/blob/master/LICENSE) and [notice](https://github.com/dgtlmoon/changedetection.io/blob/master/NOTICE) |
| ntfy | Apache-2.0 or GPL-2.0 | Evaluate under Apache-2.0 and audit bundled assets, including separately licensed notification sounds. Keep local delivery independent of hosted push services. [Upstream](https://github.com/binwiederhier/ntfy#license) |
| Uptime Kuma | MIT | Retain upstream notices and review image contents before redistributing. [Upstream](https://github.com/louislam/uptime-kuma) |
| Caddy | Apache-2.0 | Evaluate the standard build. Review additional modules and the image separately. [Upstream](https://github.com/caddyserver/caddy) |

<!-- markdownlint-enable MD013 -->

For GPL and AGPL candidates, review how services are integrated and distributed.
A separate container or HTTP interface alone does not settle whether
components form a combined work. Distinguish internal operation, customer
distribution, and network access to modified AGPL software.

## Automation engines

Keep automation optional. First evaluate scheduling and delivery with a
small native Go component. Compare external engines separately for execution
isolation, offline operation, secret handling, and commercial distribution.

- **Node-RED** is a visual flow candidate under Apache-2.0. Its upstream
  terms permit commercial use and redistribution subject to license
  conditions. Audit each contributed node. [Upstream](https://github.com/node-red/node-red#copyright-and-license)
- **Activepieces** offers an MIT Community Edition and separately licensed
  enterprise features. Verify the exact artifact and omit enterprise modules
  from any distribution. [Upstream](https://github.com/activepieces/activepieces#license)
- **Windmill** publishes an AGPLv3 build path without the enterprise feature
  flag. Upstream advertises separate commercial terms for managed service,
  resale, and product integration of its prebuilt Community Edition.
  Consider only the open-source build path, with AGPL obligations reviewed.
  [Upstream](https://github.com/windmill-labs/windmill#license)
- **n8n** uses the source-available Sustainable Use License and separate
  enterprise terms. Its free internal-use terms have restrictions relevant
  to resale, paid hosting, and customer-facing workflow configuration.
  Exclude it from the reference stack. [License FAQ](https://docs.n8n.io/sustainable-use-license/)

## Standalone image versions

The Compose files select these upstream Linux amd64 images. A digest is
included where the registry manifest was verified. Each listed tag is
version-specific. The repository contains configuration and references
to upstream images. If distributing an offline bundle, audit the exact
artifacts and ship the required notices and corresponding source.

<!-- markdownlint-disable MD013 -->

| Service | Image version | Software license |
| --- | --- | --- |
| Glance | `glanceapp/glance:v0.8.8` | AGPL-3.0 |
| FreshRSS | `freshrss/freshrss:1.31.0-alpine` | AGPL-3.0 |
| RSS-Bridge | `rssbridge/rss-bridge:2025-08-05` | Unlicense, with separately licensed dependencies |
| RSSHub | `diygod/rsshub:2026-11-30`, browser-free variant | AGPL-3.0 |
| Redis | `redis:8.8.4-alpine` | AGPL-3.0 option elected for this stack |
| Caddy | `caddy:2.11.9-alpine` | Apache-2.0 |

<!-- markdownlint-enable MD013 -->

[Redis licensing options](https://redis.io/legal/licenses/) and
[publisher source terms](../packs/README.md)

## Pack validator libraries

The build uses santhosh-tekuri/jsonschema v5.3.1 under Apache-2.0 and
go-yaml v3.0.1 under Apache-2.0 with MIT-licensed ported files. Keep their
upstream license and notice texts with redistributed binaries as required.
[JSON Schema library](https://github.com/santhosh-tekuri/jsonschema/tree/v5.3.1)
and [YAML library](https://github.com/go-yaml/yaml/tree/v3.0.1)

The [Business Pack source register](business-pack.md) records its SSB and
Skatteetaten feed terms plus each manual publisher link. Pack metadata is MIT
licensed; that grant does not cover publisher content. Lovdata RSS is excluded
from the usable business pack because the publisher's service terms restrict
use to private, noncommercial purposes.


## Native engine SQLite driver

The optional engine pins `modernc.org/sqlite` v1.59.0, a pure-Go SQLite driver released under BSD-3-Clause. Its module dependencies include their respective licenses; review the pinned module license files and notices before redistributing built images. SQLite itself is in the public domain. The driver is pinned because it supports the project Go 1.25 baseline; newer releases may require a newer Go toolchain.

- [modernc.org/sqlite v1.59.0 source and license](https://github.com/modernc-org/sqlite/tree/v1.59.0)
- [Go package documentation](https://pkg.go.dev/modernc.org/sqlite@v1.59.0)
- [Third-party license inventory](https://github.com/modernc-org/sqlite/blob/v1.59.0/LICENSE-3RD-PARTY.md)
