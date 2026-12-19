# Provider revalidation handoff — 19 December 2026

## Current status and remaining execution

Distinct scoped Sandbox credentials have now been saved in the two GitHub
environments. [Run 50471499136](https://github.com/edithatogo/osf-cli-go/actions/runs/50471499136)
completed publication and copy successfully on source `4201abc`. The published
[record 667120](https://sandbox.zenodo.org/records/667120) is retained; its
new-version draft and the copy draft were removed. Original receipts and
source/run identities are preserved in
`docs/evidence/provider-validation-2026-12-19/live-50471499136/`.

Transfer failed at its initial download because the Sandbox API redirected to
its CERN EOS download host. Its disposable draft was deleted. The reviewed
download-client repair must now receive a **transfer-only** live validation.
Publication and copy do not need another run. The transfer claim remains stale
until its new receipt proves success and cleanup.

## Historical prerequisite observation

The existing GitHub environments were inspected through the authenticated settings
UI. Their wait timers remain 1 minute for `provider-sandbox`, 5 minutes for
`provider-sandbox-publication`, and 10 minutes for `provider-production`.
At that earlier inspection there were no stored environment or repository
Actions secrets. The later authorised setup supplied the two scoped Sandbox
secrets; environment timers, branch restrictions and billing were preserved.

The owner's instruction to complete the remaining work covers the described
synthetic Sandbox validations, including a retained Sandbox publication.
Production OSF is outside this task. The credential prerequisite is now complete.

## Credential fields

The configured fields are listed below for provenance. Token values were entered
directly in GitHub's encrypted secret form and are absent from chat, issues,
source files, receipts and workflow inputs.

| GitHub environment | Secret name | Minimum existing Sandbox token scopes |
| --- | --- | --- |
| [provider-sandbox](https://github.com/edithatogo/osf-cli-go/settings/environments/18149423402/edit) | `ZENODO_SANDBOX_TOKEN` | `deposit:write` |
| [provider-sandbox-publication](https://github.com/edithatogo/osf-cli-go/settings/environments/18149435391/edit) | `ZENODO_SANDBOX_PUBLICATION_TOKEN` | `deposit:write` and `deposit:actions` |

Use distinct tokens so transfer/copy does not receive publication authority.
No `user:email` or OSF scope is required. Zenodo Sandbox requires its own token;
production Zenodo tokens are not interchangeable. These scope distinctions are
documented in the official [Zenodo API guide](https://developers.zenodo.org/#scopes)
and [Sandbox guide](https://developers.zenodo.org/#testing).
Temporary validation credentials are to be revoked after the necessary live
validation and disposition checks are complete.

## Execute the existing workflow

After the download repair is published, verify the current head of PR #142, then run
[Provider validation](https://github.com/edithatogo/osf-cli-go/actions/workflows/provider-validation.yml)
on `renovate/github-actions` with:

| Input | Value |
| --- | --- |
| `zenodo_transfer` | `true` |
| `zenodo_publication` | `false` |
| `cross_provider_copy` | `false` |
| `osf_production` | `false` |

The jobs use standard `ubuntu-latest` runners in this public repository.
Keep the environment timers. The independent `offline-report` job may fail while
sandbox claims are stale; it is not a prerequisite for the selected transfer job.

Transfer creates an unpublished draft, verifies a deterministic 1 MiB synthetic
file, and removes the draft.

In the completed initial run, copy used a local synthetic OSF-qualified snapshot,
uploads 45 bytes to a Zenodo draft, and compensates/removes the draft; it does
not call OSF. Publication uploads 49 synthetic bytes, reserves a test DOI,
publishes and retains the Sandbox record, then creates and discards a new-version
draft.

## Inspect outcomes before renewing claims

Preserve each original artifact, its hash, run/attempt ID and source SHA. A
retained failure report is useful evidence of failure; it cannot renew a
`sandbox-validated` claim.

| Claim | Required successful result |
| --- | --- |
| Transfer | Live Sandbox mode; all transfer checks passed; draft deletion acknowledged |
| Publication | Successful live-validation outcome; known published record/DOI; new-version draft discarded; published original retained |
| Copy | Successful live-validation outcome; execution completed; `Published: false`; compensation completed; draft deletion acknowledged |

If publication acknowledgement is unknown, or any cleanup fails, inspect the
provider's actual state before another run. Do not automatically retry a
potentially completed publication. Preserve the failed receipt and track the
specific outstanding resource disposition.

Preserve the July receipts. Store successful new receipts in a new dated
location, then update only supported claim dates and exact SHA-256 evidence
references. Publication and copy already reference their new successful
receipts. The publication claim identifies record 667120 and
`published-retained`; copy records deletion. Renew transfer only after its
repaired run succeeds and confirms deletion.

## Receiving acceptance

Run the unchanged provider-evidence checker and all protected PR checks on the
resulting candidate, including actual Codecov. Merge PR #142 normally after
acceptance, reconcile its superseded dependency candidates, then measure
Scorecard on the received default branch and complete repository-standards #59.

The 30-day manifest and 90-day claim freshness requirements remain intact.
After validation, follow the existing provider-operations policy for revoking
one-use tokens and retaining sanitized receipts.

