# Phase 4 Review: Container publication and runtime qualification

## Scope and source

- Date: 2026-12-19 (Australia/Brisbane).
- Owner: existing PR #154; quality/runtime follow-through remains tracked in #132.
- Candidate baseline: `47db49e1d7b655a5521b3fe17cce49ccb0b2b5ab`.
- Historical original PR #154 head: `4edcd7952c188dc46a4d11c1d87bb0ed1e1d0494`.
- Receiving integration must preserve the subsequently received #151 runner
  hardening, portable validation and privacy gate, plus #155 source-mutation and
  property/fuzz work. No existing required check is removed or renamed.

## Findings and repairs

The original candidate gated `release-security.yml`, but `mcp-registry.yml`
independently built and pushed the same release tags on the same event. That
sibling publisher could replace the scanned image. Registration is now a
reusable-only workflow with no build or independent trigger. Release-security
is the sole tag/manual owner and calls registration only after successful
preflight, build, enforced scan and promotion.

The preflight reads the current descriptor version, validates its selected tag,
OCI package and stdio transport, and retains the exact source identity before
any registry write. Candidate and platform digests are immutable. Promotion
targets are constrained before signing; prereleases cannot move `latest`.
Cosign verification requires both the GitHub Actions issuer and exact trusted
release workflow/tag identity. Registration independently checks the descriptor
tag and that signature on the same parent digest. Current qualified action pins
and the publisher archive digest are preserved.

Independent review found that the inherited duplicate-version path accepted a
failed registry publish without comparing the existing descriptor, then wrote a
receipt implying that the current descriptor was registered. The repaired path
now preserves the diagnostic log and fails without a registration receipt. Any
existing version requires reviewed recovery against its actual registry entry.

The existing CI container job now runs its built local image, addressed by image
ID, with the existing MCP SDK client. It checks both supported protocol profiles,
server version, all 23 frozen tool names/property sets and both local capability
descriptors. Network access is disabled; no provider API call, credential or
registry publication is involved. The numeric nonroot user, read-only root,
capability removal, no-new-privileges setting, absent mounts, memory/CPU/process
limits and stdin-close behavior are checked before starting. Clean exit and
owned-container cleanup are required.

The required `test` job has both `needs: mcp-container-build` and `if: always()`.
Its initial result guard rejects failure, cancellation, skip and missing results.
This prevents an unsuccessful dependency from yielding an acceptable skipped
required context. The receiving integration must retain this guard before core
validation, with runner hardening applied before commands.

## Executed focused checks

- Python identity/target policy: eight unittest methods, including branch/wrong
  tag, source, descriptor, target repository, duplicate/missing tag and prerelease
  channel failures, passed locally.
- `go test ./tools/checkmcpcontainer`: passed with Go 1.27.5. Tests reject mutable
  image references before Docker, discovery/property drift and unsafe runtime
  configurations. The production helper compiles against the pinned SDK v1.9.1.
- Actionlint 1.7.12: changed CI, release, registry, advisory and monitor workflows
  passed locally. The SDK helper is gofmt-clean.
- Anti-stub, Conductor review, registry and release-contract checks passed.
  The actual dependency guard returned zero for success and nonzero for failure,
  cancellation, skip and a missing result. This verifies the shell boundary; no
  failing hosted job was artificially injected. `git diff --check` passed.
  No full current-candidate suite or hosted pass is inferred from targeted checks.

## Review and acceptance boundaries

Independent source review is clean after the duplicate-publication receipt fix.
The reviewer checked sole ownership, exact digest/signature boundaries, Docker
stdin shutdown against the Docker CLI and pinned MCP SDK implementations, and
required-check failure propagation. The review also checked the explicit CLI
diagnostic error handling. It does not claim executed Docker or release results.

The execution environment recovered sufficiently for focused source checks, but
has no Docker executable. Actual OCI inventory and MCP container runtime results
remain pending on the hosted receiving commit. Historical advisory scan results
are not reused as current evidence. An advisory Grype pass does not prove the
critical release gate passes.

No new tag, release dispatch, registry write, signature or promotion has been
performed for this repair. Production release qualification remains open until
separately authorized and supported by its actual artifacts. Historical tags
retain their historical workflow code. Downloadable binary/MCPB/ZIP provenance
is separate and is not established by container signatures.

## Status

- Completion claim: implemented with focused local checks; hosted runtime and
  receiving checks pending.
- Publication claim: none.
- Next step: finish independent review, receive the existing PR through all
  unchanged protected checks, and inspect its actual OCI/runtime artifacts.

## Initial actual hosted runtime evidence

[CI 50483763651](https://github.com/edithatogo/osf-cli-go/actions/runs/50483763651), job `155771274595`, passed the actual container runtime on head `b3c56d1d6e8733b3818159c18d3a413b59b9d741`. Its checkout `ce4a7e0ca9725384a928a59fb0f7e966e9f766e4` has the same tree `79d39ac0c7ae407757d07f98a7ffd2aa35083eca`. The downloaded 679-byte artifact `17308525347` matches SHA-256 `45db7eba736868c72b1d59810be91b7e7f1e543311d881e64e3e6aca63284533`.

Both supported profiles passed with 23 tools, OSF/Zenodo local descriptors, user 65532:65532, no network, read-only root, no mounts, dropped capabilities, no-new-privileges and the required resource limits. Both containers exited with status 0 without OOM and were removed. This is actual PR-image evidence, not a release receipt. Hosted lint subsequently identified only a capitalized error message; its wording was normalized before the final composition.

The final composition also includes reviewed downloadable-artifact provenance source and its complete-inventory helper. Focused helper tests and ShellCheck-backed actionlint passed. Actual attestations and publication remain pending their separately authorized release, and the combined PR requires fresh hosted checks.
