# ZSB-E02 receipt — Go named-type dependency graph

- **Issue:** wcyws/xui #439 (ZSB-E02) — Go named-type dependency graph
- **Task ID:** `ZSB-E02`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-E02-go-named-type-dependency-graph`
- **Worktree:** `/work/zcode-wt/E02`
- **Mailbox base (worktree HEAD before commit):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` (= `origin/zcode/docs-mirror`)
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

An exact offline **named-type dependency graph** of XUI-owned **production** Go
declarations, in both directions (type→referenced and referenced→type), plus the
complete node inventory and a separate non-XUI reference report. Pure navigation
facts — no public-contract, readiness, ownership, provider, schema/migration,
architecture/layering, security, compliance, coverage or priority inference.
Edges are resolved by **go/types object identity** (`Info.Defs`, `Info.Uses`),
never text/name matching. Cycles are recorded as facts only.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| go_mod_sha256 | `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf` |
| go_sum_sha256 | `774c268ff622c6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076` |
| package_count | `26` |
| generated files excluded | `0` |

`prod_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production file (sorted). It was
recomputed independently with shell + `git show 772d0bb…:<path>` | `sha256sum`
(83 files; command below) and matches the generator's value exactly.
`go_mod_sha256`/`go_sum_sha256` likewise recomputed via
`git show 772d0bb…:go.mod | sha256sum` and match exactly. `prod_go_files_sha256`
also matches the ZSB-C01 and ZSB-E02 sibling tools (same frozen source base),
independently corroborating the input set. Inputs: git-tracked production
`*.go`, `go.mod`, `go.sum` at the source base; excluded `*_test.go`, `vendor/`
(none present), generated files (`// Code generated … DO NOT EDIT.` header,
0 found), and sidecar `zcode_docs/**`.

## Tool

`zcode_docs/tools/ZSB-E02/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-E02`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Uses `golang.org/x/tools/go/packages` with `NeedName | NeedTypes |
NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps | NeedImports | NeedModule`,
`Tests:false`, `BuildFlags:[-mod=readonly]`. All Go caches are kept OUTSIDE the
repository (temp dir, or `$ZSB_E02_CACHE_DIR`).

