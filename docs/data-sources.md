# Data sources

Prefer publisher-provided RSS and Atom feeds and documented public APIs.
Where permitted, monitor selected public pages for meaningful changes or
generate a feed through a reviewed bridge. Operational inputs come from
explicitly configured service probes.

## Source review

Record the publisher, canonical URL, access endpoint, retrieval method,
language, geography, expected update frequency, poll interval and quota,
terms, attribution, privacy considerations, and safe retention period.
Follow applicable access terms and rate limits. Limit website monitoring to
the relevant page sections and omit unrelated content. Store a reference to
credentials separately from the source URL.

For each item, retain the source identity, publisher, canonical item link,
original publication or update time when available, and observation time.
Track derivation for generated feeds, page diffs, and summaries. Preserve
publisher timestamps as unknown when absent.

## Freshness and recovery

Show item age separately from source health. Set a freshness threshold for
each source based on the expected check cadence.

- **Fresh** means a successful check within the threshold. An HTTP 304
  refreshes the check time while leaving item timestamps intact.
- **Stale** means the freshness threshold passed while usable retained data
  remains available.
- **Unavailable** means the latest attempt failed because of an access,
  network, or validation error. Show any retained data as last-known-good,
  alongside its age and last successful check.
- **Pending** means the first check has yet to run.

A valid response containing zero items is a successful check. A timeout,
invalid payload, or rate limit preserves the prior snapshot until its
retention deadline. Honor retry hints and apply backoff per source. Redact
secrets from diagnostics and distinguish a source with no retained data from
a source with a valid empty result.
