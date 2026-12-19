# Developer Guide

This document extends the repository-level [contributing guide](https://github.com/edithatogo/osf-cli-go/blob/master/CONTRIBUTING.md) and [canonical agent guidance](https://github.com/edithatogo/osf-cli-go/blob/master/AGENTS.md) with implementation conventions for CLI, API, and documentation work.

## Local Setup

```powershell
go mod tidy
```

On Windows, the PowerShell wrapper runs the same portable core command and
propagates a failed native command as an error:

```powershell
.\scripts\check.ps1
```

If `gcc` is unavailable locally, `.\scripts\check.ps1 -AllowRaceSkip` explicitly
excludes the local race test. That result is incomplete validation; CI refuses
the exclusion and remains the strict race-test gate.

## Normal Validation

```sh
go run ./tools/check
```

This checks formatting without changing files and includes unit/race tests, vet,
repository contracts, bounded fuzzing, compatibility and fresh coverage. Use
`gofmt` explicitly to correct formatting. The existing Go cache configuration is
preserved. Independent hosted lint, vulnerability, documentation and Codecov
checks remain required for receiving. See [repository maintenance](repository-maintenance.md).

## Implementation Rules

- Keep command routing and terminal presentation in `internal/cli`.
- Keep HTTP and JSON:API behavior in `internal/osfapi`.
- Keep local path safety and atomic file writes in `internal/download`.
- Keep token loading and redaction in `internal/auth`.
- Keep JSON/table formatting in `internal/output`.
- Use `context.Context` for all HTTP-facing API methods.
- Use `httptest.Server` and fixtures for unit tests; live OSF calls must stay opt-in.

## Documentation Rules

- Update `docs/commands.md` when the command surface changes.
- Update `docs/examples.md` when a common workflow changes.
- Update `docs/architecture.md` when package ownership or command routing changes.
- Add Go doc comments for exported package symbols.
- Keep destructive/write examples conservative and explicit.

## Conductor Closeout

When closing a Conductor phase:

1. Confirm every checked task is implemented and tested.
2. Run the relevant quality gates.
3. Run `$conductor-review` using the local review protocol.
4. Write `phase-review.md` in the track directory.
5. Mark the plan and `conductor/tracks.md` only after evidence exists.
