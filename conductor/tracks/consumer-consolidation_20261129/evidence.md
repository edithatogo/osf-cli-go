# Pinned OSF consolidation evidence — 2026-11-29

## Sources inspected

| Repository | Head / contract |
|---|---|
| [osf-cli-go](https://github.com/edithatogo/osf-cli-go) | [`61627db`](https://github.com/edithatogo/osf-cli-go/tree/61627dbbc358b99292cf1b1d7a291aa316361c3c), Apache-2.0 |
| [osf-mcp-server](https://github.com/edithatogo/osf-mcp-server) | [`1cec824`](https://github.com/edithatogo/osf-mcp-server/tree/1cec824265a8a8f075e61d4c71d47d6123bfe8f7), fork of SourceShift; README/metadata say MIT, no root licence file detected |
| [homebrew-osf](https://github.com/edithatogo/homebrew-osf) | `Formula/osf-cli-go.rb`; distribution endpoint, not a backend replacement target |
| [scoop-osf](https://github.com/edithatogo/scoop-osf) | `bucket/osf-cli-go.json`; distribution endpoint, not a backend replacement target |

The Go source owns both `osf` and `osf-mcp`; [CODEOWNERS](https://github.com/edithatogo/osf-cli-go/blob/61627dbbc358b99292cf1b1d7a291aa316361c3c/.github/CODEOWNERS)
assigns the repository to `@edithatogo`. A Go `v1.0.0` GitHub release was present;
no Python fork release was observed. These observations do not prove package
consumer adoption or current registry/hosted acceptance.

## What moved, what remains distinct

The [July SourceShift comparison](../../archive/sourceshift-osf-mcp-parity_20260711/sourceshift-comparison.md)
is historical. The current [frozen Go MCP inventory](https://github.com/edithatogo/osf-cli-go/blob/61627dbbc358b99292cf1b1d7a291aa316361c3c/internal/mcpserver/testdata/compatibility/mcp-tools.json)
contains 23 tools. Current capability is not inferred solely from that old plan.

| Consumer need | Current Go surface | Python distinction / acceptance gap |
|---|---|---|
| Project/search/preprint reads | `osf_search`, `osf_project_get`, `osf_preprints_list`, `osf_preprints_search` | Compare names, arguments, pagination, structured output and errors before changing client configuration. |
| File metadata | `osf_files_list`, versions/add-ons and related reads | Listing does not replace `download_file` or cached `read_file`. |
| Wiki access | `nodes wikis` / `osf_wikis_list` now exist | Listing is not Python `get_wiki` content parity. |
| DOI resolution | `resolve` / `osf_doi_resolve` now exist | The old comparison's "No equivalent" row is superseded; consumer outputs still need acceptance. |
| Registration search | CLI/API registration coverage; no registration tool in the frozen MCP inventory | Python `search_registrations` is not superseded merely by CLI writes. |
| Project edits | Explicit Go CLI create/update/delete; MCP remains read-only | Python `create_project` / `update_project` are unique MCP surfaces with different authorisation implications. |
| Download/cache/PDF content | Explicit Go file transfer; no frozen MCP content-read/download tool | Python `download_file`, `read_file` and conversion/cache semantics remain distinct. |
| Provider expansion | Go includes Zenodo/OAI-PMH/capability tools | This extra scope does not prove parity with Python OSF consumers. |

SearchRight's [integration passport](https://github.com/edithatogo/SearchRight/blob/444c5199c0887c0259fe47c3d2545b5c6b877d6d/integration/passports/index.json)
names the Python server with pin/deposit-contract gates. PelicanBench's
[ecosystem integration record](https://github.com/edithatogo/PelicanBench/blob/7479829116a1c22e457ef72fb6de82023d7dec45/docs/ecosystem-integration.md)
prefers the Go boundary while monitoring Python. These are source-level planning
references, not a verified inventory of live consumers.

## Current verification limits

The inspected default head had a [failed scheduled security run](https://github.com/edithatogo/osf-cli-go/actions/runs/45181525762).
This documentation increment makes no passing-current-CI or release-readiness
claim. It does not reopen previously accepted feature tracks or mark full Python
replacement complete.

Source and frozen JSON inventory were inspected. Initial documentation/link
checks were interrupted by environment loss. After restoration, exact source
`9ebe8ef7cc0ee19ba52a18d1791c896655593882` was fetched into a separate worktree:
the 23-tool inventory assertions, new-track H1/whitespace/local-link checks and
committed diff whitespace checks passed. Independent exact-source review found
no introduced blocker.

No production Go code changed; the available `go` executable was not the Go
language toolchain, so Go tests/race/vet/anti-stub checks were not run in this
assessment environment. Current hosted and native acceptance remain gates before
phase completion. No live OSF operation was performed.