```
./run.sh <frozen-checkout> <source-commit> <out-dir>
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E02/main.go` | `99a4dd9466af800454c232a2a7d155bad79753fd6b1354f5788ab730baf52070` |
| `tools/ZSB-E02/go.mod` | `16d9aaa34b155eae529b25bd3192b3982229bf8d95aa5d2f190cedc6dd366a4e` |
| `tools/ZSB-E02/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-E02/README.md` | `1e9427e25b019c031a828a2468d5a5130b0f854632f2f311c6590cef1fd36324` |
| `tools/ZSB-E02/run.sh` | `b87c22f4f02ee9de35a0c103d399bdbd9a8f9b0ab1bc3ddec2b2cab8f4eb231d` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E02/nodes.json` | 192189 | `c4686ad0dcabc9816b66f76709421a68adedc50074e6253f0b233281edc51720` |
| `artifacts/ZSB-E02/type_to_referenced.json` | 482093 | `3b3ba95fe7b60ea235818ab32dc5f4f655445349f4b3431fd5881832533116a3` |
| `artifacts/ZSB-E02/referenced_to_type.json` | 404180 | `e1c4f7a0fde684e8af3f5d0c204c284bc6accbe664f5e92c1acad894f2b401e0` |
| `artifacts/ZSB-E02/non_xui_type_references.json` | 542338 | `5076cfa3c0b5045c0a69455878949e6ca671f0c1da5c0c3f7e6eb1d447e9fe09` |
| `artifacts/ZSB-E02/summary.json` | 7200 | `0ea83f0be4ae8d509318092abdfdc81fef9a934f3413353e8ed217aa635dc83b` |

Each artifact carries a `provenance` block (task_id, source_base_commit,
module_path, go_directive, generator, prod_go_file_count, prod_go_files_sha256,
go_mod_sha256, go_sum_sha256, package_count) so it is independently verifiable;
`summary.json` carries the canonical `meta` (full models) + reconciled `counts`
+ explicit `reconciliation`.

**Shapes:**
- `nodes.json` — `nodes[]`, each `{node, outgoing_site_count}`. The complete
  node inventory (named types + function signatures).
- `type_to_referenced.json` — `nodes[]`, each `{node, outgoing_count,
  referenced[]}` where each group is `{type, role, site_count, sites[]}`.
- `referenced_to_type.json` — `types[]`, each `{type, incoming_count,
  referenced_by[]}`.
- `non_xui_type_references.json` — `items[]`, each `{site, source, category,
  type_text, referenced_pkg?}` with `category` ∈ {`external`, `predeclared`,
  `type_param`}.
- `summary.json` — `meta` + `counts` + `reconciliation`.

**Nodes** (stable key `package_path + receiver + name + kind` + repo-relative
`file`/`line`/`column`):
- every package-level named type (struct/interface/alias/signature +
  map/slice/array/pointer/chan/basic-underlying); and
- every package-level function signature (func / concrete method). Interface
  methods are part of their interface type declaration and are not separate
  nodes — references inside their signatures are attributed to the interface
  node.

**Edges** (one reference per site, both directions emitted): each reference,
inside a node's declaration-level type structure, to an XUI-owned package-level
named type, carrying the exact site and a mechanical role. Walked positions:
`TypeSpec` type-param constraints (role `constraint`) and RHS (initial role
`underlying`); `FuncDecl` receiver (`receiver`), type-param constraints
(`constraint`), parameters (`parameter`) and results (`result`). Function
**bodies**, package-level `var`/`const` declarations and struct tags are NOT
walked (they are not structural type dependencies; see ZSB-C01 / ZSB-E01).

## Reconciled counts

```
named_type_count        = 162   (struct 117, interface 26, basic 10, signature 7, alias 2)
function_signature_count= 422   (func 305, method 117)        [== ZSB-E01 declaration_count]
node_count              = 584   (= 162 + 422)
node_with_outgoing_count= 388
referenced_type_count   = 154   (distinct XUI named types with >=1 incoming edge)
edge_site_count         = 609
distinct_edge_count     = 602   (distinct (source,target,role))
distinct_node_pair_count= 582
self_edge_site_count    = 0     (no direct self-references observed; cycles, if any, are facts)
non_xui_reference_count = 1110  (external 147, predeclared 931, type_param 32)
total_type_reference_count = 1719

role_site_counts:
  field 88, embedded 3, parameter 158, result 84, receiver 117,
  constraint 0, element 157, key 0, underlying 2     (sum = 609 = edge_site_count)

non_xui_category_counts:
  external 147 (context 53, database/sql 27, net/http 24, time 12, os 9,
                encoding/json 7, io 6, net 4, golang.org/x/crypto/ssh 2, sync 2, ...)
  predeclared 931 (string 441, error 327, bool 63, byte 36, any 27, int 27, ...)
  type_param 32   (uses of generic type parameters T/U of Result[T])
```

Reconciliation (every walked named-type reference classified exactly once):

```
total_type_reference_count = edge_site_count + non_xui_reference_count
1719 = 609 + 1110                              -> match: true
forward_edge_site_sum = 609 = reverse_edge_site_sum = edge_site_count
sum(role_site_counts) = 609 = edge_site_count
all_endpoints_resolved = true (hard-checked during the walk)
```

`constraint 0` / `key 0` are facts, not gaps: the only type-parameter constraint
in the module is `any` (predeclared), recorded in `non_xui_type_references.json`;
the only named-key map is a package-level `var` initializer
(`statusByAPICode` in `httpapi/common/map.go`), which is a value declaration and
is not part of any node's declaration-level type structure (would yield role
`key` for a `type X map[APICode]int` definition — none exists).

## Object-identity resolution proof

Within a single `packages.Load("./...")` call, cross-package object identity
holds: a `*types.TypeName` defined in one XUI package and referenced in another
is the SAME pointer in `Info.Defs` and `Info.Uses`. Nodes come from
`Info.Defs[TypeSpec.Name]` (`*types.TypeName`) and `Info.Defs[FuncDecl.Name]`
(`*types.Func`). Referenced types come from `Info.Uses[Ident]` and
`Info.Uses[SelectorExpr.Sel]` and are matched against the node registry by
POINTER IDENTITY — no name/text matching. References to non-XUI named types
(external/stdlib, predeclared universe, type parameters) are recorded SEPARATELY
in `non_xui_type_references.json`; any XUI-owned `TypeName` outside the registry
or any `nil` resolution is a hard stop with NO artifact.

Spot-checks against source (file:line:column shown verbatim, resolved by object
identity):

- **field** — `CreateCredentialInput` → `CredentialKind`
  @ `internal/controller/credentials/create.go:25:11` (`Type CredentialKind`),
  role `field`.
- **embedded** — `CredentialUpdaterRepository` (interface) → `CredentialGetter`
  @ `internal/controller/credentials/update.go:32:2` (`CredentialGetter`), role
  `embedded`.
- **embedded** — `ResolvedInbound` (struct) → `InboundConfig`
  @ `internal/xraymodel/ir/types.go:211:2` (`InboundConfig \`json:",inline"\``),
  role `embedded`.
