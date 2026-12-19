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
- [ ] Complete a fresh authorized provider-validation run and renew the exact evidence through the established protected workflow; preserve expiry enforcement and retain each sandbox claim until fresh live receipts support renewal.
- [ ] Record final current-head Actions evidence before merging the combined candidate and closing superseded updates.

The Go 1.27.5 component candidate #144 passed its hosted vulnerability scan. Its hosted test job passed unit tests, race tests, fuzzing, vet, anti-stub, and preceding contract checks, then failed the existing provider-evidence freshness gate. Those component results are not a pass for this combined candidate. The local execution environment was offline when the receiving commit was prepared, so no new local Go or container result is claimed. All validation and phase exit tasks above remain open until the corresponding current-candidate evidence exists.

## Scorecard Remediation: 2026-12-18

Owner: existing receiving PR #142; central issue
[repository-standards#59](https://github.com/edithatogo/repository-standards/issues/59).
Keep the dependency cohort and its provider-validation acceptance boundary above.

- [x] Task: Capture the live baseline, select three proportionate repairs, and record residual decisions in `docs/scorecard-remediation.md` (source `5e106db`).
- [x] Task: Implement job-scoped CI/CodeQL permissions and disable persisted checkout credentials in the changed workflows (source `5e106db`; receiving acceptance remains open).
- [x] Task: Implement the pinned, checksum-verified MCP publisher installation before extraction, validation, registry login or image publication (source `5e106db`; runtime acceptance remains open).
- [x] Task: Implement one Scorecard artifact per run with source/run identity and non-PR default-branch API publication (source `5e106db`; receiving acceptance remains open).
- [ ] Task: Complete the documented checks and independent review on the repaired candidate; record failures without weakening any gate.
- [ ] Task: Receive the existing PR through every required check, including fresh provider evidence owned by #153 and actual Codecov acceptance.
- [ ] Task: Re-measure after receipt, append observed deltas or explicit retry evidence, then reconcile central #59 and the existing child issues.

The first local validation attempt used exact parent `f42560dbe441c2ff07b14a4d58e51fa6e1d14b15`: Go unit tests and baseline actionlint passed. The workspace went offline during race compilation. No completed local race, vet, anti-stub, contract, publisher-install or final-workflow validation is claimed from that interrupted attempt. See the linked decision log and phase review for subsequent source and hosted evidence.

## Provider Evidence Renewal: 2026-12-19

Continue the existing PR #142 and provider-evidence issue #153. The owner has
requested completion of the remaining synthetic Zenodo Sandbox validations,
including the retained sandbox publication. Production OSF remains outside this
scope. This instruction does not supply missing credentials.

- [x] Task: Preserve sanitized failure receipts for transfer, publication and copy, including partial publication and failed cleanup, and retain workflow artifacts without converting failures into passes (source `81fcd309`; independent source review clean).
- [x] Task: Renew the six offline claim receipts with current source tests and a fresh observation of the provider environments; preserve all historical evidence and stale sandbox claim identities until revalidated (tests bound to `81fcd309`; dated receipt under `docs/evidence/provider-validation-2026-12-19/`).
- [~] Task: Complete independent review and required local gates for the source and evidence changes; bind each receipt to the actual tested source. Source review, unit/race/fuzz/vet/build and offline contracts passed; the provider-evidence gate remains failed on stale sandbox claims.
- [ ] Task: Supply the two narrowly scoped Sandbox environment secrets through the owner-controlled credential flow, then run the existing three opt-in jobs on the receiving branch and inspect actual resource dispositions.
- [ ] Task: Renew the three sandbox claims only from successful durable live receipts, pass all protected receiving checks, merge normally, and complete default-branch Scorecard remeasurement for central #59.

Current UI inspection found the existing 1/5/10-minute provider environment
timers and no stored provider secrets at either environment or repository scope.
The manifest freshness checks remain blocking until the required evidence is
current; no credential or protection change is part of the offline renewal.
