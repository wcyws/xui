# ZSB-B09 receipt — Go package inventory

- **Issue:** <https://github.com/wcyws/xui/issues/348>
- **Task ID:** `ZSB-B09` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3` (tree `d3677e864c5cd72f5dfe90991f3e3f1ca3dca829`)
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- **Branch:** `zcode/ZSB-B09-go-package-inventory`

## Input

- `go list -json ./...` executed against an ephemeral checkout of the frozen
  source tree, offline (`GOPROXY=off`), Go caches outside the repo.
- Source tree object SHA (input fingerprint): `d3677e864c5cd72f5dfe90991f3e3f1ca3dca829`.
- No absolute paths, timestamps, or environment data are written to artifacts
  (volatile `Dir`/`Module.Dir` fields are converted to module-relative paths).

## Tool

`zcode_docs/tools/ZSB-B09/build.py` — extracts the exact source tree via
`git archive <source-base>` (cwd-independent), runs `go list -json ./...`,
strips volatile fields, and writes sorted, deterministic views:

```
python3 build.py --repo <git-repo> --source-base f6f51dc66ed19dd08b32d64231741a7752e895d3 --out zcode_docs/artifacts/ZSB-B09
```

## Artifacts

| file | sha-256 |
|---|---|
| `artifacts/ZSB-B09/package_inventory.json` | `79203f33b5c18741ae34f5d16996273ea47968ec17970beab1f080eb70c1d6fb` |
| `artifacts/ZSB-B09/package_inventory.tsv` | `31b07e7b3436ff5463bee18550cb87e44aaff2d3aeba991df9d88abae1656be2` |
| `artifacts/ZSB-B09/summary.json` | `f1afcd305ede0418440be493b01c77b5a36a70645c76f3a8db7fcb6f55f7a60c` |

## Minimum proof

- Two consecutive runs into separate directories were byte-identical (`diff -r` clean).
- **26 packages / 81 Go files / 38 test Go files** — all packages under
  `github.com/wcyws/xui` represented; import path, module-relative dir, package
  name, Go/Cgo/test/xtest/ignored file lists, and doc recorded per package.
- `grep` for `/root`/`/tmp` across all three artifacts: clean (no absolute paths).
- All artifacts parse as valid JSON/TSV.
- Source commit + tree SHA recorded above; path allowlist + `git diff --check` clean.

## Changed paths (allowlist only)

- `zcode_docs/tools/ZSB-B09/build.py`
- `zcode_docs/artifacts/ZSB-B09/package_inventory.json`
- `zcode_docs/artifacts/ZSB-B09/package_inventory.tsv`
- `zcode_docs/artifacts/ZSB-B09/summary.json`
- `zcode_docs/receipts/ZSB-B09.md`

```
ZCODE_STATUS state=codex-review issue=348 branch=zcode/ZSB-B09-go-package-inventory pr=<pending> head=<pending> blocked_by=none
```
