# Multi-provider validation report

**Status: eight current claims; transfer revalidation and receiving acceptance remain open.**

The six offline claims retain their tested-source receipts. Publication and
cross-provider copy were renewed from successful jobs in
[run 50471499136](https://github.com/edithatogo/osf-cli-go/actions/runs/50471499136)
at source 4201abcfd0c95749feddc24abea1d81767c9f474.

| Claim | Result on 19 December 2026 | Resource disposition |
| --- | --- | --- |
| Zenodo Sandbox publication | Passed | [Record 667120](https://sandbox.zenodo.org/records/667120) retained; version draft 667121 discarded |
| Cross-provider Sandbox copy | Passed | Draft 667114 compensated and deleted; never published |
| Zenodo Sandbox transfer | Initial download failed after successful create/upload | Disposable draft deleted; July claim remains stale |

The transfer client rejected the Sandbox API's redirect to its separate EOS
download host. The failed receipt proves cleanup, not transfer completion.
The original live workflow's offline report also failed on the then-stale
manifest; the overall run is correctly recorded as failed. Production OSF was
not requested. Protected receiving checks must pass after the source repair,
successful transfer revalidation and final evidence update.

See the [source-bound run receipt](evidence/provider-validation-2026-12-19/live-50471499136/run-receipt.json)
for job identities, immutable artifact hashes, actual resource dispositions and
the inspected public publication. Original Markdown receipts are unchanged.
The generic redactor obscures the publication receipt's original-cleanup
label; published state, completed audits and the public record establish
retention. Its final published test DOI is 10.5072/zenodo.667120; the different
reserved DOI is recorded separately exactly as returned by Sandbox.

The [pre-live manifest](evidence/provider-validation-2026-12-19/live-50471499136/before-live-manifest.json)
and [pre-live report](evidence/provider-validation-2026-12-19/live-50471499136/before-live-report.md)
preserve the earlier partial renewal. July receipts remain unchanged. This
status report is not a successful provider-checker output. The 30-day manifest
and 90-day claim freshness rules remain unchanged.
