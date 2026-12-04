# Deployment

The Compose reference deployment is planned. The repository currently
provides architecture and operational requirements.

## Standalone

Run on a Linux host with an open-source container engine and Compose
implementation. The operator provides persistent storage, local ingress,
access control, and backups. Evaluate Caddy for TLS termination and proxying.
Expose only authenticated user-facing endpoints. Use locally trusted
certificates for private deployments that operate without internet access.

## Ploos Edge

Deploy the same Compose-defined application with Edge-provided ingress and
lifecycle services where available. Document explicit mappings for hostnames,
storage, credentials, and networks and prevent conflicts with standalone
ingress. Keep application state and source policy scoped to the module.
Validate the integration contract with Ploos Edge before publishing a module.

## Operations

Before deployment, set locale, time zone, retention, allowed destinations,
and credential mounts. Review component and image licensing, then pin images
by digest. Document offline image staging and rollback procedures. Internet
access is needed only for configured external sources or services and for
obtaining artifacts that have yet to be staged.

Test local dashboard access, daily briefing generation, and cache behavior
with the uplink disabled. Back up configuration and persistent volumes
consistently, protect the backups, and test restoring onto a replacement
host. Check retention and rotate credentials after a recovery as applicable.
