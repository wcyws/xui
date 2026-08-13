# ZSB-B03 receipt — Executable and shebang inventory

- Issue: #343 (batch #339)
- Task ID: ZSB-B03
- Branch: zcode/ZSB-B03-exec-shebang
- PR target: zcode/docs-mirror (mailbox base 40728969c4d274e71e6dc9d476c44ee0ae5f341e)

> A committed file cannot embed its own commit SHA, so the exact PR head
> and PR number are recorded in the live-authoritative ZCODE_STATUS
> comment on Issue #343 and in the PR body. This receipt records only
> deterministic data.

## Frozen bases

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` (zcode/docs-mirror)

## Input

- git tree modes (`git ls-tree -rl`) + first line of every tracked file.
- Structural input SHA-256 (`git ls-tree -rl`): `5a0fe3dea05ced8441175d1a332588e7bd8174e9a76824fb370874b4d69f1722`

## Definitions

- executable : tree entry mode == 100755.
- shebang    : first line of a blob beginning with `#!`; recorded value is
  that first line with trailing whitespace removed. No tracked file is
  executed; content is read via `git cat-file` only.

## Allowed paths (written)

- `zcode_docs/tools/ZSB-B03/generate.py` — deterministic generator
- `zcode_docs/artifacts/ZSB-B03/executable-files.tsv` — mode 100755 files
- `zcode_docs/artifacts/ZSB-B03/shebang-files.tsv` — files whose first line is a shebang
- `zcode_docs/receipts/ZSB-B03.md` — this receipt

No path outside the issue allowlist is touched.

## Artifacts / hashes

| artifact | columns | SHA-256 |
|---|---|---|
| executable-files.tsv | path, mode, object_sha, size | `5a883f9beef007e0cb7922c344ff8fbbb21d3e625fb62ed1d856550f2f3c6493` |
| shebang-files.tsv | path, mode, object_sha, shebang | `006e23c36955bdfb3045691af39a0178fc848a79fb1ea5ea4add65165afaab19` |

## Results

Executable files (mode 100755) — 1:

| path | mode | object_sha | size |
|---|---|---|---|
| tools/install_xui_codex_skill.sh | 100755 | 841d77af5ed6e4f8c005c78e56bd558ef0f89f57 | 378 |

Shebang files — 2 (stable-sorted by path):

| path | mode | object_sha | shebang |
|---|---|---|---|
| docs/source/planning_v2.0/tools/audit_spec.py | 100644 | 91dc3eb8ebd5ce50196a2c78d80a66ef0cc42bc1 | #!/usr/bin/env python3 |
| tools/install_xui_codex_skill.sh | 100755 | 841d77af5ed6e4f8c005c78e56bd558ef0f89f57 | #!/usr/bin/env bash |

Note: 1 file is both executable and shebang-bearing
(`tools/install_xui_codex_skill.sh`); the other shebang file is not
executable (`audit_spec.py`, mode 100644).

## Minimum proof

| check | result |
|---|---|
| executable files (100755) | 1 |
| shebang files | 2 |
| stable sorted output (by path) | true |
| executed any tracked file | false (plumbing reads only) |
| blob SHA / first-line cross-check vs git | matches |
| two runs byte-identical | true (diff empty) |
| `git diff --check` clean | true |

## Determinism

- No timestamps, absolute paths, host names or environment-derived data.
- Outputs sorted; every emitted line rstripped of trailing whitespace.

## Exclusions

No modification of `main`, `docs/**`, product code, migrations,
dependencies, workflows, Codex/PM branches, or another task directory.
No architecture/ownership/schema/contract/readiness/security/compliance
conclusions. This task is not a Codex prerequisite.
