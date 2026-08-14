# ZSB-E04 — Go struct field and serialization-tag index

Exact, offline, searchable inventory of Go **struct types** and their **fields**
together with the raw, mechanically-parsed **struct tags** on each field, for
every XUI-owned **production** Go file. Built from the parsed production AST
(`go/packages` + `go/types` for the type-check gate; the AST is authoritative
for positions and tag literals). Pure mechanical facts — no schema inference and
no tag interpretation or correction.

## What it indexes

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, generated files
  (header line matching `^// Code generated .* DO NOT EDIT\.$`), and sidecar
  content (`zcode_docs/`).
- **Structs:** every `*ast.StructType` node, whether **named**
  (`type T struct{...}`) or **anonymous** (an inline struct literal used as a
  field/param/map/array/chan type, a composite-literal type, a conversion or
  type-assertion operand, etc.). Interface types are not structs and are not
  recorded.
- **Fields:** each struct field expanded to one record per declared name
  (`A, B int` yields two records sharing type and tag). A field with no names is
  an **embedded** field and yields one record whose name is the embedded type's
  right-most identifier (pointer/generic/selector syntax stripped).
- **Per field:** source-rendered `type`, `exported`, `embedded`, repo-relative
  `file`/`line`/`column`, and the tag — `tag_literal` (the exact source incl.
  backticks) and `tag_string` (its `strconv.Unquote` form) — plus a mechanical
  `tags` breakdown: each `key:"value"` entry records the exact quoted `value`,
  the part before the first comma as `name`, the comma-separated `options` after
  it, and the exact `raw` segment. Chunks that are not well-formed
  `key:"value"` pairs are recorded raw in the entry's `malformed` list — nothing
  is interpreted, normalised or corrected.

## Determinism / sorting

- Structs sorted by `package_path`, `file`, `line`, `column`.
- Fields sorted by `line`, `column` (source declaration order).
- `tag_keys` sorted; `tag_key_stats` is a stable map. JSON written with indent 2,
  `SetEscapeHTML(false)`, fixed struct field order. No timestamps, host paths, or
  map-order dependence; repo-relative paths only.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**.

## Stop conditions

If any production package fails to load or type-check, or any production
package/file is not loaded, the generator stops and writes no artifact. A
separate, independent `go/parser.ParseFile` pass recounts every `*ast.StructType`
node and every expanded field and must reconcile exactly with the enumeration;
any mismatch stops the generator and writes no artifact. (Tags are never
semantically corrected — malformed chunks are recorded raw.)

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> structs.json fields.tsv
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_E04_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> \
         -out structs.json -tsv fields.tsv
```
