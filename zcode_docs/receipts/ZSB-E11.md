# ZSB-E11 receipt — Go test and subtest topology index

- **Issue:** wcyws/xui #448 (ZSB-E11) — Go test and subtest topology index
- **Task ID:** `ZSB-E11`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-E11-go-test-subtest-topology-index`
- **Worktree:** `/work/zcode-wt/E11`
- **Mailbox base (worktree starting HEAD):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

An exact offline index of the Go test topology: Test/Benchmark/Fuzz/Example
declarations in every git-tracked `*_test.go` file plus every nested
`t.Run` / `b.Run` / `f.Fuzz` call site. Pure navigation facts — no coverage,
quality, missing-case or completeness inference. Receiver types, enclosing
functions and entrypoint attribution are resolved by **go/types object
identity** (`Info.Types` / `Info.Uses` / `Info.Defs`), never text/name matching.
Literal names preserve exact spelling; dynamic names are recorded as verbatim
source expressions and never guessed.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree starting HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| input set | **all 70** git-tracked `*_test.go` files at the source base (nothing excluded) |
| test_go_files_sha256 (aggregate) | `5e0adc4443b4cdc9bde81420807b3428513e9de501a0ae7bb7345454bb2ce4e5` |

`test_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every input file (sorted), and the
artifact's `meta.input_files` additionally carries all 70 per-file hashes.
The aggregate and every per-file hash were recomputed independently with
shell `git show 772d0bb…:<path> | sha256sum` and match the generator exactly
(70/70). The input file list equals `git ls-tree -r --name-only 772d0bb… |
grep '_test\.go$'` exactly.

## Tool

`zcode_docs/tools/ZSB-E11/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-E11`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Loads the source module with `golang.org/x/tools/go/packages`
(`NeedName | NeedTypes | NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps |
NeedImports | NeedModule`, `Tests:true`, `BuildFlags:[-mod=readonly]`) so
internal test variants (`pkg [pkg.test]`) and external test packages
(`pkg_test [pkg.test]`) are both compiled with full type information. All Go
caches are kept OUTSIDE the repository (temp dir, or `$ZSB_E11_CACHE_DIR`);
dependencies are downloaded once, then analysis runs offline with
`GOPROXY=off GOFLAGS=-mod=readonly`.

```
./run.sh <frozen-checkout> <source-commit> <out.json> [out.tsv]
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E11/main.go` | `3832a0f9814e5d854caf799866cd889a93df0c3b795dfef03efe22695cdbdeae` |
| `tools/ZSB-E11/go.mod` | `924450ddfb15a499fbb477812a031aaa5867bf80773b087c3beefedba5896a84` |
| `tools/ZSB-E11/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-E11/README.md` | `003e1088224ae78cb4e80b639cf7077566e8e3837846fef31d38292ae57c1626` |
| `tools/ZSB-E11/run.sh` | `6b961c31901785d1935fe875b446433e525eddccbaffa25165b1f06e4585e697` |

