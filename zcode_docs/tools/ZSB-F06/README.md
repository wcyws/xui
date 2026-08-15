# ZSB-F06 — Go callable signature catalog

Complete catalog of **XUI-owned production Go callable signatures**, built with
`golang.org/x/tools/go/packages` + `go/types` using **object identity**
(`Info.Defs`), never text/name matching. Every production function/method
declaration is emitted — **exported AND unexported** — with its canonical key,
package, repo-relative path/line/column, exported flag, receiver value/pointer
form, type parameters, ordered parameters/results (including unnamed fields),
variadic flag, and a full stable signature string. Pure signature facts — no
call-graph, reachability, ownership, or priority inference.

## What it records

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, sidecar
  (`zcode_docs/`), generated files (header line matching
  `^// Code generated .* DO NOT EDIT\.$`), and blank `func _` declarations
  (not callables; counted explicitly).
- **Declarations:** every production top-level `FuncDecl` — package-level
  funcs and concrete methods (declared with a receiver). Interface methods are
  part of their interface type declaration and are **not** indexed as callable
  declarations (same convention as ZSB-E01/ZSB-C01).
- **Canonical key** (single string, joins exactly with the ZSB-E01/ZSB-C01
  declaration model `package_path + receiver + name + kind`):
  - func: `github.com/wcyws/xui/internal/contracts/result.Err`
  - value-receiver method: `github.com/wcyws/xui/internal/contracts/result.(Result).Get`
  - pointer-receiver method: `github.com/wcyws/xui/internal/controller/store/core.(*HealthChecker).Health`

  i.e. `package.Symbol` / `(T).Method` / `(*T).Method`, with pointer and
  type-argument syntax stripped from the receiver base name exactly like the
  E01/C01 `receiver` field (also emitted flat as `receiver`). Duplicate
  canonical keys are a hard stop.
- **Signature string:** rendered from the go/types `*types.Signature`:
  `func [recv] Name[TypeParams](params) results`, with every named type
  qualified by its **full package path** (unambiguous, stable), variadic last
  parameter rendered `...T`, receiver name omitted when absent/blank, single
  unnamed result unparenthesized, unnamed parameters/results rendered as the
  bare type. The structured `params[]`/`results[]`/`type_params[]` fields
  carry the same facts without parsing the string (`name` empty string =
  unnamed).
- **Unresolved receivers:** every receiver and declaration must resolve via
  `Info.Defs` to a `*types.Func` with a `*types.Signature`; `counts.unresolved_receivers`
  is emitted explicitly and **must be empty** — any non-empty entry is a hard
  stop with no artifact.

## Provenance gate

`-source-commit` and `-mailbox-commit` are both **mandatory**. Before any
analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty;
4. `git -C <source> rev-parse --verify <mailbox-commit>^{commit}` succeeds and
   resolves exactly to `-mailbox-commit` (the mailbox base — the PR target —
   is an input whose existence is proven in the repository, same proof class
   as the source base; it is recorded in every JSON artifact's provenance).

On any mismatch — including a missing `-mailbox-commit` or a mailbox commit
unknown to the repository — it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> <mailbox-commit-sha> <out-dir>
./run.sh <frozen-checkout> <source-commit-sha> <mailbox-commit-sha> <out-dir> --ast-reconcile
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_F06_CACHE_DIR=<dir>`.

`--ast-reconcile` additionally runs the **second, independent pass**
(`-mode astcount`): a pure `go/parser` FuncDecl count (no go/types, no shared
enumeration code) reconciled against the emitted `callables.json` rows per
file and in total (blank `func _` excluded on both sides); mismatch exits
nonzero.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> -mailbox-commit <sha> -out <out-dir>
go run . -mode astcount -source <frozen-checkout> -source-commit <sha> -mailbox-commit <sha> -artifacts <out-dir>
```

## Output (`<out-dir>/`)

- `callables.json` — `provenance` + `meta_ref` + sorted `callables[]` (sorted
  by canonical key, then file/line/column).
- `callables.tsv` — one row per callable (same order), columns
  `key, package_path, receiver, name, kind, receiver_form, exported, file,
  line, column, variadic, type_param_count, param_count, result_count,
  signature`. (No provenance block by design — row data only; provenance
  lives in the JSON artifacts.)
- `summary.json` — canonical `meta` (provenance + models + full input file
  list with per-file sha256) plus reconciled `counts` (funcs/methods,
  receiver forms, exported/unexported, variadic, generics, unnamed
  params/results, blank exclusions, empty `unresolved_receivers`/`duplicate_keys`).

Provenance (`callables.json#provenance`, `summary.json#meta`) records
`task_id`, `source_base_commit`, **`mailbox_base_commit`**, `module_path`,
`go_directive`, `generator`, `prod_go_file_count`, `prod_go_files_sha256`,
`package_count`.

Determinism: repo-relative stable paths, explicit sorting everywhere, fixed
JSON (indent 2, no HTML escaping, trailing newline). No timestamps, host
paths, or map iteration order in any artifact.

## Stop conditions

If any production package fails to type-check, any production package/file is
not loaded, any receiver/declaration does not resolve via go/types, or any
duplicate canonical key appears, the generator stops and writes **no
artifact** (no degradation to regex or source repair).
