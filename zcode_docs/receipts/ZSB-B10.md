# ZSB-B10 receipt — Go import graph

- **Issue:** <https://github.com/wcyws/xui/issues/350>
- **Task ID:** `ZSB-B10` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3` (tree `d3677e864c5cd72f5dfe90991f3e3f1ca3dca829`)
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- **Branch:** `zcode/ZSB-B10-go-import-graph`

## Input

- `go list -json ./...` metadata over an ephemeral checkout of the frozen
  source tree, offline (`GOPROXY=off`), Go caches outside the repo. Production
  `Imports`, `TestImports` and `XTestImports` are used per package.
- Source tree object SHA (input fingerprint): `d3677e864c5cd72f5dfe90991f3e3f1ca3dca829`.
- No absolute paths, timestamps, or environment data are written.

## Classification (fixed)

- `local` — import path equals or is under module path `github.com/wcyws/xui`.
- `stdlib` — first path element has no dot and is not local.
- `third_party` — first path element has a dot and is not local.

## Tool

`zcode_docs/tools/ZSB-B10/build.py` — extracts the exact source tree via
`git archive <source-base>` (cwd-independent), runs `go list -json ./...`, builds
deduplicated `(caller, imported)` edges with fixed classification, and writes
sorted, deterministic views:

```
python3 build.py --repo <git-repo> --source-base f6f51dc66ed19dd08b32d64231741a7752e895d3 --out zcode_docs/artifacts/ZSB-B10
```

## Artifacts

| file | sha-256 |
|---|---|
| `artifacts/ZSB-B10/import_graph.json` | `46a47c0d84c28ec035191fd0bcbf3ae067830e7d5476bd2c9f271cd14b07fdc6` |
| `artifacts/ZSB-B10/import_graph.csv` | `45a75918e132f486519d8eae42db4250d356844ba42c7117ecab751bd86d6ac3` |
| `artifacts/ZSB-B10/summary.json` | `32a5caee3c0b9989d3f445c64bacd4beaa5f5f359d063fcd4000a7d910420d5c` |

## Minimum proof

- Two consecutive runs into separate directories were byte-identical (`diff -r` clean).
- **363 unique deduplicated edges** across 26 known packages.
- Fixed classification by edge: **local 97 / stdlib 259 / third_party 7**.
- **Dangling local packages: 0** (every `local` import target resolves to a known package).
- **Explicit `go list` raw failures: 0** (ran clean, empty stderr).
- `grep` for `/root`/`/tmp` across all artifacts: clean. JSON/CSV parse OK.
- Source commit + tree SHA recorded above; path allowlist + `git diff --check` clean.

## Changed paths (allowlist only)

- `zcode_docs/tools/ZSB-B10/build.py`
- `zcode_docs/artifacts/ZSB-B10/import_graph.json`
- `zcode_docs/artifacts/ZSB-B10/import_graph.csv`
- `zcode_docs/artifacts/ZSB-B10/summary.json`
- `zcode_docs/receipts/ZSB-B10.md`

```
ZCODE_STATUS state=codex-review issue=350 branch=zcode/ZSB-B10-go-import-graph pr=<pending> head=<pending> blocked_by=none
```
