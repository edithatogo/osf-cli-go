# Scorecard remediation: 18 December 2026

This is the decision log for
[repository-standards#59](https://github.com/edithatogo/repository-standards/issues/59).
The existing [PR #142](https://github.com/edithatogo/osf-cli-go/pull/142) receives
these changes with its Go, container and Actions dependency cohort. Source
implementation does not complete the required checks or the provider evidence
gate owned by [#153](https://github.com/edithatogo/osf-cli-go/issues/153).

## Measurement and source identity

The [live API](https://api.securityscorecards.dev/projects/github.com/edithatogo/osf-cli-go)
returned **6.9/10**, report date `2026-12-14T21:34:50Z`, on default-branch commit
`61627dbbc358b99292cf1b1d7a291aa316361c3c`. The scanner identifies itself as
Scorecard `v5.5.0`, commit `c395761df6afe1a69e476bc60a013a94bcbc153f`.
The corresponding [scheduled run](https://github.com/edithatogo/osf-cli-go/actions/runs/49398534514)
succeeded. Two successful API reads returned that same snapshot; fetching a
published snapshot is not a new scan of this candidate.

The [single baseline receipt](evidence/scorecard-2026-12-18.json) retains the
unmodified report, retrieval attempts, protection observation and remediation
decisions. Its baseline is distinct from receiving-candidate parent
`f42560dbe441c2ff07b14a4d58e51fa6e1d14b15`. Subsequent receiving observations and
actual deltas belong in the linked issue and run artifacts. No numeric
improvement is claimed before it is measured.

| Check | Baseline | Disposition |
| --- | ---: | --- |
| Token-Permissions | 9 | Fix workflow-level CodeQL write scope; preserve necessary publishing permissions. |
| Signed-Releases | 0 | Future binary provenance remains a release task; existing image signatures do not cover downloadable binaries. |
| SAST | 9 | Preserve CodeQL on pushes, PRs and schedule; the report found 29/30 historical commits checked. |
| Branch-Protection | 4 | Preserve the observed ruleset and zero required human approvals. |
| Code-Review | 0 | Retain the solo-maintainer model and automated checks. |
| Contributors | 3 | Do not manufacture contributors to change a metric. |
| Maintained | 0 | Repair and receive useful work; do not create activity-only commits. |
| CII-Best-Practices | 0 | Do not claim a badge without a repository-specific assessment. |
| Security-Policy, Dependency-Update-Tool, Dangerous-Workflow, Binary-Artifacts, Pinned-Dependencies, Vulnerabilities, Packaging, License, Fuzzing, CI-Tests | 10 each | Preserve existing controls; a Scorecard score does not replace current vulnerability scans or receiving tests. |

## Three proportionate repairs

The repository maintainer owns all three repairs through PR #142. They add no
paid service, credentials, required reviewer, fuzzing platform or packaging
system.

### 1. Scope workflow authority to the job that needs it

`codeql.yml` keeps a read-only workflow default and grants `security-events: write`
and `actions: read` only to `analyze`. `ci.yml` grants OIDC permission
only to its existing Codecov-consuming jobs. Checkouts in the changed CI,
CodeQL and registry workflows disable credential persistence.

The release asset upload job still needs `contents: write`. Registry, Pages,
CodeQL, Scorecard and Codecov permissions stay with their respective jobs.
Removing necessary permission to improve a score would break the intended
control. A remaining Scorecard diagnostic on the tag-only release uploader is
therefore a documented residual, not a reason to weaken release validation.

### 2. Verify the MCP publisher before using it

`mcp-registry.yml` replaces the moving `releases/latest` archive and piped
extraction with upstream release `v1.8.37`, archive
`mcp-publisher_linux_amd64.tar.gz`, SHA-256:

```text
b02fb3df0a3ae35a1ebcf66cf64f367890360ac7a143c8a2a597f541586be4e4
```

The digest was independently obtained from the
[exact upstream release metadata](https://api.github.com/repos/modelcontextprotocol/registry/releases/tags/v1.8.37).
The installer is designed to fail on HTTPS download errors or checksum
mismatches before extraction. It installs the verified executable in a
job-specific temporary directory without `sudo`. The publisher's `server.json`
preflight precedes registry authentication and image publication, avoiding
publication before a failed preflight. This is a registry schema/semantic
validation request: the pinned publisher sends the public descriptor to the
registry's `/v0/validate` endpoint without publishing it. It is not an offline
check ([upstream implementation](https://github.com/modelcontextprotocol/registry/blob/v1.8.37/cmd/publisher/commands/validate.go)).

For a future version, update version and independently verified digest together;
review the upstream release and rerun installer checks and registry validation.
A version-only change
must fail checksum verification. This repair addresses an actual tool-download
risk even though the baseline Pinned-Dependencies check scored 10.

### 3. Keep attributable Scorecard evidence

`scorecard.yml` retains a single artifact named with `github.sha`, run ID and
attempt. It contains `results.sarif` and, when the pinned action produces it,
`results.json`, for 30 days. The artifact's source identity is the workflow
execution ref; the embedded report's repository commit remains the identity of
what was assessed. In particular, a PR execution ref must not be described as
a received default-branch result.

The public API publication input is true only for non-PR execution on the
repository's default branch. The required PR analysis and SARIF upload remain.
The job contains only actions permitted by the
[pinned Scorecard publishing contract](https://github.com/ossf/scorecard-action/blob/2d1146689b8cda280b9bc96326124645441f03bc/README.md#workflow-restrictions),
with no added shell step, environment block or second scanner run.

## Solo-maintainer and release decisions

[Ruleset 18803733](https://github.com/edithatogo/osf-cli-go/rules/18803733)
is active on `master`: PRs, conversation resolution, linear history, strict
required checks, no deletion, no force push and no bypass actors. Required
approving reviews are zero; CODEOWNERS and last-push approvals are not required.
These settings are retained. This record does not dismiss a security alert or
extend any exception approved for another repository.

Required contexts are `test`, `golangci`, `govulncheck`, `build`, `Analyze Go`,
`CodeQL`, `Scorecard analysis`, `dependency-review` and `codecov/patch`.

The unsigned downloadable releases in the baseline remain unsigned. The existing
container workflow's Cosign signatures, SBOM and provenance cover its images,
not those binary/MCPB/ZIP assets. Public executable distribution warrants a
bounded provenance review before the next authorised binary release, tracked
with the existing security/release work in [#132](https://github.com/edithatogo/osf-cli-go/issues/132).
This maintenance patch does not publish a release, replace historical assets or
claim that signature verification has passed. It does not add another signing
service while release readiness is blocked by #153.

Fuzzing and packaging already score 10. The separate bounded-fuzz candidate
[#155](https://github.com/edithatogo/osf-cli-go/pull/155) and container-promotion
candidate [#154](https://github.com/edithatogo/osf-cli-go/pull/154) retain their own
acceptance and ownership. Neither is silently completed by this work.

## Verification and closure

### Continuation on 19 December 2026

The existing receiver now includes source `81fcd309`, which preserves failed
provider-validation receipts, records uncertain publication for inspection, and
retains artifacts separately for each run attempt. Independent source review and
the complete offline test/race/fuzz/vet/build suite passed. The compact
[offline receipt](evidence/provider-validation-2026-12-19/offline-validation.json)
binds results to that immutable source. Coverage was measured locally at 76.8%;
this does not substitute for the required hosted Codecov context.

All nine claims now have genuine current receipts. The initial credential-absence
observation is historical: authorised scoped credentials were supplied for the
two Sandbox environments and revoked after validation. In
[run 50471499136](https://github.com/edithatogo/osf-cli-go/actions/runs/50471499136)
on source `4201abc`, publication and copy passed and their claims were renewed
from the unchanged original artifacts. Publication retained record 667120 and
discarded its version draft; copy deleted its unpublished draft.

The initial transfer created and uploaded successfully, then failed because the
Sandbox API redirected its download to a separate CERN host. Cleanup passed.
A separately reviewed download-only redirect and signed-query redaction repair
is documented in the
[repair record](evidence/provider-validation-2026-12-19/download-redirect-repair.md).
On repaired source `9d0d5e799d5d8d8d628641bd3eae2b2916cdee07`,
[run 50473515171](https://github.com/edithatogo/osf-cli-go/actions/runs/50473515171)
passed creation, upload, verified download, resumed download and draft deletion.
Its original artifact and source identity were independently reviewed before
renewing the transfer claim. Publication and copy were skipped in this retry.
Both live runs retain their overall failure from then-stale offline reports;
the successful live jobs are assessed separately.

The final manifest passes the unchanged provider checker and renders the
[standard report](multi-provider-validation-report.md). Full local checks on
the repaired source passed 802 test events, the race suite, vet and contracts,
with 77.0% statement coverage. The two temporary tokens were revoked and their
GitHub environment secrets removed; existing wait timers and protections were
preserved. Protected receiving checks, including actual Codecov, remain open.

The [phase review](https://github.com/edithatogo/osf-cli-go/blob/renovate/github-actions/conductor/tracks/repo-quality-automation_20260502/provider-renewal-review-20261219.md)
and [operator handoff](https://github.com/edithatogo/osf-cli-go/blob/renovate/github-actions/conductor/tracks/repo-quality-automation_20260502/provider-revalidation-handoff-20261219.md)
record the completed source work and exact next steps. Numeric default-branch
Scorecard improvement and complete receiving acceptance remain unmeasured.

### Initial and receiving observations

The exact parent of these repairs already passed hosted vulnerability scanning,
CodeQL, lint, dependency review, Scorecard, documentation and container build.
Its [test job](https://github.com/edithatogo/osf-cli-go/actions/runs/49941934336/job/153931927640)
failed the provider-evidence freshness rule and skipped dependent coverage.
Those historical successes are not acceptance for changed bytes.

The first local attempt on that parent used checksum-verified Go 1.27.5 and
actionlint 1.7.12. Formatting, unit tests and baseline workflow lint completed.
The execution environment went offline during race compilation. Race, vet,
anti-stub, contract, publisher-install and final-workflow results from that
attempt remain unverified. The publisher digest above is verified upstream
metadata; it is not a claim that the executable was locally downloaded or run.

Further review evidence is recorded in
[the phase review](https://github.com/edithatogo/osf-cli-go/blob/renovate/github-actions/conductor/tracks/repo-quality-automation_20260502/scorecard-review-20261218.md)
and the receiving PR. Run `make check` with the module's preferred Go toolchain,
actionlint on the workflows, and the publisher install/validation checks.
Preserve the full `make check` failure if the provider gate is still stale;
do not redact it from an otherwise successful unit/race/vet summary.

Close central #59 only after:

1. PR #142 is received through every existing required context and any
   outstanding review state is reconciled through the normal process.
2. #153 has fresh authorised evidence, rather than newly dated old claims.
3. The default-branch Scorecard run succeeds and its artifact is linked.
4. Changed checks have observed before/after results. If the API still returns
   an older source, record dated retries and the actual source/run identities,
   retain unknown deltas and explain the deferred public snapshot.
5. The residual decisions above and related-issue dispositions are linked.

Keep the broader hardening issues #131/#132/#133 and estate parent
[repository-standards#54](https://github.com/edithatogo/repository-standards/issues/54)
open for their remaining acceptance. Central #48 is already superseded by #59;
the Renovate dashboard #143 stays bot-managed. Source dependency PRs remain
open until their changes are actually received through #142.