- **element** — `ResolvedInbound` → `GlobalClient`
  @ `internal/xraymodel/ir/types.go:214:12` (`Clients []GlobalClient`), role
  `element` (slice `Elem()`).
- **parameter/result** — `AndThen[T,U any](r Result[T], f func(T) Result[U]) Result[U]`
  → `Result` role `parameter` @ `result.go:128:26`, role `result` @ `:128:47`
  (inner signature) and `:128:58` (outer result); the surrounding generic
  instantiation is transparent so the `Result` type and its type arguments
  inherit the surrounding role.
- **receiver (generic)** — method `Result.IsOk` @ `result.go:57:20`
  (`func (r Result[T]) IsOk()`) → `Result` role `receiver` at `:57`; `T` is a
  type parameter → recorded as `type_param` in `non_xui_type_references.json`.
- **parameter/result (cross-pkg, interface method)** —
  `CredentialCreatorRepository` → `SSHCredential` role `parameter` @ `:34:26`
  and role `result` @ `:34:42` (`Create(context.Context, SSHCredential) (SSHCredential, error)`);
  `context.Context`/`error` recorded as `external`/`predeclared` (not edges).
- **underlying (alias)** — `BundleTargetValidationError` (alias) → `DomainError`
  @ `internal/node/deploy/bundle_target.go:87`, role `underlying`
  (`type BundleTargetValidationError = derrors.DomainError`).

## Determinism / byte-identical proof

Four fresh out-dirs analyzed via `run.sh` — three with the same populated
`GOCACHE`/`GOMODCACHE`/`GOPATH` and one with a completely separate, freshly
populated cache dir (`/tmp/zsb-e02-cache-fresh`) — all offline (`GOPROXY=off`,
`-mod=readonly`):

| run | cache | result vs committed |
|---|---|---|
| A `/tmp/e02-run1` | `/tmp/zsb-e02-cache` (baseline) | committed artifacts |
| B `/tmp/e02-run2` | `/tmp/zsb-e02-cache` | all 5 files byte-identical (`cmp` clean) |
| C `/tmp/e02-run3` | `/tmp/zsb-e02-cache` | all 5 files byte-identical |
| D `/tmp/e02-run4` | `/tmp/zsb-e02-cache-fresh` (independent) | all 5 files byte-identical |

A bare-binary run against an independent `git clone` of the source base at the
same commit produced output byte-identical to the `src-E` runs
(`CLONE_OUTPUT_IDENTICAL_TO_SRC-E`). All sorting is explicit (nodes, forward
groups, reverse groups, sites, roles, categories by fixed orderings). No
timestamps, absolute/host paths, or map iteration order in any artifact;
repo-relative paths only.

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact** (the output directory is created only after the whole
analysis succeeds). Verified (binary run with populated offline cache, against
an independent `git clone` at `772d0bb…`):

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit deadbeef…` on checkout at `772d0bb…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | append `DIRTY.txt` to the checkout | exit 1, `working tree not clean`, **no artifact** |
| not a work tree | `-source /tmp/e02-notgit` (non-git dir) | exit 1, `not a git repository`, **no artifact** |
| clean | `-source <clone> -source-commit 772d0bb…` | success, artifact produced, byte-identical to src-E |

