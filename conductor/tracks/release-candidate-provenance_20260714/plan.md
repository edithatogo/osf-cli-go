# Implementation Plan

## Phase 1: Candidate build

- [x] Task: Select and tag an immutable release candidate commit. (5a1004c)
- [x] Task: Generate all binary, container, MCPB, plugin, checksum, SBOM, and provenance outputs. (5a1004c)
- [x] Task: Conductor - User Manual Verification 'Candidate build' (Protocol in workflow.md) (5a1004c)

## Phase 2: Independent verification

- [x] Task: Verify signatures, attestations, checksums, SBOMs, OCI digests, and package contents in a clean environment. (5a1004c)
- [x] Task: Validate supported-platform installation and dynamic versioning. (5a1004c)
- [x] Task: Review workflow permissions, pinned actions, artifact retention, and release metadata. (5a1004c)
- [x] Task: Conductor - User Manual Verification 'Independent verification' (Protocol in workflow.md) (5a1004c)

## Phase 3: Launch decision

- [x] Task: Publish dated evidence and update the release checklist and launch review. (5a1004c)
- [x] Task: Block the v1.0 tag until every required verification passes or has an explicit decision. (5a1004c)
- [x] Task: Conductor - User Manual Verification 'Launch decision' (Protocol in workflow.md) (5a1004c)

## Phase 4: Container publication boundary and runtime qualification — 2026-12-19

Owner: existing PR #154, following the runtime gap retained by #132. Historical
phase evidence above remains bound to its original source and release.

- [~] Task: Make `release-security.yml` the sole tag/manual container publisher, with descriptor/tag preflight, immutable child scanning, verified Cosign identity, unchanged-digest promotion and reusable-only registry registration. Source implemented; receiving qualification remains pending.
- [~] Task: Exercise the actual locally built image with the existing MCP SDK under network-disabled, nonroot, read-only and resource-bounded Docker settings; require both protocol profiles and the frozen 23-tool contract. The initial actual hosted Docker execution passed on b3c56d1 in run 50483763651; the final assembled candidate still requires its fresh protected checks.
- [x] Task: Preserve the current action/image pins and the verified MCP publisher archive digest; retain original #154 advisory archive and released-image monitoring semantics without adding an architecture.
- [~] Task: Complete the independent source review and the required receiving checks; attach actual current-head OCI/runtime artifacts and retain all failed attempts. Independent source review is clean after the duplicate-registry receipt repair; hosted receiving checks remain pending.
- [ ] Task: Qualify any future release only after separate release authorization, with actual scan, signature, promotion and registry receipts. No release or registry publication is part of this source repair.

See `phase-4-review.md` for executed focused checks, limitations and the required
CI dependency failure guard. The existing required `test` context must use
`always()` and explicitly fail unless container qualification succeeded; a bare
dependency would allow an unacceptable skipped required job.

## Downloadable artifact provenance follow-through — 2026-12-19

- [x] Task: Implement official SHA-pinned build-provenance attestations for the exact 37-file release, three standalone MCPB files and 15 plugin archives, with tag/source binding, checksum rechecks and narrowly scoped permissions.
- [x] Task: Add meaningful complete-inventory and rejection tests, independently review the helper and all three workflows, and preserve the required tagged installation check before publication.
- [ ] Task: Obtain fresh protected hosted checks for the complete existing PR #154 and receive it normally; actual release attestations remain a separate authorized operation.
- [ ] Task: At a separately authorized release, retain actual subject/bundle/source identities and independently verify the downloaded artifacts before claiming Signed-Releases acceptance.

See [artifact provenance](../../../docs/artifact-provenance.md). No release was created to qualify this source change.
