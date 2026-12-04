# Private feed generators

RSS-Bridge and RSSHub listen only on Compose networks. Neither service
has a host port or Caddy route. The default configuration gives them no
external network route and enables no RSS-Bridge bridges. The dashboard
uses publisher feeds directly.

## Enabling a reviewed integration

1. Review the source's terms and prefer its native RSS or Atom feed. Configure
   host firewall or egress proxy rules to allow only the reviewed destination
   and DNS. Deny access to host, LAN, link-local and metadata addresses.
2. For RSS-Bridge, add the exact case-sensitive bridge class name to
   `config/rss-bridge/whitelist.txt`, one per line. For example, the pinned
   release includes `ZeitBridge`. Verify publisher permission before use.
   Leave generic URL, merge, and selector bridges disabled. Use the bridge's
   documented Atom output within the private network.
   [Pinned bridge catalog](https://github.com/RSS-Bridge/rss-bridge/tree/2025-08-05/bridges)
3. Generate a unique RSSHub access key locally, for example with
   `openssl rand -hex 32`. Store it as `AWARENESS_RSSHUB_ACCESS_KEY` in
   a restricted local `.env`. Activate the generator overlay explicitly.

   ```sh
   docker compose -f compose.yaml -f compose.standalone.yaml \
     -f compose.generators.yaml up -d --wait
   ```

4. In FreshRSS system settings, add only the required internal host and
   port to the internal host allowlist, `rss-bridge:80` or `rsshub:1200`.
   Subscribe to a reviewed feed using that internal address. Keep the
   general private-network protection enabled.
   [FreshRSS access control](https://github.com/FreshRSS/FreshRSS/blob/1.31.0/docs/en/admins/09_AccessControl.md)

RSSHub routes depend on the source and build. The public repository issues
route is an example for review. The browser-free image supports compatible
HTTP routes and has no headless browser or third-party credentials
configured. Use the RSSHub route-specific `code` in FreshRSS rather than
sharing the master key in a feed URL. Treat those URLs as credentials
because exports and backups can contain their query strings.
[RSSHub access control](https://github.com/RSSNext/rsshub-docs/blob/main/src/deploy/config.md#access-control)
and [repository issues route](https://github.com/DIYgod/RSSHub/blob/master/lib/routes/github/issue.ts)

The overlay adds outbound network interfaces. It does not install host
egress filtering or provide per-route authorization for the master key.
Restrict the key to trusted administrators. Docker administrators can read
container environment variables. To remove generator egress, run the
standard launcher again without the overlay and remove the temporary
FreshRSS allowlist entries you no longer need.
