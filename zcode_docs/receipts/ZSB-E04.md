# ZSB-E04 receipt — Go struct field and serialization-tag index

- **Issue:** wcyws/xui #441 (ZSB-E04) — Go struct field and serialization-tag index
- **Task ID:** `ZSB-E04`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-E04-go-struct-field-tag-index`
- **Worktree:** `/work/zcode-wt/E04`
- **Mailbox base (worktree starting HEAD):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

A searchable, mechanical inventory of every Go struct type and its fields
together with the raw, mechanically-parsed struct tags on each field, for all
XUI-owned **production** Go files. Pure navigation facts — no schema inference
and no tag interpretation or correction. Structs and fields are enumerated
directly from the parsed production AST (the AST is authoritative for positions
and tag literals), never from text matching.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree starting HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| package_count | `26` |
| struct_count | `130` (117 named, 13 anonymous) |
| field_count | `353` (2 embedded, 115 tagged) |
| tagged_field_count | `115` |
| tag keys present | `json` only (`tag_key_stats`: `{"json":115}`) |
| generated files excluded | `0` |

`prod_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production file (sorted). It was
recomputed independently with shell + `git ls-tree`/`sha256sum` and matches the
generator's value exactly. Inputs: git-tracked production `*.go`, `go.mod`,
`go.sum` at the source base; excluded `*_test.go`, `vendor/` (none present),
generated files (`// Code generated … DO NOT EDIT.` header, 0 found), and
sidecar `zcode_docs/**`.

## Tool

`zcode_docs/tools/ZSB-E04/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-E04`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Loads all production packages with `golang.org/x/tools/go/packages`
(`NeedName | NeedTypes | NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps |
NeedImports | NeedModule`, `Tests:false`, `BuildFlags:[-mod=readonly]`) purely as
a type-check gate; the struct/field/tag inventory is enumerated from the parsed
production AST (`packages.Syntax`) with parent tracking. All Go caches are kept
OUTSIDE the repository (temp dir, or `$ZSB_E04_CACHE_DIR`).

