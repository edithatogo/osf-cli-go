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

## Phase 4: Bounded fuzzing campaigns (2026-11-20)

- [x] Task: Extend the five existing fuzz targets with native-JSON preservation and resumption-token invariants; all inputs synthetic and bounded.
- [x] Task: Move input fuzzing campaigns to a path-scoped PR/scheduled/manual workflow with time, worker and memory budgets and retained reproducers.
- [x] Task: Execute the seven targets, ordinary/race tests, vet and anti-stub checks and record the exact toolchain/results in `phase-4-review.md`.
- [x] Task: Verify hosted checks on the candidate head before admission (f20ed8ed; received through #155 as 510134cb).

No live provider validation, credentials, release action or toolchain upgrade is part of this phase. PR #152 separately owns the Go security toolchain update.

## Dependency Maintenance: 2026-12-17

- [x] Reconcile the Actions cohort in #142 with the Go 1.27.5 preferred toolchain and matching golangci-lint from #144, the digest-pinned Go 1.27.5 builder from #145, the distroless nonroot digest from #141, and dependency-review v5 from #134.
- [x] Qualify the combined candidate through the existing required Go, vulnerability, security, coverage, and repository-contract gates, plus the new read-only MCP container build and packaging checks.
- [x] Complete a fresh authorized provider-validation run and renew the exact evidence through the established protected workflow; preserve expiry enforcement and retain each sandbox claim until fresh live receipts support renewal.
- [x] Record final current-head Actions evidence before merging the combined candidate and closing superseded updates.

The Go 1.27.5 component candidate #144 passed its hosted vulnerability scan. Its hosted test job passed unit tests, race tests, fuzzing, vet, anti-stub, and preceding contract checks, then failed the existing provider-evidence freshness gate. Those component results are not a pass for this combined candidate. The local execution environment was offline when the receiving commit was prepared, so no new local Go or container result is claimed. Those initial failures remain preserved; the later receiving evidence below completes these tasks.

## Scorecard Remediation: 2026-12-18

Owner: existing receiving PR #142; central issue
[repository-standards#59](https://github.com/edithatogo/repository-standards/issues/59).
Keep the dependency cohort and its provider-validation acceptance boundary above.

- [x] Task: Capture the live baseline, select three proportionate repairs, and record residual decisions in `docs/scorecard-remediation.md` (source `5e106db`).
- [x] Task: Implement job-scoped CI/CodeQL permissions and disable persisted checkout credentials in the changed workflows (source `5e106db`; received through #142 as `891a40a`).
- [x] Task: Implement the pinned, checksum-verified MCP publisher installation before extraction, validation, registry login or image publication (source `5e106db`; source receiving accepted through #142; an actual release publisher invocation remains distinct).
- [x] Task: Implement one Scorecard artifact per run with source/run identity and non-PR default-branch API publication (source `5e106db`; received through #142 as `891a40a`).
- [x] Task: Complete the documented checks and independent review on the repaired candidate; record failures without weakening any gate.
- [x] Task: Receive the existing PR through every required check, including fresh provider evidence owned by #153 and actual Codecov acceptance.
- [x] Task: Re-measure after receipt, append observed deltas or explicit retry evidence, then reconcile central #59 and the existing child issues.

The first local validation attempt used exact parent `f42560dbe441c2ff07b14a4d58e51fa6e1d14b15`: Go unit tests and baseline actionlint passed. The workspace went offline during race compilation. No completed local race, vet, anti-stub, contract, publisher-install or final-workflow validation is claimed from that interrupted attempt. See the linked decision log and phase review for subsequent source and hosted evidence.

## Provider Evidence Renewal: 2026-12-19

Continue the existing PR #142 and provider-evidence issue #153. The owner has
requested completion of the remaining synthetic Zenodo Sandbox validations,
including the retained sandbox publication. Production OSF remains outside this
scope. The initially absent credentials were supplied in the live continuation
below.

- [x] Task: Preserve sanitized failure receipts for transfer, publication and copy, including partial publication and failed cleanup, and retain workflow artifacts without converting failures into passes (source `81fcd309`; independent source review clean).
- [x] Task: Renew the six offline claim receipts with current source tests and a fresh observation of the provider environments; preserve all historical evidence and stale sandbox claim identities until revalidated (tests bound to `81fcd309`; dated receipt under `docs/evidence/provider-validation-2026-12-19/`).
- [x] Task: Complete independent review and required local gates for the source and evidence changes; bind each receipt to the actual tested source. Source reviews and local checks passed; after the three genuine live renewals below, the unchanged provider-evidence checker passed and rendered its report.
- [x] Task: Supply the two narrowly scoped Sandbox environment secrets through the owner-controlled credential flow, then run the existing three opt-in jobs on the receiving branch and inspect actual resource dispositions (completed in run 50471499136; publication/copy passed, failed transfer draft deleted).
- [x] Task: Renew the three sandbox claims only from successful durable live receipts, pass all protected receiving checks, merge normally, and complete default-branch Scorecard remeasurement for central #59 (received through #142 as 891a40a; all required contexts and default-branch Scorecard completed).

The earlier offline-phase UI inspection found the existing 1/5/10-minute provider environment
timers and no stored provider secrets at either environment or repository scope.
The manifest freshness checks remained blocking at that phase; no credential
or protection change was part of the offline renewal.

## Live Sandbox Receiving: 2026-12-19

Earlier credential-absence observations are historical. The owner completed
Sandbox sign-in and authorised scoped credential setup. Both environment
secrets were saved; no value is stored in this repository.

- [x] Task: Supply distinct transfer/copy and publication credentials and run the three opt-in jobs while preserving environment waits (run 50471499136, source 4201abc).
- [x] Task: Preserve the successful publication and copy receipts, verify retained record 667120 and draft cleanup, and renew only those supported claims.
- [x] Task: Repair transfer-only EOS download redirects and signed-query error redaction, preserving strict control/write origins; add and independently review focused regression tests (see `docs/evidence/provider-validation-2026-12-19/download-redirect-review.json`).
- [x] Task: Revalidate transfer on repaired source, verify download/resume/checksum and cleanup, then renew its claim from the actual receipt (run 50473515171, source 9d0d5e7; all five transfer stages passed; independent receipt review clean).
- [x] Task: Revoke the two temporary Sandbox tokens and remove their now-revoked environment secrets after successful validation; preserve environment protection settings (credential-disposition.json).
- [x] Task: Pass the unchanged provider checker and all protected receiving checks, including actual Codecov, then receive PR #142 normally (all protected checks and independent Codecov passed; received as 891a40a).
- [x] Task: Record default-branch Scorecard evidence and reconcile central #59 and genuinely superseded dependency candidates.

Publication and copy retain their actual tested-source identities; publication
is not replayed merely to change its source label. Container runtime and
protocol qualification remains distinct from build/metadata checks and the
broader #132/#154 work.

## Accepted receiving record: 2026-12-19

PR #142 was received as `891a40a3eb5f122de40eb648eb1732a588c21c07`, with the same tree as qualified candidate `4c03ab4`. [Central #59](https://github.com/edithatogo/repository-standards/issues/59) and [provider #153](https://github.com/edithatogo/osf-cli-go/issues/153) are completed. Every protected context and the actual Codecov app passed; the [default-branch Scorecard run](https://github.com/edithatogo/osf-cli-go/actions/runs/50474690100) measured 7.1/10 (previously 6.9). All nine provider claims have genuine current receipts. Both temporary Sandbox credentials were revoked. The distinct builder digest from #157 was subsequently received as `dc7ca5a`; the privacy caller from #148 as `47db49e`.

## Repository maintenance follow-through: 2026-12-19

Owner: existing PR #151 and issue #132. Preserve the separate #131 testing owner and #154 container/release boundary.

- [x] Task: Add canonical agent/contributor guidance and one portable, fail-fast core validator without formatting writes or CI race exemptions.
- [x] Task: Inherit the central Renovate preset, retain explicit manual receiving, and preserve the deliberate Go minimum independently from toolchain updates.
- [x] Task: Reconcile the original runner-audit proposal with current action pins, current provider receipts and the deployed privacy caller; keep the obsolete duplicate update-bot configuration out.
- [x] Task: Review the source and workflow assembly independently and preserve local resource failures and recovery provenance.
- [x] Task: Obtain fresh hosted validation of the assembled candidate, including the full race suite, required privacy gate, strict docs, lint, dependency review and actual Codecov (670062f5; CI 50481996739).
- [x] Task: Receive the existing PR normally and record its exact source/check identities for #132 (PR #151 received as 9f7b9584; operational release and recovery acceptance remain separate).

The [source review record](../../../docs/evidence/standards-followthrough-review-2026-12-19.md) describes the prepared candidate. It does not convert interrupted local compilations or the failed full-history privacy audit into passes.

## Phase 5: Deterministic testing follow-through (2026-12-19)

Owner: existing PR #155 and issue #131.

- [x] Task: Add fixed-seed property and metamorphic assertions for provider-qualified identities and native metadata, with synthetic offline inputs.
- [x] Task: Add bounded source mutation testing with pinned upstream Gremlins, explicit efficacy/coverage gates and retained nonempty reports; keep input fuzzing separately named.
- [x] Task: Add immutable actionlint execution and reconcile the seven fuzz target pins and artifact policy.
- [x] Task: Review the scope, exclusions, failure evidence and runtime budget; rerun targeted tests and source mutations after fixes (all protected checks and the real 31-mutant report passed on f20ed8ed).
- [x] Task: Receive current-head testing checks and the required introduced-change privacy gate (#155 received as 510134cb). The separate historical-audit reconciliation remains owned by central #611 and the receiving record in #131.

The completed #142 provider receipts and Go toolchain repair are inherited from
current master. This phase does not replay live validations or publish releases.

## Testing receiving record: 2026-12-19

PR #151 was received as `9f7b9584d16ecf0ae625c825f2a7133e3e0b9ee9` from tested head `670062f5`. PR #155 was received as `510134cb9367da6e993a6e2e076af11dab719643` from tested head `f20ed8ed`; its tree is `be1b40e01757853794eccc5008a89508a2167db7`. [CI 50482876651](https://github.com/edithatogo/osf-cli-go/actions/runs/50482876651) passed the full core, genuine source mutation, required introduced-change privacy and coverage. The independent Codecov app also passed. [Seven 30-second fuzz campaigns](https://github.com/edithatogo/osf-cli-go/actions/runs/50482876653) passed, with 4,853,653 executions in total. The downloaded mutation artifact contains 31 actual killed mutants, 100% efficacy/coverage, and no failure counters. Full-history privacy findings and future release operations are not inferred from these bounded testing results.
