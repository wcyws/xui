# ZSB-C01 receipt — Go production symbol reference reverse index

- **Issue:** wcyws/xui #427 (ZSB-C01) — Go production symbol reference reverse index
- **Task ID:** `ZSB-C01`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-C01-go-prod-symbol-reference-index`
- **Worktree:** `/work/zw/C01`
- **Mailbox base (worktree HEAD):** `2da78db4712b14041600a23247e79417f6281da1`
- **Read-only frozen SOURCE base (analyzed):** `7eb22808a8b23309b3a0672a36fb3e179f7bdccf`
- **blocked_by:** none

## Value

An exact offline reverse index from XUI-owned **production** Go declarations to
their production reference sites. Pure navigation facts — no public-contract,
readiness, ownership, provider or completeness inference. Reference sites are
resolved by **go/types object identity** (`Info.Uses`), never text/name matching.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `7eb22808a8b23309b3a0672a36fb3e179f7bdccf` |
| mailbox base (PR target / worktree HEAD) | `2da78db4712b14041600a23247e79417f6281da1` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| package_count | `26` |
| declaration_count | `835` |
| reference_site_count | `2522` |
| generated files excluded | `0` |

`prod_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production file (sorted). It was
recomputed independently with shell + `git show`/`sha256sum` and matches the
generator's value exactly. Inputs: git-tracked production `*.go`, `go.mod`,
`go.sum` at the source base; excluded `*_test.go`, `vendor/` (none present),
generated files (`// Code generated … DO NOT EDIT.` header, 0 found), and
sidecar `zcode_docs/**`.

## Tool

`zcode_docs/tools/ZSB-C01/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-C01`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Uses `golang.org/x/tools/go/packages` with `NeedName | NeedTypes |
NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps | NeedImports | NeedModule`,
`Tests:false`, `BuildFlags:[-mod=readonly]`. All Go caches are kept OUTSIDE the
repository (temp dir, or `$ZSB_C01_CACHE_DIR`).

