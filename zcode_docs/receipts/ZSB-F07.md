# ZSB-F07 receipt — Go composite-literal construction index

- **Issue:** wcyws/xui #480 (ZSB-F07) — Go composite-literal construction index
- **Task ID:** `ZSB-F07`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-F07-go-composite-literal-index`
- **Worktree:** `/work/zcode-wt/F07`
- **Mailbox base (worktree starting HEAD):** `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- **Read-only frozen SOURCE base (analyzed):** `147231777d3e84e2519df8f27f4166bd506cc8be`
- **blocked_by:** none

## Value

A searchable, mechanical inventory of **every composite literal** in every
XUI-owned **production** Go file, with the enclosing callable, the static type
resolved by `go/types` identity, the repo-relative position, and the
keyed/positional element form. Named XUI structs are first-class records
carrying the canonical type identity block (ZSB-E02 type / ZSB-E04 struct
convention) so later joins stay exact; map/slice/array/anonymous/external
literals remain separately classified facts. Nothing is inferred — no defaults,
no completeness, no constructor preference; unknowns are never guessed.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `147231777d3e84e2519df8f27f4166bd506cc8be` |
| mailbox base (PR target / worktree starting HEAD) | `3ec596f13d83687e4157691b767dabb9d5fd3dee` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` (153 git-tracked `*.go` − 70 `*_test.go`; 0 generated excluded) |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| go_mod_sha256 | `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf` |
| go_sum_sha256 | `774c268ff622c6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076` |
| package_count | `26` |

`prod_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production file (sorted). It was
recomputed independently with shell + `git ls-tree` + `sha256sum` and matches
the generator's value exactly. Inputs: git-tracked production `*.go`, `go.mod`,
`go.sum` at the source base; excluded `*_test.go`, `vendor/` (none present),
generated files (`// Code generated … DO NOT EDIT.` header, 0 found), and
sidecar `zcode_docs/**`.

## Tool

`zcode_docs/tools/ZSB-F07/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-F07`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Loads all production packages with `golang.org/x/tools/go/packages`
(`NeedName | NeedTypes | NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps |
NeedImports | NeedModule`, `Tests:false`, `BuildFlags:[-mod=readonly]`); the
literal inventory is enumerated from the parsed production AST
(`packages.Syntax`) with ancestor tracking and typed via `Info.Types` by node
identity. All Go caches live OUTSIDE the repository (temp dir, or
`$ZSB_F07_CACHE_DIR`).

```
./run.sh <frozen-checkout> <source-commit> <out-dir>
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-F07/main.go` | `2f573eef4184927fc2308a2eac65655ed14d378096519dec34465b78e6569906` |
| `tools/ZSB-F07/go.mod` | `20d41274acd4187e1f10229f1f573f1449d98ae1eafea65291216f4ceb7ff0b6` |
| `tools/ZSB-F07/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-F07/README.md` | `e6a5449da0160d53d17209ead3739058db10d368fdd6c03aca3b379352f71def` |
| `tools/ZSB-F07/run.sh` | `20cd2e59ddff3be33d80d13027c65cf9b6c59490be9a83684f74c14cc75e59dd` |

