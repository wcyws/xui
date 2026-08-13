# ZSB-B11 receipt — Go exported declaration index

- **Issue:** <https://github.com/wcyws/xui/issues/349>
- **Task ID:** `ZSB-B11` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3` (tree `d3677e864c5cd72f5dfe90991f3e3f1ca3dca829`)
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- **Branch:** `zcode/ZSB-B11-go-exported-decl-index`

## Input

- Go AST (`go/parser` + `go/ast`) over tracked **production** (non-`_test.go`)
  Go files of an ephemeral checkout of the frozen source tree.
- Source tree object SHA (input fingerprint): `d3677e864c5cd72f5dfe90991f3e3f1ca3dca829`.
- 81 production Go files parsed; none skipped.

## Exported declaration kinds

- `type` — exported `TypeSpec`.
- `func` — exported `FuncDecl` (functions, and methods flagged `is_method=true`
  with the receiver type name).
- `var` / `const` — exported `ValueSpec` names.

## Tool

`zcode_docs/tools/ZSB-B11/build.go` (module `zsb-b11`, stdlib only) — extracts
the exact source tree via `git archive <source-base>` (cwd-independent), parses
every production `.go` file, collects exported declarations, and writes sorted,
deterministic views:

```
cd zcode_docs/tools/ZSB-B11 && go run . --repo <git-repo> --source-base f6f51dc66ed19dd08b32d64231741a7752e895d3 --out zcode_docs/artifacts/ZSB-B11
```

## Artifacts

| file | sha-256 |
|---|---|
| `artifacts/ZSB-B11/exported_declarations.json` | `6b0dddb72af30b4ae4913a45a54e0d6895105476ff824cd5ea69c3240fedf575` |
| `artifacts/ZSB-B11/exported_declarations.tsv` | `04fd30bf7b97354b6cff19c96e508fc6356b0583e9c86957ebb5a1166120b67e` |
| `artifacts/ZSB-B11/summary.json` | `446cc1009b63bd16bc6dc1db952664ea0537d4686cbe6a792ae4835de992ebfe` |

## Minimum proof

- Two consecutive runs into separate directories were byte-identical (`diff -r` clean).
- **455 exported declarations** across **25 packages** (out of 81 production files).
- By kind: **type 135 / func 171 / var 19 / const 130**.
- Records sorted by (package, file, line, name, kind); each record carries package,
  name, kind, module-relative file, line, and (for methods) receiver type.
- **AST / `go/doc` agreement sample** (`internal/node/install`, the package with
  the most exports): every AST-declared exported name (60) is recognized by
  `go/doc` (`ast_subset_of_doc = true`; common = 60). Doc extras are embedded/
  promoted methods and unexported symbols, not AST disagreements.
- `grep` for `/root`/`/tmp` across all artifacts: clean. JSON/TSV parse OK.
- Source commit + tree SHA recorded above; path allowlist + `git diff --check` clean.

## Changed paths (allowlist only)

- `zcode_docs/tools/ZSB-B11/go.mod`
- `zcode_docs/tools/ZSB-B11/build.go`
- `zcode_docs/artifacts/ZSB-B11/exported_declarations.json`
- `zcode_docs/artifacts/ZSB-B11/exported_declarations.tsv`
- `zcode_docs/artifacts/ZSB-B11/summary.json`
- `zcode_docs/receipts/ZSB-B11.md`

```
ZCODE_STATUS state=codex-review issue=349 branch=zcode/ZSB-B11-go-exported-decl-index pr=<pending> head=<pending> blocked_by=none
```