```
./run.sh <frozen-checkout> <source-commit> <out.json> [out.tsv]
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-C01/main.go` | `4ded14893343cbdf88028be03ecbd7eb12b55ac9525d6bcac99b04156af3d457` |
| `tools/ZSB-C01/go.mod` | `8e153809f7c6dc76125846b9c7a5ab41a03509f30ae9af682425cfa3b2b0e91f` |
| `tools/ZSB-C01/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-C01/README.md` | `c601adcc5e40ef302f2dceb7ba9ad605a27d0a9fc32e564585771b6bc1684384` |
| `tools/ZSB-C01/run.sh` | `2dacdf2e089094884e1ee1272ba12eb826d3f92760db5d99f6ec63fb2d76bd02` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-C01/references.json` | 686242 | `58d3b3f554c32440e2a9de8857d08ff2c05e26450a2e43c9be0f076f616b7162` |
| `artifacts/ZSB-C01/references.tsv` | 409406 | `863e0600da9828e7db1bd2c70c7120a882639fe36837eacd2989e425d9adf154` |

JSON shape: stable `meta` block (task_id, source_base_commit, module_path,
go_directive, prod_go_file_count, prod_go_files_sha256, package_count,
declaration_count, reference_site_count, declaration_model, declaration_key,
resolution_model, exclusions, how_classification, how_tags) plus a sorted
`declarations` array. Each declaration has the stable key
(`package_path`, `receiver`, `name`, `kind`), its declaration position
(`declaration_file`/`_line`/`_column`), `reference_count`, and a sorted
`reference_sites` list of `{file, line, column, how}`. `how` ∈
{`call`,`conversion`,`selector`,`address`,`assign`,`type`,`read`} is derived
mechanically from the identifier's immediate AST parent and the object kind. TSV
is a flat view: `package_path, receiver, name, kind, declaration_file,
declaration_line, reference_file, reference_line, reference_column, how`.

## Determinism / byte-identical proof (two independent clean frozen checkouts)

Two separate `git worktree add --detach <tmp> 7eb22808` checkouts, each with its
own GOCACHE/GOMODCACHE/GOPATH, analyzed offline (`GOPROXY=off`, `-mod=readonly`):

| run | checkout | output sha-256 (references.json) |
|---|---|---|
| A | `/tmp/c01-frozen-probe` (HEAD `7eb22808`) | `58d3b3f554c32440e2a9de8857d08ff2c05e26450a2e43c9be0f076f616b7162` |
| B | `/tmp/c01-frozen-run2` (HEAD `7eb22808`, own cache) | `58d3b3f554c32440e2a9de8857d08ff2c05e26450a2e43c9be0f076f616b7162` |

`cmp` of both `references.json` → **identical**; `cmp` of both `references.tsv`
→ **identical**. A 5-run stress loop on the same checkout was also byte-identical
(all `58d3b3f5…`). All sorting is explicit (declarations by
`package_path, receiver, name, kind, declaration_file, declaration_line,
declaration_column`; reference sites by `file, line, column, how`); the
position tiebreaker removes the only possible map-order dependence (blank `_`
declarations that share the stable key). No timestamps, absolute paths, or map
order in any artifact; repo-relative paths only.

## Object-identity resolution proof

Cross-package object identity holds within a single `packages.Load("./...")`
call: an object defined in one XUI package and used in another is the **same
`*types.Object` pointer** in `Info.Defs` and `Info.Uses`. The index was built
from `Info.Defs` (declarations) and matched against `Info.Uses` (reference
sites) by pointer identity — **no name/text matching**. Spot-checks against
source (file:line shown verbatim):

- `internal/contracts/errors` func `New` → site
  `internal/contracts/result/result.go:77` (`return errors.New(errors.CodeInternal, …)`), how `call`.
- `internal/contracts/errors` method `WithOp` → site
  `internal/node/state/core/migrate.go:220` (`WithOp("core.MigrateStateDB").`), how `call`.
- type usage → site `internal/contracts/bundle/bundle.go:320`
  (`func (r *ApplyResult) AddStage(s StageResult) …`), how `type`.
- qualified selector → site `internal/node/deploy/inspect_bundle.go:82`
  (`var decoded bundle.Bundle`), how `selector`.
- qualified type conversion → sites
  `internal/controller/store/credentials/get.go:78` and `list.go:80`
  (`Kind: credential.CredentialKind(kind)`), how `conversion`.

`how` distribution across all 2522 sites: `call` 940, `type` 812, `selector`
398, `read` 370, `conversion` 2; `address`/`assign` 0 (the production codebase
takes no `&` of, and performs no reassignment to, any XUI package-level
declaration from a reference site — verified by an independent `ast.Walk` probe
that re-implements the classifier and reproduces the counts exactly).

Unresolved/dynamic cases (reflection, `//go:linkname`, runtime string lookup,
dynamic dispatch to non-indexed interface methods, and any reference in
test/generated/vendor/sidecar files) are excluded by construction and are never
guessed (recorded in `meta.resolution_model`).

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified:

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit 2da78db4…` on a checkout at `7eb22808…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | add `DIRTY_MARKER` to the checkout | exit 1, `working tree not clean`, **no artifact** |
| not a work tree | `-source /tmp/c01-notgit` (non-git dir) | exit 1, `not a git repository`, **no artifact** |

The committed artifact was produced on a clean detached checkout whose HEAD
exactly equals the source base; the mailbox-base worktree `/work/zw/C01` was
never analyzed.

## Stop condition honored

All **26** production packages loaded and type-checked cleanly (0 errors,
`p.Types`/`p.TypesInfo` non-nil for every XUI package); the union of analyzed
production files equals the 83-file input set exactly (no file missing, no
extra). Had any package failed to type-check or any file been missing, the
generator would have stopped and written no artifact (no regex/source-repair
degradation). `go vet ./...` on the generator: clean.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-C01/main.go
zcode_docs/tools/ZSB-C01/go.mod
zcode_docs/tools/ZSB-C01/go.sum
zcode_docs/tools/ZSB-C01/README.md
zcode_docs/tools/ZSB-C01/run.sh
zcode_docs/artifacts/ZSB-C01/references.json
zcode_docs/artifacts/ZSB-C01/references.tsv
zcode_docs/receipts/ZSB-C01.md
```

`git diff --name-only 2da78db4..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-C01/**`, `zcode_docs/receipts/ZSB-C01.md`).
No `main`, `docs/**`, `.github/**`, product code (`cmd/**`, `internal/**`,
`web/**`, `go.mod`, `go.sum`), migrations, or another task directory touched.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-C01/references.json   # parses
git diff --check                                         # clean
git diff --name-only 2da78db4..HEAD                      # allowlist only
sha256sum zcode_docs/artifacts/ZSB-C01/references.json   # 58d3b3f5…
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches, or another task directory. No public contract, readiness, ownership,
provider, schema/migration, security, compliance, coverage or priority
conclusion. No labels changed, no PR opened/merged, no `gh`.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
