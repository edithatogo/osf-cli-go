# Provider revalidation receiving record — 19 December 2026

## Current status

All three authorised synthetic Zenodo Sandbox validations are complete. The
unchanged provider checker passes with nine current claims and has generated
`docs/multi-provider-validation-report.md`. Receiving acceptance remains open
until every protected PR check passes and PR #142 merges normally.

| Validation | Successful source and run | Resource disposition |
| --- | --- | --- |
| Publication | `4201abcfd0c95749feddc24abea1d81767c9f474`; [50471499136](https://github.com/edithatogo/osf-cli-go/actions/runs/50471499136) | [Record 667120](https://sandbox.zenodo.org/records/667120) retained; new-version draft 667121 discarded |
| Copy | Same source and run | Draft 667114 compensated and deleted; never published |
| Transfer | `9d0d5e799d5d8d8d628641bd3eae2b2916cdee07`; [50473515171](https://github.com/edithatogo/osf-cli-go/actions/runs/50473515171) | Create/upload/download/resume/cleanup all passed; unpublished draft deleted |

The first transfer failed at an authenticated Sandbox redirect to the separate
CERN EOS download host. Its draft was deleted. The reviewed repair gives
file reads a separate constrained client and redacts signed query strings;
API and upload origin restrictions remain intact. Only transfer was retried.
Both runs' overall failures are retained because their independent offline
reports still read the unrenewed transfer claim. The successful individual
live jobs, original artifacts and precise source identities establish the
claims; a failed overall run is not relabeled as successful.

## Evidence and credentials

Original Markdown receipts and hash-bound run provenance are retained under
`docs/evidence/provider-validation-2026-12-19/live-50471499136/` and
`docs/evidence/provider-validation-2026-12-19/live-50473515171/`. Historical
manifests and reports are preserved byte-for-byte. Relocated historical reports
use `.md.txt` to retain their bytes without treating old relative links as
current documentation pages. The July evidence is unchanged.

The actual published test DOI is `10.5072/zenodo.667120`. Sandbox returned a
different reserved DOI, `10.5281/zenodo.667120`; the original receipt preserves
both. The retained public record was independently inspected.

Distinct credentials limited transfer/copy to `deposit:write` and publication
to `deposit:write` plus `deposit:actions`. No `user:email` or production OSF
scope was used. After successful validation, both temporary Sandbox tokens were
revoked and the corresponding GitHub environment secrets removed. The
credential-disposition receipt records this cleanup without credential values.
Existing 1-minute and 5-minute Sandbox environment waits were preserved.

## Remaining receiving steps

1. Pass every existing protected PR context, including `test`, documentation
   `build`, vulnerability checks, CodeQL, dependency review, Scorecard and actual
   `codecov/patch` on the final candidate.
2. Merge the existing PR #142 through the normal protected path, then reconcile
   the dependency candidates actually received or superseded by it.
3. Retain the default-branch Scorecard run/artifact and numeric deltas, or dated
   evidence that the public API still reports the older source.
4. Close provider issue #153 and central repository-standards #59 only when
   their respective acceptance criteria are met. Keep broader #131/#132/#133
   work and distinct dependency/security work open.

No further live provider dispatch is required for this renewal. Any optional
report-only workflow run selects all four live inputs as `false`. Future live
validation needs newly authorised, scoped credentials; the completed one-use
credentials are no longer available. Production OSF was not requested.

The 30-day manifest and 90-day claim freshness requirements remain intact.
