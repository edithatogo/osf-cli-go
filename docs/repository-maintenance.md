# Repository maintenance

The repository keeps its own Go and provider contracts while inheriting central
maintenance policy. [AGENTS.md](https://github.com/edithatogo/osf-cli-go/blob/master/AGENTS.md) is the canonical agent context;
[CONTRIBUTING.md](https://github.com/edithatogo/osf-cli-go/blob/master/CONTRIBUTING.md) and [SECURITY.md](https://github.com/edithatogo/osf-cli-go/blob/master/SECURITY.md) describe
validation and private disclosure. `go run ./tools/check` runs the portable core
without formatting writes or live provider operations.

## Dependency ownership

`renovate.json` inherits `github>edithatogo/renovate-config`. The central preset
was reviewed at [c16e72d](https://github.com/edithatogo/renovate-config/commit/c16e72dbc29f0df4a06b2ea7094ebb5e3b539970).
The preset supplies its update schedule, release-age policy, vulnerability alerts
and shared grouping. The repository retains these justified overrides:

- Only Go modules, GitHub Actions and Dockerfiles are enabled because these are
  the dependency-bearing inputs in this repository.
- Actions use immutable SHAs; indirect Go module updates stay grouped. Go module
  range updates retain the existing `bump` strategy and ten-PR concurrency limit.
- All three enabled managers retain manual receiving. The final package rule
  explicitly overrides the preset's digest/pin/patch auto-merge rule; a top-level
  `automerge: false` alone would not override that package rule.
- Renovate does not raise the Go language minimum. `go 1.26.0` is the current
  compatibility contract, while `toolchain go1.27.5` may receive compiler updates.
  A supported-minimum change needs a separate compatibility decision.

[Dashboard #143](https://github.com/edithatogo/osf-cli-go/issues/143) and actual
received candidates establish that hosted Renovate is active. There is no local
Dependabot version-update configuration; none is added. Provider health, inherited
configuration and each new candidate still need their own current evidence.

## Protection and recovery

The dated [configuration observation](evidence/repository-standards-2026-12-19.json)
records active ruleset 18803733: zero mandatory approving reviews, strict status
checks, conversation resolution, linear history and no force-push/deletion or
bypass actors. It is a read-only observation of the live configuration, not a
claim that an emergency bypass was exercised.

If a candidate fails, retain its failure evidence and repair or revert the source
through the existing PR, then obtain fresh checks on the current head and base.
If already received source is wrong, prepare an ordinary revert PR; verify the
reverted files and required checks before receiving it. Do not disable a gate,
alter a successful status, force-push `master`, or claim that a local test replaces
the service's verdict.

If GitHub's settings or external service availability prevents ordinary recovery,
record the observed denial, affected source, issue and owner. Any emergency policy
change needs separate owner authority, a precise pre-change snapshot, restoration
steps and readback. This continuation neither adds an owner bypass nor claims a
live protection rollback. The applicable central
[enforcement and recovery contract](https://github.com/edithatogo/repository-standards/blob/d12fd1ad4113a3307bf91b8b4e24af627e699518/docs/enforcement-policy-standard.md)
is reused by reference; there is no copied local policy engine.

## Acceptance boundaries

The source work for [#132](https://github.com/edithatogo/osf-cli-go/issues/132) does
not itself close the remaining operational acceptance:

| Capability | Required evidence |
| --- | --- |
| Maintenance source | PR #151 received as `9f7b9584` after all protected contexts and independent Codecov passed; PR #155 adds the received deterministic testing gates |
| Container runtime and protocol | The required `test` job depends on successful isolated image qualification: two MCP protocol profiles, the frozen 23-tool contract, local capabilities, shutdown and cleanup; retain the actual current-source runtime artifact |
| Container vulnerability gate | Existing [PR #154](https://github.com/edithatogo/osf-cli-go/pull/154) retains its advisory input scan and separate enforcement/signing/promotion acceptance |
| Downloadable binary/MCPB/ZIP provenance | The [artifact provenance implementation](artifact-provenance.md) validates exact subject inventories and bytes before attestation/upload; actual signed release subjects and independent downloaded-file verification remain required |
| Owner emergency recovery | Separately authorized setting-change and restoration readback; no live drill or bypass is claimed |
| Offline security runner | Existing [PR #149](https://github.com/edithatogo/osf-cli-go/pull/149) remains gated on its isolated runner/image/model and real scanner qualification |

PR #151 carries the pinned audit-mode runner action across its current workflow
jobs and a SHA-pinned local Gitleaks hook. The action supports Linux, macOS and
Windows [public GitHub-hosted runners](https://github.com/step-security/harden-runner/blob/1d88384fd173af6ecb012dfd0264a306b711241a/README.md).
Its historical competing Dependabot schedule is removed because Renovate is
already healthy. A configured local hook is not installed in existing clones.
Current-head hosted checks qualify the active PR jobs; release-only jobs retain
their separate operational acceptance.

Introduced privacy and secret findings are blocking steps in the existing required
`test` job, using the immutable central action. The standalone privacy workflow
retains weekly/manual full audits. The [19 December full audit](https://github.com/edithatogo/osf-cli-go/actions/runs/50479678036)
remains failed: five generic-key matches were traced to two package-path references,
two synthetic local test fixtures and one derived idempotency identifier. The exact
reviews in [central #611](https://github.com/edithatogo/repository-standards/pull/611)
were received as `a0f13890bf1dc6e1a5b197fb33e8415eddbb5cf8` after canonical policy,
CodeQL, behavioral checks, the full shared action canary, the actual five-identity
source replay and both image qualifications passed. Both consumer callers now pin
that received source. The standalone caller explicitly requests full mode; current
consumer checks and the new full-ref audit are recorded in [#131](https://github.com/edithatogo/osf-cli-go/issues/131);
no consumer ignore or historical rewrite is introduced. Presidio reported
zero blocking findings, 34 advisories, and two explicit coverage gaps (a binary
logo and a submodule). Those observations are not a complete privacy clearance.

Dependency review is a PR comparison at v5.0.1. Its unsupported schedule/manual
invocations are removed rather than supplying meaningless equal base/head refs.
Weekly `govulncheck` remains the dependency-vulnerability audit. Dependency review
writes its normal job summary without requesting PR-comment write permission.

No release, image promotion, production provider call, or protection change is
needed for the source validation above. The central
[SLSA verification contract](https://github.com/edithatogo/repository-standards/blob/d12fd1ad4113a3307bf91b8b4e24af627e699518/managed-files/templates/slsa-verification.yml)
is available for later release qualification; it is not a provenance generator
and is not invoked on unsigned local build outputs.
