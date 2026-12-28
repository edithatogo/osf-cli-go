# Deterministic testing and CI acceptance

Issue [#131](https://github.com/edithatogo/osf-cli-go/issues/131) is implemented
through the existing testing PR #155 and privacy caller #148. The checks below
use synthetic local data. They do not contact OSF or Zenodo or qualify a release.

## Applicability and gates

| Technique | Repository application and acceptance |
| --- | --- |
| Unit, contract and race tests | Existing package suites exercise CLI/MCP contracts, provider adapters, limits, failure injection and compensation. The required `test` context runs them. |
| Property-based tests | Five `testing/quick` properties replay 2,048 generated cases from checked-in seeds. They exercise provider-qualified round trips, decimal identities, rejection of changed identity components, byte isolation and lossless JSON envelopes. Every case must pass in ordinary unit tests. |
| Metamorphic tests | Equivalent native/qualified/production/Sandbox representations must preserve the identifier; repeated normalization must be idempotent. Non-decimal insertions and changes to origin, kind or URL components must be rejected. JSON indentation and surrounding whitespace may preserve decoded meaning while each original byte representation remains unchanged. |
| Source mutation testing | Gremlins v0.9.2 changes operators in `internal/zenodoid`, the identity parser shared by CLI and MCP. Both efficacy and mutant coverage must be 100%. An independent report check rejects empty inventories, incomplete or non-killed mutants, unexpected packages and inconsistent totals. This is a scoped gate, not a whole-repository mutation score. |
| Input fuzzing | Seven native Go targets cover URL, JSON, XML, native metadata and resumption-token boundaries. Ordinary tests replay seeds. Dedicated campaigns run for 30 seconds per target on relevant PRs and 300 seconds weekly/manual; see [fuzzing](fuzzing.md). Input mutation by a fuzzer is distinct from source mutation by Gremlins. |
| Workflow lint | actionlint.kjanat.dev v1.17.1 checks all workflows inside the required `golangci` job, including cache access on reusable calls. A syntax failure prevents that context from passing. |
| Secret and privacy scanning | The SHA-pinned central Presidio/Gitleaks implementation runs inside required `test` for introduced PR/push changes. Admission requires its current hosted result. The separate scheduled/manual audit covers reachable history and tracked text. A green changed-file scan does not certify all historical content. |
| Distributed simulation testing | Excluded from this CLI's current scope: it does not own a distributed consensus, replicated state machine or deployed service cluster. Provider requests, resumable transfers and the local compensation saga instead have deterministic fixture/failure tests. Third-party production service behaviour remains the separate opt-in live-validation boundary. Reassess if the repository adds an owned multi-process service or protocol. |

The zero-mandatory-human-approval policy and existing protected context names
remain unchanged. Source mutation runs inside `test`, and workflow lint runs
inside `golangci`; neither depends on adding a new branch-rule exception.

## Reproduce generated properties

Use the preferred Go toolchain from `go.mod`:

```sh
go test -count=1 ./internal/zenodoid ./internal/repository
```

The seed and failing generated values are printed by the failing property.
Rerun its named test with `-run '^TestName$' -count=1`. Keep a minimized synthetic
regression in the owning test package when fixing a defect. Do not copy live
provider records, access tokens or private identifiers into a corpus.

## Reproduce source mutation

Install [Gremlins v0.9.2](https://github.com/go-gremlins/gremlins/releases/tag/v0.9.2)
as isolated tooling. The CI action verifies the upstream Linux amd64 archive's
SHA-256 before extracting its executable. Version and digest must be reviewed
together when updating it; a version-only update fails verification.

On Linux, with Bash, GNU `timeout`, Python 3 and Go available:

```sh
bash scripts/check-mutation.sh /absolute/path/to/mutation-evidence
```

Set `GREMLINS_BIN` to an absolute binary path if it is not on `PATH`. The script
requires the pinned version, records source/tree identities and the exact input
file hashes, and runs without a mutant verdict cache. The upstream configuration
uses two workers, one test CPU, a five-second timeout floor, a twenty-second test
ceiling, one minute of compile allowance and one GiB resident memory per mutant
process group. One confirmation rerun checks each apparent kill. A separate
five-minute wall-clock timeout bounds the whole campaign. The CI job and weekly
job also have deadlines. Go's soft memory target is additional guidance, not an
OS quota.

`mutation.json` contains the actual operator changes, failing test names,
individual verdicts and configuration. `mutation.log` and `environment.txt`
accompany it. GitHub retains the source/run/attempt-labelled artifact for 30
days even if the campaign fails. A missing artifact or report fails the gate.
Timeouts, build failures, skipped mutants or tool errors are not counted as
successful kills by this repository gate. No suppression or equivalent-mutant
exception is configured.

The same local composite action runs in ordinary required CI and in a Tuesday
scheduled/manual workflow. Expand the mutation package scope only with a measured
runtime budget, useful tests for survivors and an explicit applicability review.
Never lower the threshold just to admit a failing candidate.

## Workflow lint and tool identity

```sh
go install actionlint.kjanat.dev/cmd/actionlint@v1.17.1
actionlint
```

The hosted gate retains the exact source, Go/actionlint versions and lint output
for 14 days. The immutable action pins, least-privilege jobs, concurrency groups
and free public runners are independent controls. Tool installation uses the Go
module checksum database; application `go.mod` and `go.sum` are unchanged.

## Evidence and limits

The [phase review](https://github.com/edithatogo/osf-cli-go/blob/master/conductor/tracks/repo-quality-automation_20260502/phase-5-review.md)
records local results and the admission boundary. A green bounded campaign says
only that its actual inputs or source operators passed the configured oracle.
It does not establish complete input-space coverage, whole-program mutation
adequacy, production provider acceptance or downloadable-binary provenance.
