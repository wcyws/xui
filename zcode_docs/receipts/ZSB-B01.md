# ZSB-B01 receipt — Tracked-tree manifest

- Issue: #340 (batch #339)
- Task ID: ZSB-B01
- Branch: zcode/ZSB-B01-tracked-tree-manifest
- PR target: zcode/docs-mirror (mailbox base 40728969c4d274e71e6dc9d476c44ee0ae5f341e)

> A committed file cannot embed its own commit SHA, so the exact PR head
> and PR number are recorded in the live-authoritative ZCODE_STATUS
> comment on Issue #340 and in the PR body (per protocol: GitHub Issue is
> the real-time authority). This receipt records only deterministic data.

## Frozen bases

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` (zcode/docs-mirror)

## Input

- Command: `git ls-tree -rl f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Input SHA-256 (raw ls-tree output): `5a0fe3dea05ced8441175d1a332588e7bd8174e9a76824fb370874b4d69f1722`

## Allowed paths (written)

- `zcode_docs/tools/ZSB-B01/generate.py` — deterministic generator
- `zcode_docs/artifacts/ZSB-B01/tracked-tree-manifest.tsv` — manifest artifact
- `zcode_docs/receipts/ZSB-B01.md` — this receipt

No path outside the issue allowlist is touched. No execution of any
tracked file occurs; the generator only reads git objects via plumbing.

## Artifact

- `zcode_docs/artifacts/ZSB-B01/tracked-tree-manifest.tsv`
- Columns (TSV, header + data rows sorted by path): `mode`, `type`, `object_sha`, `size`, `path`
- Artifact SHA-256: `c1400c53e1267294adcb6ec4331fecef6d9fa367334cee326e09d99172a249e5`

## Minimum proof

| check | result |
|---|---|
| tracked paths | 348 |
| object type (all blobs) | blob x 348 |
| modes | 100644 x 347, 100755 x 1 |
| total size bytes | 4415766 |
| every tracked path unique | true (verified) |
| blob SHA + size sample match Git (cat-file) | true (verified, first/mid/last rows) |
| two runs byte-identical | true (diff empty) |
| `git diff --check` clean | true |

Sample cross-check (mode 100755 entry) matches `git ls-tree -rl` exactly:
`100755 blob 841d77af5ed6e4f8c005c78e56bd558ef0f89f57 378 tools/install_xui_codex_skill.sh`.

## Determinism

- No timestamps, absolute paths, host names or environment-derived data
  in artifact or generator.
- Every emitted line is rstripped of trailing whitespace; rows are sorted
  by path for stable output.

## Exclusions

No modification of `main`, `docs/**`, product code, migrations,
dependencies, workflows, Codex/PM branches, or another task directory.
No architecture/ownership/schema/contract/readiness/security/compliance
conclusions. This task is not a Codex prerequisite.
