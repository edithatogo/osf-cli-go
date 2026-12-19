# Phase 5 review: deterministic testing follow-through

## Track

- Track: repo-quality-automation_20260502.
- Phase: 5, existing PR #155 and issue #131.
- Date: 2026-12-19.
- Source boundary: the original #155 head `4cf914bde73b3e58c822c64f7ee637525c5f5080` was merged locally with master `dc7ca5a` as local merge `e80c981`. The executor disconnected before the new changes were committed. The recovery tree is reconstructed from immutable donor files and recorded edit inputs on master `47db49e1d7b655a5521b3fe17cce49ccb0b2b5ab`; it requires fresh hosted qualification. This document was added during recovery and has no earlier local-test claim.

## Implemented behavior

- Five fixed-seed generated properties run 2,048 cases with Go's standard library.
- Metamorphic relations cover identity representations, canonicalization, rejected component changes, decimal boundaries and native JSON representation preservation.
- Upstream Gremlins v0.9.2 performs genuine source mutation in the shared Zenodo identity parser, separately from the existing seven input-fuzz targets.
- The source-mutation gate is invoked inside required CI `test` and by the scheduled/manual workflow. It verifies a fixed upstream archive checksum, bounded execution, a nonempty report, exact scope, all-killed verdicts and 100% efficacy/coverage.
- actionlint v1.7.12 runs in existing required `golangci`; no new ruleset context or approval exception is introduced.
- The seven fuzz targets retain refreshed immutable action pins, source/compiler logs and failure corpora.
- [Applicability and exclusions](../../../docs/testing-quality.md) document the scoped mutation coverage and the reason distributed simulation is not applicable to the current CLI architecture.

## Local observations

These observations describe the pre-disconnection working files, not a completed qualification of the recovered tree:

- Targeted unit/seed tests passed for `internal/zenodoid`, `internal/repository`, `internal/zenodoapi` and `internal/zenodooai` with Go 1.27.5.
- An initial Gremlins run killed all 31 source mutants with no survivors, uncovered mutants, timeouts or operational errors. The first report write failed because its parent directory did not exist.
- A subsequent run produced a real JSON report with 31/31 killed, 100% efficacy and 100% mutant coverage in 10.545 seconds. The shell wrapper then failed because its first report parser used the wrong upstream field name. The parser was corrected from `mutants` to `mutations`.
- The corrected report gate accepted that genuine report and rejected six deliberately invalid variants: empty inventory, survivor despite perfect summary counts, skipped/incomplete inventory, foreign package, inconsistent counts and an unverified baseline.
- Later local reruns retained operational failures after Go linker processes were killed. The gate failed as intended; these runs are not accepted results. The final retry was interrupted by the executor going offline.
- Local actionlint and Bash syntax checks passed before disconnection. Workflow assembly and this recovered source still require current hosted checks.
- No live provider operations, credentials or release actions were used.

## Anti-stub evidence

- `go run ./tools/checkstubs`: passed inside mandatory hosted `test` on qualified head `f20ed8ed`; the earlier pre-disconnection results remain historical.
- Production code changes in this phase: none.
- The source mutation engine is the pinned upstream executable, not a placeholder or custom mutation simulator.
- Historical phase-4 results remain historical and do not satisfy current-tree acceptance.

## Review and receiving checklist

- [x] Independently review the recovered exact file contents and apply safe fixes; preserve the portable core, five short fuzz checks and existing standards controls during integration.
- [x] Run the required current-head tests, race/vet/contracts, anti-stub, workflow lint and source mutation gate through protected CI (50482876651 and the accompanying protected checks).
- [x] Inspect the retained nonempty source-mutation report and seven current fuzz campaign results; independently verify the downloaded mutation ZIP and exact source tree.
- [x] Verify the required introduced-change privacy gate: zero secrets, zero blocking PII findings, six advisories, 19/19 selected files scanned. This record makes no full-audit clearance claim.
- [x] Confirm strict documentation and dependency/vulnerability checks and receive the testing source normally. The separate historical privacy audit is reconciled through central #611 and the final receiving record in #131.

The optional `conductor-review` skill was not found in the available skill catalog
or local skill files. Review must follow the repository's review-fix-rerun protocol
and the independent source review, without claiming an unavailable command ran.

## Status

- Completion claim: offline-tested and received through PR #155 as `510134cb9367da6e993a6e2e076af11dab719643`; protected hosted checks accepted exact candidate `f20ed8ed7449e42f6d1901adf3723c9c0d68a541`.
- Residual limits: mutation coverage is intentionally one shared parser; fuzzing is bounded; the separate full-history privacy audit and real release acceptance retain their own evidence requirements. Earlier local memory failures remain recorded.
- Next phase: complete the separate shared privacy reception and container/release work, retaining source-specific evidence.

## Protected receiving evidence

[CI 50482876651](https://github.com/edithatogo/osf-cli-go/actions/runs/50482876651) and all nine protected contexts passed on `f20ed8ed`. The independent Codecov app passed separately. The tested checkout `b886de4ece00fc14863c3b2ac6f446c4419f517c` and receiving commit have the same tree `be1b40e01757853794eccc5008a89508a2167db7`.

Mutation artifact `17307906985` was downloaded and verified against SHA-256 `c21123302c898a0cbd9873fbd40665ced17309cab37c2dd2a2b59bce8d472d43`. It contains `environment.txt`, `mutation.json` and `mutation.log`, with Go 1.27.5 and Gremlins 0.9.2. All 31 actual mutants were killed; the baseline was verified; all timeout/error/flaky/skipped/uncovered/survivor counters were zero. Both metrics were 100%.

[All seven fuzz jobs](https://github.com/edithatogo/osf-cli-go/actions/runs/50482876653) replayed their seeds and passed their 30-second campaigns with two workers, retaining seven source-bound artifacts. They reported 4,853,653 executions in total. The hosted ShellCheck SC2129 failure in the coverage-summary writer was repaired by grouping the same writes; actionlint with ShellCheck and the subsequent hosted lint passed. No threshold or detector rule was weakened.
