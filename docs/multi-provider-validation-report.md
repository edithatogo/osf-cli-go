# Multi-provider validation report

- Schema: 1
- Generated: 2026-12-19T10:03:47Z
- Opt-in workflow: `.github/workflows/provider-validation.yml`
- Production-validated claims: 0

| Provider | Capability | Level | Validated | Resource disposition | Evidence |
|---|---|---|---|---|---|
| cross-provider | repository.contract.v1 | offline-tested | 2026-12-19 | not-applicable | `docs/repository-provider-contract.md` (sha256:c3920b60c955); `docs/evidence/provider-validation-2026-12-19/offline-validation.json` (sha256:fd1945d2fc3c) |
| osf | cli.api.mcp.compatibility | offline-tested | 2026-12-19 | not-applicable | `docs/compatibility-policy.md` (sha256:42fb35523f58); `docs/evidence/provider-validation-2026-12-19/offline-validation.json` (sha256:fd1945d2fc3c) |
| zenodo | rest.oai.contract | offline-tested | 2026-12-19 | not-applicable | `docs/zenodo-api-source.json` (sha256:468eca003f23); `docs/evidence/provider-validation-2026-12-19/offline-validation.json` (sha256:fd1945d2fc3c) |
| cross-provider | operational.events.v1 | offline-tested | 2026-12-19 | not-applicable | `docs/observability.md` (sha256:6daff0663d84); `docs/evidence/provider-validation-2026-12-19/offline-validation.json` (sha256:fd1945d2fc3c) |
| zenodo | draft.files.transfer | sandbox-validated | 2026-12-19 | deleted | `docs/evidence/provider-validation-2026-12-19/live-50473515171/zenodo-transfer-evidence.md` (sha256:09b12fcf77db); `docs/evidence/provider-validation-2026-12-19/live-50473515171/run-receipt.json` (sha256:adf044013098); `docs/evidence/provider-validation-2026-12-19/credential-disposition.json` (sha256:936534ef012d) |
| zenodo | deposit.publication.lifecycle | sandbox-validated | 2026-12-19 | published-retained (https://sandbox.zenodo.org/records/667120) | `docs/evidence/provider-validation-2026-12-19/live-50471499136/zenodo-publication-evidence.md` (sha256:4aeb1253d9b1); `docs/evidence/provider-validation-2026-12-19/live-50471499136/run-receipt.json` (sha256:cb0076339f49); `docs/evidence/provider-validation-2026-12-19/credential-disposition.json` (sha256:936534ef012d) |
| cross-provider | osf.zenodo.copy.saga | sandbox-validated | 2026-12-19 | deleted | `docs/evidence/provider-validation-2026-12-19/live-50471499136/cross-provider-evidence.md` (sha256:37105264003a); `docs/evidence/provider-validation-2026-12-19/live-50471499136/run-receipt.json` (sha256:cb0076339f49); `docs/evidence/provider-validation-2026-12-19/credential-disposition.json` (sha256:936534ef012d) |
| cross-provider | release.governance.v1 | offline-tested | 2026-12-19 | not-applicable | `docs/provider-release-operations.md` (sha256:5ae6391c0dd6); `docs/adr-001-multi-provider-release-contract.md` (sha256:74e4fcacb374); `docs/evidence/provider-validation-2026-12-19/environment-observation.json` (sha256:2cbf54be2bc3); `docs/evidence/provider-validation-2026-12-19/offline-validation.json` (sha256:fd1945d2fc3c) |
| zenodo | registry.readonly.surface | offline-tested | 2026-12-19 | not-applicable | `server.json` (sha256:d343ec18e777); `internal/mcpserver/testdata/compatibility/mcp-tools.json` (sha256:add329e4be13); `docs/evidence/provider-validation-2026-12-19/offline-validation.json` (sha256:fd1945d2fc3c) |