`gofmt -l` clean; `go vet ./...` clean (offline, readonly).

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E11/test_topology.json` | 352814 | `63f2e7819d46445ea75f584086dc77a56a0adb200e16b749deb759cdea003c59` |
| `artifacts/ZSB-E11/test_topology.tsv` | 133525 | `ed4db99143da46983aac56e4a95632d56c7e18b397f424334dd04efeb2e8cc4a` |

JSON shape: stable `meta` block (task_id, source_base_commit, module_path,
go_directive, test_go_file_count, test_go_files_sha256, 70-entry `input_files`
hash table, entrypoint/name-kind counters, models, exclusions) plus four
sorted arrays — `entrypoints` (418), `run_fuzz_sites` (132),
`non_testing_run_fuzz_calls` (1), `unresolved_facts` (0). Every Run/Fuzz site
records `file`/`line`/`column`, `method`, `receiver_type`
(`*testing.T`/`*testing.B`/`*testing.F`), `name_kind`
(literal|dynamic|missing|not_applicable), exact `name` for literals, verbatim
`name_expr` for dynamics, `enclosing_function` (package path, receiver, name,
entrypoint|helper kind, file:line), `lexical_ancestor_sites`, `nesting_depth`,
`nesting_paths` (one per reaching entrypoint; dynamic segments rendered
`<dynamic:expr>`, never guessed), `entrypoints` (object-identity call-graph
attribution), `entrypoint_unresolved`, and the table-driven `inside_range_loop`
+ `range_loop` facts. `test_topology.tsv` is a flat view of the same facts
under a 26-column header (`record_type` ∈ entrypoint|run_site|fuzz_site|
non_testing_run_fuzz_call|unresolved_fact; trailing empty fields are trimmed
so no line carries trailing-tab whitespace).

## Key counts (all reconciled — see proof below)

| fact | value |
|---|---|
| entrypoints | 418 total = 408 test + 0 benchmark + 0 fuzz + 10 example |
| entrypoints matching the go-test signature | 418 (0 mismatches) |
| top-level functions in test files | 769 (351 helpers) |
| Run/Fuzz sites (testing receivers) | 132 = 45 literal + 87 dynamic (+0 missing, +0 not_applicable) |
| sites lexically inside a table-driven range loop | 87 |
| max nesting depth | 2 (3 sites: response_test.go:193, store/nodes/get_test.go:99, get_test.go:179) |
| helper-enclosed sites / entrypoint-unresolved sites | 0 / 0 |
| non-testing Run/Fuzz calls | 1 (`cmd/xnode/cli_test.go:249` `cmd.Run()`, `*os/exec.Cmd`) |
| unresolved facts | 0 |

## Independent AST count reconciliation

An independent probe (pure `go/parser`, no `x/tools`, no `go/types`, outside
the repo) over the same 70 tracked files:

| fact | probe | artifact |
|---|---|---|
| input files | 70 | 70 |
| Test / Benchmark / Fuzz / Example prefixes | 408 / 0 / 0 / 10 | 408 / 0 / 0 / 10 |
| go-test-signature matches | 418 | 418 |
| Run/Fuzz selector calls total | 133 | 132 sites + 1 non-testing = 133 |
| literal first arg | 45 | 45 |
| non-literal first arg | 87 | 87 dynamic |
| no-arg calls | 1 | the 1 non-testing `cmd.Run()` (testing `missing` = 0) |
| calls inside another Run/Fuzz call extent | 3 (response_test.go:193, get_test.go:99, get_test.go:179) | exactly those 3 `nesting_depth: 2` sites |

Every selector call is accounted for: 133 total = 132 testing sites + 1
non-testing; nothing guessed, nothing dropped. File coverage of the input set
is exact in both directions (the generator hard-fails if any input file is not
analyzed or any analyzed test file is outside the input set).

## Spot-checks against source (file:line, verbatim)

- `internal/controller/httpapi/common/response_test.go:193` —
  `t.Run(tt.name, …)` → dynamic `tt.name`, nesting path
  `TestWriteAPIResult / "context helper never emits empty id for nil or empty context value" / <dynamic:tt.name>`.
- `internal/controller/store/nodes/get_test.go:99` —
  `t.Run(fmt.Sprintf("invalid_%q", nodeID), …)` → dynamic expr recorded verbatim.
- `internal/controller/store/core/transactor_test.go:259` — `t.Run("begin", …)` → literal `begin`.
- `internal/controller/app/migrations_test.go:113` — literal preserved with
  exact spelling `nil context preserves invalid error and does not write`.
- `cmd/xnode/cli_test.go:85` — `t.Run(command, …)` → dynamic `command`,
  entrypoint `github.com/wcyws/xui/cmd/xnode.TestRun_InitAndBootstrapJSONShareOneInitResultPrinter`.
- `cmd/xnode/cli_test.go:249` — `err := cmd.Run()` → `non_testing_run_fuzz_calls`
  entry, receiver `*os/exec.Cmd`, never counted as a subtest.
- `internal/contracts/result/example_test.go:25` — `func ExampleResult_success()`
  → example entrypoint, package `…/result_test`, `test_package_kind: external`.

## Determinism / byte-identical proof (fresh caches, fresh out dirs)

| run | cache | output sha-256 (test_topology.json) |
|---|---|---|
| committed (run.sh, final code, fresh cache D) | `/tmp/zsb-e11-cacheD` | `63f2e7819d46445ea75f584086dc77a56a0adb200e16b749deb759cdea003c59` |
| E (run.sh, final code, fresh cache E) | `/tmp/zsb-e11-cacheE` | `63f2e7819d46445ea75f584086dc77a56a0adb200e16b749deb759cdea003c59` |
| F (run.sh, final code, fresh cache F) | `/tmp/zsb-e11-cacheF` | `63f2e7819d46445ea75f584086dc77a56a0adb200e16b749deb759cdea003c59` |
| independent clean clone (case 4 below) | shared | `63f2e7819d46445ea75f584086dc77a56a0adb200e16b749deb759cdea003c59` |

`cmp` of every pair of `test_topology.json` and `test_topology.tsv` →
**identical**. A clean `git clone` of the source at the same commit produces
the same bytes, proving the artifact depends only on the commit content. All
sorting is explicit (entrypoints by package/name/file/line; sites and other
arrays by file/line/column; nesting paths derived from sorted entrypoint keys);
no timestamps, host paths, absolute paths or map iteration order in any
artifact; repo-relative paths only.

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified on a throwaway clone (the frozen checkout
`/work/zcode-wt/src-E` was never modified; it was HEAD-`772d0bb…` and clean
before generation and is still clean):

| case | result |
|---|---|
| wrong HEAD (`-source-commit fd5eaca…`) | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree (`DIRTY_MARKER` added) | exit 1, `working tree not clean`, **no artifact** |
| not a work tree (`-source /tmp/zsb-e11-notgit`) | exit 1, `not a git repository`, **no artifact** |
| clean clone at `772d0bb…` | success; output byte-identical to the committed artifact |

## Stop conditions honored

All loaded packages (including test variants) type-checked cleanly with zero
errors, and the analyzed test files equal the 70-file input set exactly in both
directions. The generator stops (exit 1, no artifact) on any parse/type-check
failure, missing/extra file coverage, a Run/Fuzz site with no enclosing indexed
top-level function, or missing provenance. No coverage, quality or
missing-case inference is performed; dynamic names and unresolvable dispatch
are recorded as facts, never guessed.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E11/main.go
zcode_docs/tools/ZSB-E11/go.mod
zcode_docs/tools/ZSB-E11/go.sum
zcode_docs/tools/ZSB-E11/README.md
zcode_docs/tools/ZSB-E11/run.sh
zcode_docs/artifacts/ZSB-E11/test_topology.json
zcode_docs/artifacts/ZSB-E11/test_topology.tsv
zcode_docs/receipts/ZSB-E11.md
```

`git diff --name-only fd5eacae…HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E11/**`, `zcode_docs/receipts/ZSB-E11.md`).
No `main`, `docs/**`, `.github/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`, `go.mod`, `go.sum`), no another task directory, no
Codex/PM/Dependabot branches touched.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-E11/test_topology.json   # parses
git diff --check                                          # clean
git diff --name-only fd5eacae..HEAD                       # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E11/test_topology.json # 63f2e781…
gofmt -l zcode_docs/tools/ZSB-E11/                        # empty
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches or another task directory. No architecture, ownership, schema,
migration, contract, readiness, security, compliance, coverage or priority
conclusion. No labels changed, no PR opened/merged, no `gh`. No product
dependencies added (the generator's `golang.org/x/tools` requirement lives in
its own sidecar module only).

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
