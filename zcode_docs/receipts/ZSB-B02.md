# ZSB-B02 receipt — Text metrics inventory

- Issue: #342 (batch #339)
- Task ID: ZSB-B02
- Branch: zcode/ZSB-B02-text-metrics
- PR target: zcode/docs-mirror (mailbox base 40728969c4d274e71e6dc9d476c44ee0ae5f341e)

> A committed file cannot embed its own commit SHA, so the exact PR head
> and PR number are recorded in the live-authoritative ZCODE_STATUS
> comment on Issue #342 and in the PR body. This receipt records only
> deterministic data.

## Frozen bases

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` (zcode/docs-mirror)

## Input

- Git-tracked blobs at the frozen source base.
- Tracked path list SHA-256 (`git ls-tree -r --name-only`): `4baf0d97792ed923f9ec2b86c960ab60eeebccf27375b992948948b35bbb94ba`

## Definitions

- bytes : blob length (`git cat-file -s`).
- lines : count of LF (0x0A) bytes (matches `wc -l`).
- extension : substring after the last '.' of the basename, without the
  leading dot, original case; empty for dotfiles / extensionless names.
- binary : blob containing a NUL (0x00) byte anywhere — excluded from text
  metrics and listed in binary-excluded.tsv.

## Allowed paths (written)

- `zcode_docs/tools/ZSB-B02/generate.py` — deterministic generator
- `zcode_docs/artifacts/ZSB-B02/text-metrics.tsv` — per-file text metrics
- `zcode_docs/artifacts/ZSB-B02/binary-excluded.tsv` — excluded binary files
- `zcode_docs/artifacts/ZSB-B02/extension-summary.tsv` — per-extension summary
- `zcode_docs/receipts/ZSB-B02.md` — this receipt

No path outside the issue allowlist is touched. No tracked file is
executed; the generator reads git objects via plumbing only.

## Artifacts / hashes

| artifact | columns | SHA-256 |
|---|---|---|
| text-metrics.tsv | path, extension, bytes, lines | `2af79b4faaaa6daf53c4366f008cf12247887d5ff3028e111f19e3bc4b37acbd` |
| binary-excluded.tsv | path, bytes, reason | `b4c28d3e73bd596b9d2844122a058c47612ded6c456ae9a2fd29e5490a9fb2c2` |
| extension-summary.tsv | extension, files, bytes, lines | `fddc04018507e7e647d07ff1d1ee12659898d01f8bbe915546bc0f324e547875` |

Note: extension is column 2 (not trailing) so an empty extension (dotfiles
/ extensionless names) does not leave a trailing tab after rstrip; all
rows are uniform 4-column records.

## Minimum proof

| check | result |
|---|---|
| total files | 348 |
| text files | 348 |
| binary files excluded | 0 (NUL-byte scan over all blobs; none found) |
| total bytes | 4415766 (== ZSB-B01 tree total) |
| total lines | 90531 |
| extension kinds | 18 |
| summaries equal per-file totals | true (ext files/bytes/lines sums == text-metrics sums) |
| two runs byte-identical | true (diff empty for all three artifacts) |
| `git diff --check` clean | true |

Independent spot checks (git direct): `.github/ISSUE_TEMPLATE/config.yml`
27 bytes / 1 line; `cmd/xnode/version.go` 2913 bytes / 83 line — match
text-metrics.tsv.

## Determinism

- No timestamps, absolute paths, host names or environment-derived data.
- All outputs sorted; every emitted line rstripped of trailing whitespace.

## Exclusions

No modification of `main`, `docs/**`, product code, migrations,
dependencies, workflows, Codex/PM branches, or another task directory.
No architecture/ownership/schema/contract/readiness/security/compliance
conclusions. This task is not a Codex prerequisite.
