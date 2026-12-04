# Contributing

Start with the [architecture](docs/architecture.md) and [roadmap](ROADMAP.md).
Describe the use case, affected deployment modes, and validation in your pull
request. Record changes to accepted architectural decisions in a new ADR and
update affected documentation.

For source and pack proposals, document the publisher, attribution, access
terms, update cadence, failure behavior, priority rules, and privacy impact.
Use synthetic examples in fixtures and screenshots. See the
[data source checklist](docs/data-sources.md) and
[third-party licensing review](docs/third-party-licensing.md).

Use Go for future native components. Keep user-facing text translatable and
review changes for English and Norwegian. Contributions to this repository
are covered by the [MIT license](LICENSE).

Run the Markdown check with
`npx --yes markdownlint-cli2@0.18.1 "**/*.md" "#node_modules"`.
The [CI workflow](.github/workflows/ci.yml) also checks the required paths.
Report vulnerabilities through the [security policy](SECURITY.md).