The committed artifacts were produced on the clean detached checkout
`/work/zcode-wt/src-E` whose HEAD exactly equals the source base; the
mailbox-base worktree `/work/zcode-wt/E02` was never analyzed.

## Stop conditions honored

All **26** production packages loaded and type-checked cleanly (0 errors,
`p.Types`/`p.TypesInfo` non-nil for every XUI package); the union of analyzed
production files equals the 83-file input set exactly (no file missing, no
extra). Independently confirmed: `go vet ./...` on the source module exits 0
(`-mod=readonly`). Every walked named-type reference resolved by object identity;
every edge endpoint is in the node registry (`all_endpoints_resolved: true`).
`go vet`/`gofmt`/`go build` on the generator: clean. No edge required name
matching — all are type identity. Had any package failed to type-check, any
reference failed to resolve, an XUI type been missing from the registry, or the
counts failed to reconcile, the generator would have stopped and written no
artifact (no regex/name-match/source-repair degradation).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E02/main.go
zcode_docs/tools/ZSB-E02/go.mod
zcode_docs/tools/ZSB-E02/go.sum
zcode_docs/tools/ZSB-E02/README.md
zcode_docs/tools/ZSB-E02/run.sh
zcode_docs/artifacts/ZSB-E02/nodes.json
zcode_docs/artifacts/ZSB-E02/type_to_referenced.json
zcode_docs/artifacts/ZSB-E02/referenced_to_type.json
zcode_docs/artifacts/ZSB-E02/non_xui_type_references.json
zcode_docs/artifacts/ZSB-E02/summary.json
zcode_docs/receipts/ZSB-E02.md
```

`git diff --name-only fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E02/**`, `zcode_docs/receipts/ZSB-E02.md`);
`git diff --check fd5eacae…` clean. No `main`, `docs/**`, `.github/**`, product
code (`cmd/**`, `internal/**`, `web/**`, `go.mod`, `go.sum`), migrations, or
another task directory touched.

## Verification commands (re-runnable)

```
# Inputs / provenance
git -C /work/zcode-wt/src-E rev-parse HEAD                       # 772d0bb93401e62d52b9eaa272c89b810f413de6
git -C /work/zcode-wt/src-E status --porcelain                    # empty
# Independent input hash recompute (matches prod_go_files_sha256):
git -C /work/zcode-wt/src-E ls-tree -r 772d0bb93401e62d52b9eaa272c89b810f413de6 --name-only \
  | grep '\.go$' | grep -v _test | grep -v '^vendor/' | grep -v '^zcode_docs/' | sort \
  | while read -r p; do printf '%s\n' "$p"; \
      git -C /work/zcode-wt/src-E show 772d0bb93401e62d52b9eaa272c89b810f413de6:"$p" | sha256sum | cut -d' ' -f1; done \
  | sha256sum                                                        # 400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8
# Generator
./zcode_docs/tools/ZSB-E02/run.sh /work/zcode-wt/src-E 772d0bb93401e62d52b9eaa272c89b810f413de6 /tmp/e02-out
jq -e . zcode_docs/artifacts/ZSB-E02/summary.json                 # parses
jq -e . zcode_docs/artifacts/ZSB-E02/nodes.json                    # parses
sha256sum zcode_docs/artifacts/ZSB-E02/summary.json                # 0ea83f0b…
# Allowlist + clean tree
git -C /work/zcode-wt/E02 diff --name-only fd5eacae5c1bae9cd1002fca32a75e4f70656ef1   # allowlist only
git -C /work/zcode-wt/E02 diff --check fd5eacae5c1bae9cd1002fca32a75e4f70656ef1        # clean
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches, or another task directory. No public contract, readiness, ownership,
provider, schema/migration, security, compliance, coverage or priority
conclusion. No labels changed, no PR opened/merged, no `gh`. No product
dependencies added (generator uses only `golang.org/x/tools`, isolated in its
own `module zcode_docs/tools/ZSB-E02`).

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