`gofmt -l` clean; `go vet ./...` clean (go1.25.0).

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-F07/composite_literals.json` | 343165 | `9f0fe92c673724894ceb30179f74842e76f23d5ac9a04cf2677fdc927d61bbb9` |
| `artifacts/ZSB-F07/by_type.tsv` | 19590 | `96722d3b3668280485b684dfe6077605244ad0989b83b8645aa4915d7d6a663e` |
| `artifacts/ZSB-F07/summary.json` | 6540 | `05a23daa04a97e6f8a4116f148b9bb0c56aa69c8e2e57983e84d53a3fe1094fe` |

JSON shape: `composite_literals.json` = `provenance` block + `meta_ref:
"summary.json#meta"` + the sorted `literals` array (ZSB-E02 secondary-artifact
convention); `summary.json` = canonical `meta` + `counts` + explicit
`reconciliation` block. Each literal records `package_path`, repo-relative
`file`/`line`/`column` (of the type expression, or `{` when elided),
`callable` (`package_path`/`receiver`/`name`/`kind`
`func|method|func_lit|package_init`/declaration position — innermost enclosing
`FuncDecl`, `FuncLit`, or package-level `ValueSpec`), `class`
(`type_class_typekind`), `type_class` (`named_xui|named_external|anonymous`),
`type_kind` (`struct|map|slice|array`), `static_type` (`types.TypeString`,
package-NAME qualifier — ZSB-E02 `type_text` convention), `type_elided`,
`named_type` (canonical identity block; named XUI only, joinable with
ZSB-E02/ZSB-E04), `external_type` (`package_path`/`name`/`kind`, no invented
position), `element_count`, `keyed_elements`, `positional_elements`, `form`
(`keyed|positional|mixed|empty`), and `struct_fields` (source-order field
names, struct-kind keyed form only). `by_type.tsv` is a per-static-type
aggregation (18 columns ending in the always-populated `distinct_callables`
int; every row has exactly 18 tab-separated fields, no trailing whitespace).

## Counts / classification reconciliation

Total **329** composite literals over 57 of the 83 production files:

| classification | count |
|---|---|
| `named_xui_struct` | 291 (96 distinct named XUI struct types) |
| `named_external_struct` | 3 (`ssh.ClientConfig`, `net.Dialer`, `bytes.Buffer`) |
| `anonymous_slice` | 19 |
| `anonymous_map` | 11 |
| `anonymous_struct` | 5 |
| **sum** | **329** |

No `named_xui_map|slice|array`, `named_external_map|slice|array` or
`anonymous_array` literals exist at this base (explicit zero — the classes are
the exhaustive taxonomy, not an assumption). Forms: **173 keyed / 15
positional / 0 mixed / 141 empty** (sum 329). Elements: 547 = 501 keyed + 46
positional. Per-kind forms (mechanical cross-tab): struct 172 keyed / 127
empty; slice 15 positional / 4 empty; map 1 keyed / 10 empty — every
positional literal is a slice literal and no struct literal is positional.
Callable kinds: `func` 188, `method` 126, `func_lit` 1, `package_init` 14
(sum 329). `type_elided`: 22.

Independent reconciliation (second pass, built into the generator as a hard
gate): a fresh `go/parser.ParseFile(fset, …, SkipObjectResolution)` pass over
the same 83 files recounts CompositeLits, elements and KeyValueExprs **per
file** — reconciled exactly: **329 = 329 literals, 547 = 547 elements,
501 = 501 keyed** (per-file maps identical). A third, fully external
throwaway counter (`go/parser` script outside the generator, run against the
frozen checkout) reports `files=83 composite_literals=329 elements=547
keyed=501` — identical. Summary `reconciliation` block: all booleans `true`,
`unresolved_named_types: []`.

## Representative source checks (record ↔ source text)

- **Keyed named XUI struct** `cmd/xnode/bootstrap.go:71` —
  `install.InitNodeConfig{NodeID:…, AgentBinary:…, ServiceUser:…, UDSSocket:…,
  DryRun:…, StateDBPath:…, Root:…}` → recorded `class named_xui_struct`,
  `static_type install.InitNodeConfig`, `form keyed`, `element_count 7`,
  `struct_fields [NodeID AgentBinary ServiceUser UDSSocket DryRun StateDBPath
  Root]`, callable `parseInitConfig` (func, `bootstrap.go:57:6`),
  `named_type` decl `internal/node/install/bootstrap.go:20:6` — byte-identical
  to the same type's block in `ZSB-E02/nodes.json` and
  `ZSB-E02/referenced_to_type.json` (join verified).
- **Empty form** `cmd/xnode/bootstrap.go:69` — `install.InitNodeConfig{}` →
  recorded `form empty`, `element_count 0`.
- **Positional literal** `cmd/xnode/bootstrap.go:142` —
  `[]string{"bin","etc","etc/agent","var","opt","run","log","units"}` →
  recorded `class anonymous_slice`, `static_type []string`, `form positional`,
  `element_count 8`, `positional_elements 8`.
- **Anonymous map (keyed)** `internal/controller/httpapi/common/map.go:15` —
  `var statusByAPICode = map[APICode]int{APIInternalError: …, …}` (6 entries)
  → recorded `class anonymous_map`, `static_type map[common.APICode]int`,
  `form keyed`, `keyed_elements 6`, callable `package_init` (`map.go:15:5`).
- **Nested + elided literals** `internal/controller/sshtransport/dial.go:281`
  — `Context: []domainerrors.KeyValue{ {Key: "event", Value: "SSH_DIAL"}, … }`
  → outer recorded `class anonymous_slice`, `static_type
  []errors.KeyValue`, `form positional`, `element_count 4`; each inner
  `dial.go:282-285` recorded separately as `class named_xui_struct`,
  `static_type errors.KeyValue`, `type_elided true`, `form keyed`,
  `struct_fields [Key Value]`.
- **Named external struct** `internal/controller/sshtransport/dial.go:131` —
  `&ssh.ClientConfig{User:…, Auth:…, HostKeyCallback:…}` → recorded `class
  named_external_struct`, `external_type {package_path:
  golang.org/x/crypto/ssh, name: ClientConfig, kind: struct}`, `form keyed`,
  `struct_fields [User Auth HostKeyCallback]`, callable method
  `(*Dialer).Dial` (`dial.go:88:18`).
- **Package-level init** `internal/contracts/errors/errors.go:55` —
  `ErrInternal = &DomainError{Code: CodeInternal, Message: "internal error"}`
  → recorded `class named_xui_struct`, `form keyed`,
  `struct_fields [Code Message]`, callable `package_init` (`errors.go:55:2`),
  `named_type` decl `errors.go:87:6`.

## Determinism / byte-identical proof

| run | checkout | cache | composite_literals.json sha-256 |
|---|---|---|---|
| primary | `/tmp/f07-src` (HEAD `1472317…`) | fresh temp cache | `9f0fe92c673724894ceb30179f74842e76f23d5ac9a04cf2677fdc927d61bbb9` |
| B (fresh checkout+cache) | `/tmp/f07-src2` (HEAD `1472317…`) | `/tmp/f07-cache` | `9f0fe92c673724894ceb30179f74842e76f23d5ac9a04cf2677fdc927d61bbb9` |

`cmp` of all three artifacts between runs → **identical**; a stress loop of 3
further runs (runs 3–5, populated cache) was also byte-identical (all
`9f0fe92c…` / `96722d3b…` / `05a23daa…`). All sorting is explicit (literals by
`package_path, file, line, column`; by_type rows by `class, static_type`,
named/external package + name); JSON indent 2, `SetEscapeHTML(false)`, fixed
struct field order; count maps via Go's sorted map-key encoding. No
timestamps, absolute paths, or map iteration order; repo-relative paths only.

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified:

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit 3ec596f1…` on a checkout at `1472317…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | append `DIRTY_MARKER` to a fresh worktree of the checkout | exit 1, `working tree not clean`, **no artifact** (tree restored) |
| not a work tree | `-source /tmp/f07-notgit` (non-git dir) | exit 1, `not a git repository`, **no artifact** |

The committed artifact was produced on a clean detached checkout
(`/tmp/f07-src`, HEAD exactly `1472317…`, verified clean before generation)
and was never modified.

## Stop conditions honored

All **26** production packages loaded and type-checked cleanly (0 errors);
the union of analyzed production files equals the 83-file input set exactly
(no file missing, no extra); every composite literal had a `go/types` record
with struct/map/slice/array underlying type; every named XUI type resolved
canonically to a production declaration (`unresolved_named_types: []` — no
name-only resolution needed); the independent per-file recount reconciled
exactly. No literal required guessing, and no defaults/completeness/constructor
facts were inferred anywhere.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-F07/main.go
zcode_docs/tools/ZSB-F07/go.mod
zcode_docs/tools/ZSB-F07/go.sum
zcode_docs/tools/ZSB-F07/README.md
zcode_docs/tools/ZSB-F07/run.sh
zcode_docs/artifacts/ZSB-F07/composite_literals.json
zcode_docs/artifacts/ZSB-F07/by_type.tsv
zcode_docs/artifacts/ZSB-F07/summary.json
zcode_docs/receipts/ZSB-F07.md
```

`git diff --name-only 3ec596f..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-F07/**`, `zcode_docs/receipts/ZSB-F07.md`).
No `main`, `docs/**`, `.github/**`, product code (`cmd/**`, `internal/**`,
`web/**`, `go.mod`, `go.sum`), migrations, or another task directory touched.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-F07/composite_literals.json   # parses
jq -e . zcode_docs/artifacts/ZSB-F07/summary.json              # parses
git diff --check                                               # clean
git diff --name-only 3ec596f..HEAD                             # allowlist only
sha256sum zcode_docs/artifacts/ZSB-F07/*                       # table above
./zcode_docs/tools/ZSB-F07/run.sh <frozen-checkout> 1472317… <tmp-out-dir>
cmp <tmp-out-dir>/composite_literals.json zcode_docs/artifacts/ZSB-F07/composite_literals.json
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches, or another task directory. No public contract, readiness, ownership,
provider, schema/migration, security, compliance, coverage or priority
conclusion. No labels changed, no PR opened/merged, no `gh`.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
