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

- Current recovered-tree `go run ./tools/checkstubs`: not yet run; mandatory hosted `test` remains the admission gate.
- Production code changes in this phase: none.
- The source mutation engine is the pinned upstream executable, not a placeholder or custom mutation simulator.
- Historical phase-4 results remain historical and do not satisfy current-tree acceptance.

## Review and receiving checklist

- [x] Independently review the recovered exact file contents and apply safe fixes; preserve the portable core, five short fuzz checks and existing standards controls during integration.
- [ ] Run the required current-head tests, race/vet/contracts, anti-stub, workflow lint and source mutation gate through protected CI.
- [ ] Inspect the retained nonempty source-mutation report and seven current fuzz campaign results.
- [ ] Verify the current privacy/secret-scanning gate, with separate full-audit evidence where claimed.
- [ ] Confirm strict documentation and dependency/vulnerability checks, then reconcile #131 only after genuine acceptance.

The optional `conductor-review` skill was not found in the available skill catalog
or local skill files. Review must follow the repository's review-fix-rerun protocol
and the independent source review, without claiming an unavailable command ran.

## Status

- Completion claim: withheld pending recovered-tree anti-stub and all protected hosted checks; source implementation is prepared.
- Residual risks: recovered bytes have not yet been re-executed; local memory/resource failures require genuine hosted results; mutation coverage is intentionally one shared parser, not the whole repository.
- Next phase: receive through the existing #155 branch and protected contexts; retain failures and fresh artifacts with their exact source identities.
