# Sandbox download redirect repair

## Observed failure

In [run 50471499136, attempt 1](https://github.com/edithatogo/osf-cli-go/actions/runs/50471499136),
source `4201abcfd0c95749feddc24abea1d81767c9f474` created a disposable Sandbox
draft and uploaded and verified a 1 MiB file. Its first download failed because
the authenticated HTTPS Sandbox API redirected the file read to
`zenodo-download-test.cern.ch`. The API client's origin restriction rejected
that redirect. The harness deleted the unpublished draft; the resumable
download stage was not reached. The original failed receipt is preserved in
`live-50471499136/zenodo-transfer-failed-evidence.md`.

The transport error also rendered the redirected signed URL. Retained
diagnostic logs remove the query. No signed URL is included in this repository.

## Provider contract and scope

The exact Sandbox download hostname comes from that authenticated provider
response. Independently inspected official Zenodo source explains the gateway
mechanism:

- [Pinned configuration](https://github.com/zenodo/zenodo-rdm/blob/5d344456ed90e4ab7165ea7511642a8897a30705/invenio.cfg)
  selects an EOS gateway through `ZENODO_EOS_GATEWAY_URL` and gives download
  tokens a 300-second lifetime.
- [Pinned file-serving implementation](https://github.com/zenodo/zenodo-rdm/blob/5d344456ed90e4ab7165ea7511642a8897a30705/site/zenodo_rdm/files.py)
  redirects GET file reads with a read-only token and `Cache-Control: no-store`.
  The token is a bare query component, so filtering only named query values
  would be insufficient.
- [Zenodo infrastructure](https://about.zenodo.org/infrastructure/) identifies
  CERN hosting and EOS storage.

The repair gives file downloads a separate HTTP client. It permits bodyless
GET redirects only from the approved canonical Sandbox API to exactly
`https://zenodo-download-test.cern.ch`. Initial links and checkpoint sources
must remain unsigned API URLs. API reads, writes and uploads retain their
separate origin restriction. Production gateways are outside this repair.

The download client disables its cookie jar, strips credential, cookie and
referrer headers case-insensitively, and rechecks destination and method after
caller redirect hooks. It rejects alternate ports, userinfo, fragments,
unapproved hosts, API return redirects and excessive redirect chains. Range
continuation, byte counts and checksum verification remain enforced.

Rendered transfer errors redact complete URL queries while preserving error
cause inspection. In-memory protocol regressions cover the accepted download
path, rejected destinations and methods, callback restrictions, mixed-case
header keys, Range preservation and query redaction.

## Review and receiving status

The [focused review receipt](download-redirect-review.json) binds all three
changed source/test files to SHA-256 and Git blob identities. Unit, race, vet
and anti-stub checks passed. Independent review found a mixed-case header
deletion defect during development; its regression failed before the fix and
passed afterward. The final review is clean.

The repaired source `9d0d5e799d5d8d8d628641bd3eae2b2916cdee07` subsequently
passed all five live transfer stages in
[run 50473515171](https://github.com/edithatogo/osf-cli-go/actions/runs/50473515171):
create, 1 MiB upload, verified download, resumed download and draft deletion.
The [source-bound receipt](live-50473515171/run-receipt.json) preserves the
original artifact hash and independent acceptance. The overall run still
records failure from its then-stale offline report; the transfer job passed.

Publication and copy retain their earlier successful tested-source identities.
They were skipped in the transfer retry. The two temporary credentials were
revoked and removed from GitHub after validation. The final manifest now passes
the unchanged provider checker; protected receiving checks remain open.
