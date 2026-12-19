# Multi-provider validation report

**Status: partial revalidation; release acceptance remains blocked.**

- Manifest regenerated: 2026-12-19T08:24:55Z
- Source tested: `81fcd309c89a9a8b9c61a18270b3f14ce6f1c0e4`
- Fresh offline claims: 6
- Sandbox claims still requiring fresh live receipts: 3
- Production-validated claims: 0

This status view records the partial renewal. It is not a successful output of
`checkproviderrelease -report`: the checker continues to reject the stale
sandbox claims. The [previous report](evidence/provider-validation-2026-12-19/previous-multi-provider-validation-report.md)
and [previous manifest](evidence/provider-validation-2026-12-19/previous-multi-provider-validation.json)
are preserved byte-for-byte. July provider receipts remain unchanged.

| Provider | Capability | Level | Validated | Current status | Resource disposition |
|---|---|---|---|---|---|
| cross-provider | repository.contract.v1 | offline-tested | 2026-12-19 | Fresh offline receipt | not-applicable |
| osf | cli.api.mcp.compatibility | offline-tested | 2026-12-19 | Fresh offline receipt | not-applicable |
| zenodo | rest.oai.contract | offline-tested | 2026-12-19 | Fresh offline receipt | not-applicable |
| cross-provider | operational.events.v1 | offline-tested | 2026-12-19 | Fresh offline receipt | not-applicable |
| zenodo | draft.files.transfer | sandbox-validated | 2026-07-15 | Stale; fresh authorised sandbox receipt required | deleted |
| zenodo | deposit.publication.lifecycle | sandbox-validated | 2026-07-15 | Stale; fresh authorised sandbox receipt required | published-retained (https://sandbox.zenodo.org/records/565256) |
| cross-provider | osf.zenodo.copy.saga | sandbox-validated | 2026-07-15 | Stale; fresh authorised sandbox receipt required | deleted |
| cross-provider | release.governance.v1 | offline-tested | 2026-12-19 | Fresh offline receipt | not-applicable |
| zenodo | registry.readonly.surface | offline-tested | 2026-12-19 | Fresh offline receipt | not-applicable |

## Evidence and remaining gate

The [offline receipt](evidence/provider-validation-2026-12-19/offline-validation.json)
binds test commands, source identity, outcomes and log hashes. The
[environment observation](evidence/provider-validation-2026-12-19/environment-observation.json)
records the current one-, five- and ten-minute waits, zero required reviewers,
enabled environment administrator bypass and unrestricted deployment branch
policy. It also records that the environments and repository have no Actions
secrets; this is separate from the repository branch ruleset.

The next required work is fresh Zenodo sandbox transfer, publication and copy
validation with the scoped credentials and explicit authority required by the
existing workflow. Preserve the published sandbox record and verify draft
cleanup. Only then renew the three sandbox claims from actual receipts and run
the full protected receiving checks. Production OSF validation is unnecessary
for this renewal.
