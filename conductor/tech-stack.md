# Technical Stack

## Language And Runtime

- Minimum module language version: Go 1.26.0. The preferred toolchain is Go 1.27.5 for the current standard-library security fixes.
- CI uses golangci-lint v2.16.0, whose upstream release is built with Go 1.27, so it can analyze the preferred toolchain without raising the supported module minimum.
- Cobra is the approved CLI router for nested commands, help output, command-specific flags, and future completions.
- Keep dependencies deliberate and documented. Do not add a dependency unless it supports the CLI contract, OSF API integration, testing, release automation, or security/quality gates.
- Public module path: `github.com/edithatogo/osf-cli-go`.

## CLI Architecture

- Entry point: `cmd/osf/main.go`.
- Command orchestration: `internal/cli`.
- Future Cobra command tree root: `internal/cli`.
- Future API client package: `internal/osfapi`.
- Future auth/token package: `internal/auth`.
- Future output rendering package: `internal/output`.
- Future download safety package: `internal/download`.
- Provider-qualified identity, metadata, lifecycle, and capability contracts:
  `internal/repository`; this package does not define a generic network client.
- Read-only Zenodo published-record REST adapter: `internal/zenodoapi`; writes,
  depositions, and publication remain outside this package.
- Public Zenodo OAI-PMH adapter: `internal/zenodooai`; XML metadata, sets,
  schemas, protocol errors, and opaque continuation remain separate from REST.
- Authenticated Zenodo draft transfer adapter: `internal/zenodotransfer`;
  writes are sandbox-only, whole-file uploads never claim partial resume, and
  verified byte-range downloads reuse `internal/download` checkpoints.
- Cross-provider mapping and saga execution: `internal/crossprovider`; reports
  retain qualified identity and semantic loss, while the concrete Zenodo
  destination is sandbox-only, draft-only, checksum-verified, and compensating.
- Provider-scoped Zenodo CLI commands consume the concrete REST and OAI-PMH
  clients; write-shaped commands consult `repository.ZenodoContract` only.
- Provider-scoped MCP tools consume the same concrete clients and shared
  `internal/zenodoid` parser; registry inventories are checked against the
  executable read-only tool list.
- Future reusable core packages should begin under `internal/`. Promote public packages only after the CLI behavior stabilizes and an MCP server track proves the package boundary.

## API Direction

- Target OSF API v2 at `https://api.osf.io/v2/`.
- Pin future Zenodo support to the dated, digested capability contract in
  `docs/zenodo-api-source.json`; treat REST and OAI-PMH as separate adapters.
- Model OSF entities explicitly around nodes, files, users, contributors, registrations, and metadata.
- Implement pagination and relationship traversal as core client primitives, not per-command afterthoughts.
- Prefer context-aware HTTP functions and typed errors that preserve status code, endpoint, and OSF error details.

## Authentication

- Primary auth input: OSF personal access token from `OSF_TOKEN`.
- Zenodo write validation uses a distinct, scoped `ZENODO_TOKEN`; sandbox,
  publication, and production jobs use separate GitHub environment secrets.
- Future config support may use an OS-specific credential store, but project-local config must never contain secrets.
- Commands that can operate on public content should not require authentication.

## Output

- Default output: concise tables for humans.
- `--json` output: stable JSON with clear schemas for automation.
- Error output: short actionable messages by default, with future verbose/debug mode for HTTP detail.
- Structured observability: the standard-library `internal/observability`
  package emits opt-in `osf.event.v1` JSONL events with normalized provider,
  operation/request IDs, redaction, level filtering, and classified errors.
- Event destinations are local-only and owner-readable; stdout is never used for structured events.

## Testing

- Unit tests use Go's standard `testing` package.
- Deterministic generated properties use the standard-library `testing/quick`
  with checked-in seeds and bounded counts. Metamorphic tests compare documented
  equivalent representations and changes that must be rejected.
- Source mutation testing uses upstream Gremlins v0.9.2 as isolated developer/CI
  tooling, initially scoped to the shared Zenodo identity boundary. It does not
  become an application dependency. Source mutation and Go input fuzzing have
  separate claims, budgets and retained reports.
- Workflow syntax uses upstream actionlint v1.7.12 as isolated tooling.
- HTTP tests should use `httptest.Server` and fixture JSON instead of live OSF calls.
- Live API tests, when added, must be opt-in and skipped unless explicit environment variables are present.
- Concrete repository descriptors must pass the reusable
  `internal/repository/conformancetest` suite before CLI or MCP exposure.
- Zenodo REST tests use dated synthetic fixtures, bounded `httptest` transports,
  race tests, and dedicated parser/pagination fuzz targets without live network.
- Zenodo draft transfers use offline failure injection plus the opt-in
  `tools/zenodosandboxvalidation` disposable live harness; live credentials are
  scoped, ephemeral, and never required by routine tests.
- Zenodo publication uses offline state/transport tests plus the opt-in
  `tools/zenodopublicationvalidation` sandbox harness. Non-idempotent actions
  are never retried, live tokens are least-privilege and revoked after use, and
  production publication remains rejected.
- Cross-provider execution uses failure injection, replay and compensation
  tests plus the opt-in `tools/crossprovidervalidation` disposable sandbox
  harness; provenance sidecars retain the complete deterministic mapping report.
- Zenodo OAI-PMH tests use synthetic XML fixtures, deterministic expiry clocks,
  strict parsing, and a dedicated parser fuzz target without live harvesting.

## Tooling

- PR CI builds the digest-pinned MCP container, resolves its immutable local image ID, and exercises both supported stdio profiles through the existing Go MCP SDK `CommandTransport`. `tools/checkmcpcontainer` enforces nonroot, read-only, network-disabled and resource-bounded execution against the frozen tool fixture and local provider descriptors. The read-only job does not publish an image, and its result is required by the existing `test` context.
- Container publication has one tag/manual owner, `release-security.yml`, with reusable-only MCP registration. The standard-library Python identity preflight checks the selected tag and descriptor before registry writes. Pinned Syft, the shared Grype action, Docker Buildx and Cosign retain inventory, immutable digest, signature and promotion evidence; advisory PR scans remain distinct from critical release enforcement.

- Format: `go fmt ./...`
- Test: `go test ./...`
- Race tests: `go test -race ./...`
- Static checks: `go vet ./...`
- Lint: `golangci-lint run`
- Vulnerability scan: `govulncheck ./...`
- Anti-stub scan: `go run ./tools/checkstubs`
- Zenodo API contract: `go run ./tools/checkzenodoapi` offline in normal CI;
  `-online` only in the scheduled/manual credential-free drift workflow.
- Release packaging: later use GoReleaser or a similarly conventional Go release pipeline once command behavior stabilizes.
- Provider release contract: `go run ./tools/checkproviderrelease`; validates
  dated SHA-256 evidence, validation levels, sandbox resource disposition, and
  production receipts, and renders the tagged release report.
- Live provider workflow: manual-only GitHub Actions jobs using distinct
  `provider-sandbox`, `provider-sandbox-publication`, and `provider-production`
  environments with repository-side wait protections.
- Dependency updates: Renovate for Go modules and GitHub Actions, without automerge initially.

## Constraints

- No hardcoded OSF credentials, personal tokens, or private project identifiers.
- Avoid network-dependent unit tests.
- Keep destructive API operations behind explicit command names and confirmation or force flags.
