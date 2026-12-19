# Development

This page summarizes the local development contract for contributors. The repository-level [contributing guide](https://github.com/edithatogo/osf-cli-go/blob/master/CONTRIBUTING.md) covers contribution etiquette; this page focuses on validation, documentation, and release-readiness checks.

## Local Setup

```powershell
go mod tidy
```

On Windows, the repository wrapper runs the portable core validator and propagates
native command failures. It preserves the caller's Go cache configuration:

```powershell
.\scripts\check.ps1
```

If the local machine does not have `gcc`, use the explicit local-development escape hatch:

```powershell
.\scripts\check.ps1 -AllowRaceSkip
```

The exclusion is reported as incomplete local validation and is refused in CI.
GitHub Actions remains the strict race-test gate.

## Validation Gates

Run these before closing a Conductor task or opening a pull request:

```sh
go run ./tools/check
```

The command checks formatting without source writes, then runs unit/race tests,
vet, all repository contracts, bounded fuzzing, compatibility and fresh coverage.
Use `gofmt` explicitly to correct formatting. Hosted lint, vulnerability, workflow,
documentation and Codecov checks retain their separate receiving role. See
[repository maintenance](repository-maintenance.md) for policy and recovery.

The Zenodo API check is deterministic and offline by default. Maintainers can
run `go run ./tools/checkzenodoapi -online` to verify the reviewed structural
markers on official Zenodo documentation. CI runs the online form only in the
scheduled/manual Zenodo drift workflow; it never sends credentials.

## Documentation Site

The documentation site uses MkDocs. The docs workflow validates the site on pushes and pull requests. GitHub Pages deployment is intentionally gated behind manual workflow dispatch so repository changes do not publish automatically.

Local preview requires MkDocs:

```powershell
mkdocs serve
```

Build the static site with:

```powershell
mkdocs build --strict
```

## Coverage Reporting

The CI workflow writes `coverage.out`, prints the function coverage table, appends the coverage summary to the GitHub Actions job summary, uploads the coverage profile as a workflow artifact, and publishes the profile to Codecov for project and patch status checks.

## Workspace Decision

This repository remains a single Go module. A `go.work` file is not beneficial while all packages live under one module and the future MCP boundary is still internal. Add a workspace only if a second module is introduced for a real package boundary, generated integration harness, or separately versioned tool.

## Security Rules

- Never commit OSF tokens or private project identifiers.
- Keep live OSF tests opt-in.
- Use redacted fixtures or disposable OSF projects for reproductions.
- Report vulnerabilities through the private disclosure path in the [security policy](https://github.com/edithatogo/osf-cli-go/blob/master/SECURITY.md).
