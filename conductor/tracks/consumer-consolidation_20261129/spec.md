# OSF consumer consolidation and GUI-to-CLI contract

## Recommendation

Keep one Go API implementation behind the existing `osf` CLI and `osf-mcp`
adapter. Qualify consumer-specific replacement of duplicate Python MCP reads;
retain the Python fork while its unique surfaces or consumers remain relevant.
Do not merge histories or expose MCP writes merely to make a parity table green.

The smallest reversible next step is a pinned capability/consumer acceptance
record, using the existing Go compatibility fixtures. This track creates that
record and assigns outstanding gates; it does not change the product contract,
publish packages, repin consumers or retire repositories.

## Evidence boundary and options

The [evidence record](evidence.md) identifies inspected heads and distinguishes
implemented interfaces from configured consumer use. All four inspected repos
were public and unarchived: Go, Python fork, Homebrew tap and Scoop bucket. A
future private consumer needs a separate sanitized public contract; its data or
credentials must not be moved into this public repository.

| Option | Assessment |
|---|---|
| Full merge | Low benefit now: two languages, different MCP safety boundaries and unresolved Python licence file; one repository would still own both runtimes. |
| Shared dependency | Already appropriate inside Go: `osf` and `osf-mcp` use common packages. A new cross-language RPC/package layer is unjustified without a measured consumer need. |
| Keep separate | Necessary for Python-only extraction/cache/registration/content/write consumers while acceptance is unresolved. |
| Retire only a duplicate | Preferred eventual saving for proven redundant Python read paths, after consumer migration, provenance and release ownership are accepted. |

Homebrew and Scoop are distribution endpoints with platform-specific consumers,
not competing implementations. Keep them separate; the Go release owner should
own version/checksum consistency. No tap, package, registry or release changes
are included here.

## Full GUI-to-CLI acceptance

No first-party application GUI was found in the inspected Go/Python sources.
The external OSF website and third-party chat clients are distinct products;
their full functionality is not claimed by this CLI. A plugin configuration or
MCP method is not itself a real CLI command.

Before adding or qualifying an owned GUI, enumerate every workflow and require
an executable CLI path for configuration and authentication, listing/search,
editing/writes, approvals, export/download/upload, cancellation, progress,
conflict resolution, rollback and recovery. Record equivalent inputs, output
schema, errors, exit status and state effects. Preserve explicit authorisation
for writes and equivalent confirmation/batch modes; a graphical approval must
not become the only way to complete or recover an operation.

## Migration gates and rollback

1. Freeze source heads and tool/schema/error/output fixtures; use synthetic data
   and independently authored tests rather than importing uncertain code.
2. Inventory actual configured consumers and version pins. PelicanBench and
   SearchRight planning references are leads, not proof of active deployment or
   successful replacement. Map required functions, auth, cache/file paths and
   runtime expectations separately for each consumer.
3. Resolve Python source licensing and preserve provenance/attribution before
   copying or redistributing anything. No licence change is implied.
4. Qualify exact-head offline contracts, supported-platform installation,
   current hosted checks, release ownership and a reversible consumer trial.
   Existing historical green release records are not a current CI result.
5. Retain the old Python environment, command/configuration and lockfile during a
   trial. Roll back by restoring that configuration; do not combine Python cache
   migration with backend replacement. Any retirement requires separate approval.

Unimplemented MCP registration reads, full wiki content, downloads/extraction,
cache semantics and writes retain their existing roadmap owners. The current
security/fuzz/dependency PRs retain ownership; this track changes no production
code, workflow, dependency or generated feature matrix.
