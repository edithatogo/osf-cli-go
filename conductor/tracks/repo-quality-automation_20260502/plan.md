# Plan: Repo Quality Automation

## Phase 1: Local Quality Commands

- [x] Task: Add repo management files for editor, Git attributes, lint config, and local check commands
- [x] Task: Add production-code anti-stub scanner

## Phase 2: Hosted CI

- [x] Task: Add GitHub Actions for CI, lint, security, and docs checks
- [x] Task: Add Renovate configuration for Go modules and GitHub Actions

## Phase 3: Review

- [x] Task: Run quality gates and anti-stub scan
- [x] Task: Run `$conductor-review`, apply fixes, re-run review, and write phase review evidence

## Dependency Maintenance: 2026-12-17

- [~] Reconcile the Actions cohort in #142 with the Go 1.27.5 preferred toolchain and matching golangci-lint from #144, the digest-pinned Go 1.27.5 builder from #145, the distroless nonroot digest from #141, and dependency-review v5 from #134.
- [~] Qualify the combined candidate through the existing required Go, vulnerability, security, coverage, and repository-contract gates, plus the new read-only MCP container build and packaging checks.
- [ ] Complete a fresh authorized provider-validation run and renew the exact evidence through the established protected workflow; the dated provider manifest and expiry enforcement remain unchanged.
- [ ] Record final current-head Actions evidence before merging the combined candidate and closing superseded updates.

The Go 1.27.5 component candidate #144 passed its hosted vulnerability scan. Its hosted test job passed unit tests, race tests, fuzzing, vet, anti-stub, and preceding contract checks, then failed the existing provider-evidence freshness gate. Those component results are not a pass for this combined candidate. The local execution environment was offline when the receiving commit was prepared, so no new local Go or container result is claimed. All validation and phase exit tasks above remain open until the corresponding current-candidate evidence exists.
