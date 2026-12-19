# Repository maintenance source review — 19 December 2026

## Scope and ownership

This is the source and integration checkpoint for existing PR #151 and issue #132. It incorporates the original pinned runner audit and local secret hook, current dependency/provider repairs, canonical guidance, central Renovate policy and a single portable core validator. Existing #155 owns the additional testing techniques, #154 the container release gate, and #149 the isolated offline runner.

## Reviewed behavior

- The portable validator rejects formatting drift without rewriting source, propagates every command failure, runs unit/race tests, vet, seven contract tools, five short fuzz campaigns, compatibility and fresh coverage. CI rejects its explicit local-only race exemption.
- PowerShell checks native exit codes; Make invokes the same validator. The required CI `test` job invokes it and then the pinned privacy action with full-history, non-persisted checkout credentials.
- Renovate inherits the central preset while a final local rule preserves manual receiving. The language-minimum rule applies only to the `golang` dependency type, so preferred toolchain and module updates remain enabled.
- Twenty-six runner audit steps retain the reviewed upstream pin. Existing updated action pins and job names are preserved. The obsolete competing Dependabot schedule is absent; the new local Gitleaks hook uses the verified v8.30.1 commit.
- Dependency review uses verified v5.0.1, retains its moderate-severity rejection policy, runs for valid PR comparisons and uses the job summary without PR-comment write permission. Weekly vulnerability scans remain enabled.
- Independent source and assembled-workflow review found no blocking integration regression. The ordinary PR path does not activate release publishers or provider writes.

## Observed local evidence and recovery

The new validator's unit regressions, vet and actual negative probes passed. The probes demonstrated that formatting rejection did not alter the fixture and that CI rejected the race exemption before executing gates. Static Renovate rule-order and changed-document link checks passed.

Two full local attempts passed unit tests but were stopped by a killed MCP SDK race compiler. A later explicitly incomplete local-only attempt also encountered killed linkers. These outcomes are failures, not a full core pass. The executor subsequently disconnected.

The eleven maintenance files were recovered from retained edit inputs and immutable GitHub base files into unreferenced tree `0bd5bf7adce1055c1990eae2826a17a06ed0b68c`. Eight files matched retained prior local hashes. Three final documentation files were reconstructed from exact retained edits without a claim that unavailable final local hashes matched. PowerShell uses canonical LF Git bytes and the existing checkout attribute restores CRLF. All recovered blobs were read back and verified against the submitted bytes. Root then reviewed and assembled the workflows into tree `179de9bf0951e33b4c3ff671b1b1b5e1541d7046`; this checkpoint additionally reconciles the completed #59 plan and documents these boundaries.

## Anti-stub and receiving acceptance

No current assembled-tree anti-stub, actionlint, MkDocs or full Go pass is claimed from the interrupted executor. The existing protected hosted checks must validate the exact candidate, including the full race suite, actual privacy enforcement and independent Codecov acceptance. This is a preparation checkpoint, not a completed Conductor phase exit. Final acceptance belongs to the exact receiving checks recorded in PR #151 and issue #132.

## Full-audit disposition

The [full-history privacy run](https://github.com/edithatogo/osf-cli-go/actions/runs/50479678036) is retained as failed. Independent provenance review traced its five generic-key matches to known noncredential source content; no matched values are reproduced here. The central policy requires narrow reviewed handling with nearby real-positive tests, a canary and a new consumer pin. No ignore file, broad fixture exclusion, history rewrite or credential revocation was used. The 34 Presidio advisories and two nontext/submodule coverage gaps remain explicitly distinguished from its zero blocking findings.

## Residual operational scope

Actual downloadable-asset provenance, container runtime/protocol and promotion qualification, the isolated offline runner, and any owner-authorized emergency setting-change drill retain their existing acceptance. No image, release, provider operation, protection change or paid runner is part of this checkpoint.

## Completed protected receiving

The final candidate `670062f52e1e8b9b1a935b95ec1c9372dca508a7` passed every required context and the independent Codecov app. [CI 50481996739](https://github.com/edithatogo/osf-cli-go/actions/runs/50481996739) ran Go 1.27.5, the full unit/race suite, vet, all seven contracts, five short fuzz campaigns, compatibility and fresh coverage. Introduced-change privacy had zero blocking findings and one advisory across 29/29 selected files. The actual MCP container build passed; runtime protocol qualification was still a separate follow-through at this checkpoint.

Hosted lint found ignored progress-writer errors and deprecated `runtime.GOROOT` use. The corrected command propagates writer errors and resolves the repository-selected toolchain with `go env GOROOT`, requiring an absolute root and using its paired Go/gofmt executables. After the fixes, all protected checks passed. PR #151 was received normally as `9f7b9584d16ecf0ae625c825f2a7133e3e0b9ee9`; receiving and tested trees both equal `aaeb8140efd5ed4317b517a27709c0146f2f3830`. There were no unresolved threads, protection changes or bypasses.
