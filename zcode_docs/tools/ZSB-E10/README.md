# ZSB-E10 — Go JSON codec type-flow index

Exact offline index of **encoding/json codec type-flow sites** in XUI
**production** Go code, built with `go/packages` + `go/types` using **object
identity** (never name/text matching): call sites are matched by `Info.Uses`
of the callee identifier against the canonical `encoding/json` objects looked
up once from the imported package scope (functions) and from the
`Encoder`/`Decoder` named types' method lists (`Encode`, `Decode`,
`UseNumber`); `RawMessage` sites match `Info.Uses` against the canonical
`RawMessage` `TypeName` object.

## What it records

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, generated files
  (header line matching `^// Code generated .* DO NOT EDIT\.$`), and sidecar
  content (`zcode_docs/`).
- **Codec sites** — `marshal` (`json.Marshal`/`json.MarshalIndent`),
  `unmarshal` (`json.Unmarshal`), `new_encoder` (`json.NewEncoder`),
  `new_decoder` (`json.NewDecoder`), `encoder_encode`
  (`(*json.Encoder).Encode`), `decoder_decode` (`(*json.Decoder).Decode`).
- **RawMessage sites** — every use of the `encoding/json.RawMessage` type
  name, with mechanical context (`struct_field`, `param_type`, `result_type`,
  `var_type`, `type_switch_case`, `conversion`, `composite_literal`,
  `nested_type`, `type_reference`).
- **Other encoding/json calls** — calls resolving to `encoding/json` but not
  in the contract set (e.g. `json.Valid`, `(*json.Decoder).UseNumber`),
  recorded so that ALL encoding/json calls reconcile with the independent AST
  scan.
- Per site: **enclosing declaration** (kind/receiver/name/position), every
  argument's static `go/types` type and source expression, the **codec
  operand** (value argument for encode-direction calls, decode-target
  argument for `Unmarshal`/`Decode`), its **pointer/value form** (`pointer`
  iff the static type is `*U`; `element_type` records `U`) and its **status**:
  `resolved` (concrete static type), `dynamic` (codec-relevant static type is
  an interface, incl. `any` — runtime value decides) or `unresolved`
  (`go/types` recorded no type). Dynamic/unresolved facts are recorded
  separately, never guessed into concrete types.
- **Receiver linkage** for `Encode`/`Decode`: `inline` (receiver is the
  `NewEncoder`/`NewDecoder` call), `variable` (receiver identifier resolves by
  object identity to a variable assigned by `NewEncoder`/`NewDecoder` — the
  constructor site is recorded; multiple assignments are recorded as
  ambiguous; unknown constructor recorded as `unresolved_constructor`), or
  `other_expression` (dynamic). Constructor sites list their linked
  encode/decode calls.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit> type_flow.json type_flow.tsv
./verify.sh <frozen-checkout> <source-commit> type_flow.json reconciliation.json
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_E10_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> \
         -out type_flow.json -tsv type_flow.tsv
```

## Independent cross-check

`astscan/` is a **stdlib-only** (`go/parser`, no `go/types`) import-aware AST
scan: it enumerates `json.Sym(...)` package-selector calls/references (local
import name resolved per file) and `.Encode(...)`/`.Decode(...)`/`.UseNumber`
method-call candidates in files importing `encoding/json`.
`verify.sh` reconciles those counts against the generator's object-identity
index and independently recomputes every input hash with shell `git show` +
`sha256sum`; it exits non-zero on any mismatch.

## Stop conditions

If any production package fails to type-check, or any production package/file
is not loaded, the generator stops and writes no artifact (no degradation to
regex or source repair). Field requirements and API compatibility are never
inferred.
