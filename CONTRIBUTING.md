# Contributing

## Local Checks

Read [AGENTS.md](AGENTS.md) for repository ownership, compatibility and evidence
rules. Run the portable core checks from the repository root before committing:

```sh
go run ./tools/check
```

The command checks formatting without changing source, runs unit and race tests,
vet, all seven repository contract tools, the five bounded CI fuzz campaigns,
compatibility and fresh coverage. It stops on the first failing command. It uses
the Go installation executing the command. Use `gofmt` separately to fix formatting.

The PowerShell and Make entry points delegate to the same command:

```powershell
.\scripts\check.ps1
```

On Windows hosts without `gcc`, local race tests cannot run. For local development only, use:

```powershell
.\scripts\check.ps1 -AllowRaceSkip
```

This is explicitly reported as incomplete local validation; CI refuses the skip.
GitHub Actions still runs `go test -race ./...` without that bypass.

On systems with `make`:

```sh
make check
```

Hosted `golangci`, `govulncheck`, workflow validation, strict MkDocs, CodeQL,
dependency review and actual Codecov acceptance remain separate receiving checks.
The core command does not install those tools or claim their results. See
[repository maintenance](docs/repository-maintenance.md) for the dependency policy,
protection observation, recovery procedure and outstanding release gates.

For docs and release-readiness work, also run the CLI help path and the anti-stub scan from the repository root:

```powershell
go run ./cmd/osf --help
go run ./cmd/osf --version
go run ./cmd/osf completion bash
go run ./tools/checkstubs
```

For a local release-style binary build on Windows, run:

```powershell
.\scripts\build.ps1
```

## Conductor Workflow

- Work from the relevant track under `conductor/tracks/`.
- Do not mark a task complete if production behavior is stubbed or only pretends to work.
- Keep planned command examples clearly labeled as planned until the matching implementation lands.
- At the end of each phase, run `$conductor-review`, apply safe fixes, re-run validation, and write phase review evidence using `conductor/templates/phase-review.md`.

## Status Language

- `scaffolded`: files and shape exist, but behavior is not complete.
- `offline-tested`: behavior is covered by unit tests and fixtures.
- `integration-ready`: behavior is ready for live OSF validation.
- `live-validated`: behavior has passed an explicit live OSF check.

## Live Integration Tests

Live OSF checks must stay opt-in.

- Set `OSF_TOKEN` only for the shell session running the check.
- Use any track-specific test project or node variables only when explicitly running live validation.
- Keep unit tests and fixture-backed checks green without live network access.
- Treat a live run as validation, not as a substitute for offline test coverage.

## Release Docs

Before a release, follow [docs/release-checklist.md](docs/release-checklist.md) and confirm the version, binary matrix, checksums, and validation steps are all complete.
