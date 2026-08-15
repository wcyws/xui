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
./run.sh <frozen-checkout> <source-commit> <mailbox-commit> <out-dir>
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-F07/main.go` | `b6a19a9948b4b2cc88f3fac2e204f000c6af6c12a2cf27f3740f9584815734d7` |
| `tools/ZSB-F07/go.mod` | `20d41274acd4187e1f10229f1f573f1449d98ae1eafea65291216f4ceb7ff0b6` |
| `tools/ZSB-F07/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-F07/README.md` | `9c5c0b0ea7a77b413dcff6927a813ecf4c9381b6bb063bfc32939fc4d7879574` |
| `tools/ZSB-F07/run.sh` | `c0df2c0a34669d64e8e5ec6b9f916d502ad28932d560dbce57949e927fddc9e9` |

`gofmt -l` clean; `go vet ./...` clean (go1.25.0).

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-F07/composite_literals.json` | 343236 | `dc9e99030e95125fad9721df3b4ed7d67ad70323decda4972bc467c5c33fa069` |
| `artifacts/ZSB-F07/by_type.tsv` | 19590 | `96722d3b3668280485b684dfe6077605244ad0989b83b8645aa4915d7d6a663e` |
| `artifacts/ZSB-F07/summary.json` | 6611 | `3c5d99c388d1f2d5b42e97e3d9ba4d4e76a969d74e9bab6adbc1af7bc47e04be` |

JSON shape: `composite_literals.json` = `provenance` block + `meta_ref:
"summary.json#meta"` + the sorted `literals` array (ZSB-E02 secondary-artifact
convention); `summary.json` = canonical `meta` + `counts` + explicit
`reconciliation` block. The `provenance` / `meta` blocks record the task ID,
the exact source-base commit, the exact mailbox-base commit
`3ec596f13d83687e4157691b767dabb9d5fd3dee`, module path, go directive,
input hashes and package count; `by_type.tsv` is a flat aggregation and
carries no provenance block. Each literal records `package_path`, repo-relative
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
| primary | `/tmp/f07r-src` (HEAD `1472317…`) | fresh temp cache | `dc9e99030e95125fad9721df3b4ed7d67ad70323decda4972bc467c5c33fa069` |
| B (fresh cache) | `/tmp/f07r-src` (HEAD `1472317…`) | second fresh temp cache | `dc9e99030e95125fad9721df3b4ed7d67ad70323decda4972bc467c5c33fa069` |

`cmp` of all three artifacts between the two fresh runs → **identical**
(`dc9e9903…` / `96722d3b…` / `3c5d99c3…`), and each is `cmp`-identical to the
newly committed artifacts. All sorting is explicit (literals by
`package_path, file, line, column`; by_type rows by `class, static_type`,
named/external package + name); JSON indent 2, `SetEscapeHTML(false)`, fixed
struct field order; count maps via Go's sorted map-key encoding. No
timestamps, absolute paths, or map iteration order; repo-relative paths only.

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>`, mandatory `-source-commit <sha>` and
mandatory `-mailbox-commit <sha>` and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty; (4) `-mailbox-commit` is a full
40-char lowercase hex SHA and
`git -C <source> cat-file -e <mailbox-commit>^{commit}` succeeds (mailbox-base
input-existence proof, same proof class as the source base). On any mismatch
it exits `1` and writes **no artifact**. Verified:

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit 3ec596f1…` on a checkout at `1472317…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | append `DIRTY_MARKER` to a fresh worktree of the checkout | exit 1, `working tree not clean`, **no artifact** (tree restored) |
| not a work tree | `-source /tmp/f07-notgit` (non-git dir) | exit 1, `not a git repository`, **no artifact** |
| missing mailbox base (flag) | `-mailbox-commit` omitted | exit 1, `-mailbox-commit is required (mandatory)`, **no artifact, no out-dir** |
| missing mailbox base (run.sh) | `run.sh <src> <commit> <out-dir>` (3 args) | exit 2, usage line, **no artifact, no out-dir** |
| mailbox commit not in repo | `-mailbox-commit 0000…0000` | exit 1, `does not exist in the repo object database (cat-file -e)`, **no artifact, no out-dir** |
| abbreviated mailbox sha | `-mailbox-commit 3ec596f1` | exit 1, `must be a full 40-char lowercase hex SHA-1`, **no artifact, no out-dir** |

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

## Rework note (2026-08-15, Codex fixed-head finding on PR #491 head `3b6f9375`)

- **Finding:** "Frozen contract requires exact mailbox commit in deterministic
  artifact provenance. run.sh/main.go/artifacts record source commit but omit
  mailbox base `3ec596f13d83687e4157691b767dabb9d5fd3dee`."
- **Fix:** added a **mandatory** `-mailbox-commit` input to the generator and
  a 4th mandatory positional argument to `run.sh` (hard fail before any
  analysis/output when missing); the gate additionally proves the mailbox
  commit exists in the repo object database
  (`git cat-file -e <sha>^{commit}`, full 40-hex SHA required) — the same
  input-existence proof class as the source base; `mailbox_base_commit` is now
  recorded in `composite_literals.json#provenance` and `summary.json#meta`
  (`by_type.tsv` carries no provenance block and is byte-unchanged);
  `README.md` documents the new input/gate/usage.
- **Evidence:** artifacts regenerated at frozen source base
  `1472317…` with mailbox base `3ec596f…`; two fresh-cache runs byte-identical
  and `cmp`-equal to the committed artifacts
  (`dc9e9903…` / `96722d3b…` / `3c5d99c3…`); semantic diff vs the previous
  artifacts: exactly one key added (`mailbox_base_commit`) per JSON, literals
  array, counts and reconciliation blocks identical (329 literals, 547
  elements = 501 keyed + 46 positional — unchanged); negative tests above
  (missing mailbox input at flag and run.sh level, non-existent and
  abbreviated mailbox sha) all exit non-zero writing no artifact; `gofmt -l`
  and `go vet` clean; `jq -e` parses both JSONs.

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
./zcode_docs/tools/ZSB-F07/run.sh <frozen-checkout> 1472317… 3ec596f… <tmp-out-dir>
cmp <tmp-out-dir>/composite_literals.json zcode_docs/artifacts/ZSB-F07/composite_literals.json
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches, or another task directory. No public contract, readiness, ownership,
provider, schema/migration, security, compliance, coverage or priority
conclusion. No labels changed, no PR opened/merged, no `gh`.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
