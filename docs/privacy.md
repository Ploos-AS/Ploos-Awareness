# Privacy

Keep source configuration, cached items, operator settings, and briefings
on the deployment host. Disable telemetry and external processing by default.
Enabled external sources receive requests from the host. Review destinations
and request metadata during source approval.

Collect public organizational information and necessary service status.
Exclude sensitive personal data by default, including health information,
membership lists, and personnel records. Minimize fields from each source,
avoid storing raw responses by default, and suppress personal details from
logs and notifications. A public URL alone provides no clearance to retain
or republish its contents.

Configure expiry for source items, snapshots, derived briefings, logs, and
backups. Expire derived content that depends on deleted source data when
required by the source terms or retention policy. Apply retention after a
restore before serving archived content. Support removal of a source and
purging its retained records, with backups aging out on their own schedule.

AI summaries are opt-in. A local model can process selected records on the
host. Any future external processing requires an explicit choice of provider
and data scope. Omit credentials and sensitive data from model input and
record the destination when processing leaves the host.
