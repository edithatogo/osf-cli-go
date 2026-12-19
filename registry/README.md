# Registry and Client Distribution

This directory records the package and submission surfaces for the OSF MCP
server.

The executable inventory includes authenticated and public OSF reads plus
public Zenodo REST and OAI-PMH reads. It deliberately contains no Zenodo write,
upload, deletion, version, or publication tool.

The machine-readable cross-provider readiness contract is
[`submission-scorecard.json`](submission-scorecard.json). It records a dated
readiness score, evidence, next action, and blocker for every target. A score
is never treated as provider approval without a provider receipt and public
listing URL.

The compatibility harness emits [`docs/mcp-quality-report.json`](../docs/mcp-quality-report.json).
Release and registry checks require this report to have the current package
version and a passing offline status; live OSF validation remains opt-in.

## Official MCP Registry

Primary package route: OCI image on GitHub Container Registry.

Required local files:
- `server.json`
- `Dockerfile.mcp`

Local build example for the current descriptor version:

```powershell
docker build -f Dockerfile.mcp -t ghcr.io/edithatogo/osf-cli-go-osf-mcp:0.3.2 .
```

For an approved new release, update the descriptor and versioned distribution
metadata, then select or push its matching `v<version>` tag. Do not reuse the
historical tag shown below. `.github/workflows/release-security.yml` is the sole
container publication workflow. It validates the selected tag and descriptor,
builds an immutable candidate, enforces the critical vulnerability gate, signs
and verifies the exact digest, and promotes it without rebuilding.

Only after promotion succeeds does the reusable
`.github/workflows/mcp-registry.yml` verify the descriptor tag and trusted signature,
then run `mcp-publisher publish server.json` with GitHub OIDC. It has no independent
tag or manual publishing trigger. See the
[container qualification policy](../docs/container-vulnerability-checks.md) for
the evidence and acceptance boundaries.

Published official MCP Registry entry:
- `io.github.edithatogo/osf-cli-go`
- version `0.3.2`
- package `ghcr.io/edithatogo/osf-cli-go-osf-mcp:0.3.2`
- workflow run `https://github.com/edithatogo/osf-cli-go/actions/runs/26027015142`
- Go module tag `v0.3.2`

The image label `io.modelcontextprotocol.server.name` must match
`server.json` name: `io.github.edithatogo/osf-cli-go`.

## Smithery

Smithery can publish either a public Streamable HTTP endpoint or an MCPB bundle.
This repo uses the MCPB route for the stdio MCP server; a public Streamable
HTTP service is not required for the current distribution contract.

Published Smithery release:
- qualified name `edithatogo/osf-cli-go`
- deployment `4a285e7c-567f-4c53-ae1d-af64e95fc054`
- MCP URL `https://osf-cli-go--edithatogo.run.tools`
- status URL `https://smithery.ai/servers/edithatogo/osf-cli-go/releases`

The MCPB manifest is validated by `go run ./tools/checkregistries`, including
tool schema names and sensitive OSF auth configuration.

## MCP.Directory, Glama, PulseMCP

These directory submissions should point to the public GitHub repository after
the MCP server, install instructions, and at least one package route are
available in the default branch.

## Client Plugins

Client-specific install examples live under `plugins/` and `.github/mcp.json`.
All local development configs run `go run ./cmd/osf-mcp`; release bundles should
replace that with the packaged `osf-mcp` binary.