```
./run.sh <frozen-checkout> <source-commit> <out.json> [out.tsv]
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E04/main.go` | `ba61158f1d138a36bf7fc812a869e8f23b07674b1ff94082c07953f0be6c68b9` |
| `tools/ZSB-E04/go.mod` | `a1bda72aef544149e69699765d70bc8b25999713f589eb81718a0de98cecc28e` |
| `tools/ZSB-E04/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-E04/README.md` | `816ff1dd4905ad6ac0aab27d7292805aec9ec9cef9efd747827d00ad326657b6` |
| `tools/ZSB-E04/run.sh` | `579497c8339def6e6dc49ccdb935ec46cf3785fd1101cab1a22b6b9d6b6a6202` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E04/structs.json` | 190738 | `57f25adde3cc9872a76e77977c15f211ad877c60aa13d23027c4a4df844812bf` |
| `artifacts/ZSB-E04/fields.tsv` | 54753 | `fa78cdfab5da431069adccaaf91ba3490b502a4b893862761d5446df27147084` |

JSON shape: stable `meta` block (task_id, source_base_commit, module_path,
go_directive, prod_go_file_count, prod_go_files_sha256, package_count,
struct_count, field_count, tagged_field_count, struct_model, struct_key,
field_model, field_key, tag_model, tag_key_stats, tag_keys, resolution_model,
exclusions) plus a sorted `structs` array. Each struct records `package_path`,
repo-relative `file`/`line`/`column`, `name` (empty for anonymous), `kind`
(`named`/`anonymous`), `context` (where an anonymous struct appears, derived
mechanically from its parent AST node type; `type_declaration` for named),
`is_alias`, `field_count`, and a `fields` list. Each field records `name`,
`file`/`line`/`column`, source-rendered `type`, `exported`, `embedded`,
`tag_present`, and — when tagged — the exact `tag_literal` (source incl.
backticks), its `tag_string` (`strconv.Unquote` form), sorted distinct
`tag_keys`, and a `tags` list of mechanical entries: `{key, value, name,
options, raw}` where `value` is the exact content between quotes, `name` is the
part before the first comma, `options` are the comma-separated parts after it,
and `raw` is the exact `key:"value"` segment. Chunks that are not well-formed
`key:"value"` pairs are recorded raw in the entry's `malformed` list (0 found in
this codebase). TSV is a flat per-field view: `package_path, struct_file,
struct_line, struct_name, struct_kind, field_name, field_line, type, exported,
embedded, tag_keys, tag_literal, tag_present` (the always-populated
`tag_present` bool is the last column so empty tag cells never produce trailing
whitespace; `git diff --check` clean).

## Determinism / byte-identical proof

A fresh detached `git worktree add --detach <tmp> 772d0bb9` source checkout
(`/tmp/e04-src2`), analyzed with an independent cache (copy of the populated
GOMODCACHE, fresh GOCACHE/GOPATH) fully offline (`GOPROXY=off`,
`-mod=readonly`):

| run | checkout | cache | output sha-256 (structs.json) |
|---|---|---|---|
| primary | `/work/zcode-wt/src-E` (HEAD `772d0bb9`) | `/tmp/e04-cache` | `57f25adde3cc9872a76e77977c15f211ad877c60aa13d23027c4a4df844812bf` |
| C (fresh checkout+cache) | `/tmp/e04-src2` (HEAD `772d0bb9`) | `/tmp/e04-cacheC` | `57f25adde3cc9872a76e77977c15f211ad877c60aa13d23027c4a4df844812bf` |

`cmp` of both `structs.json` → **identical**; `cmp` of both `fields.tsv` →
**identical**. A stress loop on the same checkout (5 runs, re-verified with 3
more after a later TSV column-order fix) was also byte-identical (all
`57f25adde…`; the JSON was unchanged by the TSV-only fix). All sorting is explicit (structs by
`package_path, file, line, column`; fields by `line, column`; `tag_keys` sorted;
`tag_key_stats` map keys serialised via fixed struct field order). No timestamps,
absolute paths, or map order in any artifact; repo-relative paths only.

## Count reconciliation (independent AST count)

A separate, independent `go/parser.ParseFile(fset, …, SkipObjectResolution)`
pass over the same 83 production files recounts every `*ast.StructType` node
and every expanded field (one per declared name; embedded = 1) and must equal
the enumeration exactly; on mismatch the generator stops and writes no artifact.
Reconciled exactly: **structs 130 = 130, fields 353 = 353**. (A loose
`grep -rhoE 'struct\s*\{'` returns 340 but includes `*_test.go` and is not an
AST count — not authoritative.)

Representative fields source-checked verbatim against `internal/xraymodel/ir/types.go`:

- named tagged field `GlobalClient.Name` @ `ir/types.go:81` →
  `Name string ` + `` `json:"name,omitempty"` `` → recorded `line 81`, type
  `string`, `tag_literal `` `json:"name,omitempty"` `` `, entry `name="name"`,
  `options=["omitempty"]`.
- embedded tagged field `ResolvedInbound.InboundConfig` @ `ir/types.go:211` →
  `InboundConfig ` + `` `json:",inline"` `` → recorded `embedded=true`, name
  `InboundConfig`, `tag_literal `` `json:",inline"` `` `, entry `value=",inline"`,
  `name=""`, `options=["inline"]` (no correction — empty name before the comma is
  preserved raw).

Anonymous-struct classification (all `struct{}` sentinels/literals) contexts:
`composite_literal` 5, `chan_value` 4, `map_value` 4 (e.g.
`internal/controller/httpapi/common/decode.go:105` `&struct{}{}` →
`composite_literal`, 0 fields). 0 alias structs, 0 malformed tag chunks, 0
entries with null options.

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified:

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit fd5eacae…` on a checkout at `772d0bb9…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | append `DIRTY_MARKER` to a fresh worktree of the checkout | exit 1, `working tree not clean`, **no artifact** |
| not a work tree | `-source /tmp/e04-notgit` (non-git dir) | exit 1, `not a git repository`, **no artifact** |

The committed artifact was produced on a clean detached checkout whose HEAD
exactly equals the source base; the frozen read-only source checkout
`/work/zcode-wt/src-E` was verified clean (HEAD `772d0bb9…`) before generation
and was never modified.

## Stop condition honored

All **26** production packages loaded and type-checked cleanly (0 errors,
`p.Types`/`p.TypesInfo` non-nil for every XUI package); the union of analyzed
production files equals the 83-file input set exactly (no file missing, no
extra); the independent `go/parser` recount reconciled exactly. No tag required
semantic correction — the only present key is `json`, all values are
well-formed, and the `json:",inline"` embedded-tag empty-name case is preserved
verbatim rather than corrected. `go vet ./...` on the generator: clean.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E04/main.go
zcode_docs/tools/ZSB-E04/go.mod
zcode_docs/tools/ZSB-E04/go.sum
zcode_docs/tools/ZSB-E04/README.md
zcode_docs/tools/ZSB-E04/run.sh
zcode_docs/artifacts/ZSB-E04/structs.json
zcode_docs/artifacts/ZSB-E04/fields.tsv
zcode_docs/receipts/ZSB-E04.md
```

`git diff --name-only fd5eacae..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E04/**`, `zcode_docs/receipts/ZSB-E04.md`).
No `main`, `docs/**`, `.github/**`, product code (`cmd/**`, `internal/**`,
`web/**`, `go.mod`, `go.sum`), migrations, or another task directory touched.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-E04/structs.json          # parses
git diff --check                                            # clean
git diff --name-only fd5eacae..HEAD                         # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E04/structs.json         # 57f25adde…
./zcode_docs/tools/ZSB-E04/run.sh <frozen-checkout> <sha> structs.json fields.tsv
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches, or another task directory. No public contract, readiness, ownership,
provider, schema/migration, security, compliance, coverage or priority
conclusion. No semantic tag correction. No labels changed, no PR opened/merged,
no `gh`.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
