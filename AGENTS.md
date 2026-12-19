# Repository guidance

This is the canonical agent guidance for `osf-cli-go`. Read [CONTRIBUTING.md](CONTRIBUTING.md),
[SECURITY.md](SECURITY.md), and the owning plan under `conductor/tracks/` before changing code.
Keep one integrator for overlapping paths and extend the existing compatible PR.

## Development

The `go` directive in `go.mod` declares the supported language minimum (currently
Go 1.26.0). Its separate `toolchain` directive selects the preferred maintained
compiler. Updating the preferred compiler does not automatically raise the
language minimum; a minimum-version change needs its own compatibility decision.

Run the portable core validation from the repository root:

```sh
go run ./tools/check
```

This checks formatting without rewriting source, runs tests and race detection,
bounded fuzz campaigns, vet, the repository contracts, compatibility checks and
coverage. Any failed command stops validation with a nonzero exit status. The
independent hosted lint, vulnerability, workflow, documentation and Codecov jobs
remain part of receiving acceptance; a local core pass does not replace them.

## Architecture and evidence

- `cmd/osf` and `internal/cli` expose the CLI; `cmd/osf-mcp` and `internal/mcpserver`
  expose MCP. Keep the committed compatibility fixtures accurate.
- `internal/repository` defines provider contracts. OSF, Zenodo read, transfer,
  publication and cross-provider packages retain separate capability boundaries.
- `tools/` contains executable repository checks. Fix the cause of a failure;
  do not weaken a checker or relabel stale evidence to obtain a pass.
- `docs/multi-provider-validation.json` binds claims to genuine dated receipts.
  Preserve the actual source, execution outcome, resource disposition and hashes.
- `conductor/` owns executable plans, review evidence and outstanding acceptance.

Offline fixtures and local tests require no production credentials. Live provider
operations remain opt-in and need their existing scoped authorization. A local
test is not a live validation; container build metadata is not protocol or release
qualification. Do not publish an image, release, dataset or Sandbox record merely
to finish a source-code change.

## Maintenance and protections

This repository is operated by one maintainer. Keep zero mandatory human approvals
and no CODEOWNERS/team approval dependency. Preserve strict automated checks,
conversation resolution, linear history, and default-branch force-push/deletion
protection. Do not add a bypass or disable a failing check. The recovery procedure
and dated configuration observation are in [repository maintenance](docs/repository-maintenance.md).

Renovate inherits the central preset with explicit local compatibility and review
overrides. It is the version-update provider; do not add a competing Dependabot
schedule. Keep action references and container images immutable.

Use only standard free public GitHub-hosted runners. Never commit credentials,
private research inputs, signed download URLs or unredacted service logs. Retain
sanitized failure receipts as failures, and report unavailable checks as unknown.

Central references: [work-package contract](https://github.com/edithatogo/repository-standards/blob/d12fd1ad4113a3307bf91b8b4e24af627e699518/docs/work-package-standard.md)
and [enforcement policy](https://github.com/edithatogo/repository-standards/blob/d12fd1ad4113a3307bf91b8b4e24af627e699518/docs/enforcement-policy-standard.md).
