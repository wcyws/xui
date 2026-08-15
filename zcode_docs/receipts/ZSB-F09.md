# ZSB-F09 receipt — Go test resource-lifecycle helper index

- **Issue:** wcyws/xui #482 (ZSB-F09) — Go test resource-lifecycle helper index
- **Task ID:** `ZSB-F09`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-F09-go-test-lifecycle-index`
- **Worktree:** `/work/zcode-wt/F09`
- **Mailbox base (worktree HEAD at task start):** `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- **Read-only frozen SOURCE base (analyzed):** `147231777d3e84e2519df8f27f4166bd506cc8be`
- **blocked_by:** none; dependencies: none (no other sidecar artifact consumed)

## Value

An exact offline index of Go **test resource-lifecycle helper usage** for the
frozen source base: Test/Benchmark/Fuzz/helper **enclosures** and the resolved
**testing.T/B/F** calls to `Helper`, `Cleanup`, `TempDir`, `Setenv` and
`Parallel`, including the callback/binding shape of every `Cleanup` argument.
Pure navigation facts — **no coverage, isolation or quality inference**.
Every classification is resolved by **go/types object identity**
(`Info.Selections` / `Info.Uses`) inside ONE `go/packages` load with tests
enabled — never text/name matching. Dynamic receivers (selections on
non-testing interfaces) and non-testing lookalikes (same method name on
non-testing types/members) are separated facts with the runtime target
explicitly recorded as unknown, never guessed.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `147231777d3e84e2519df8f27f4166bd506cc8be` |
| mailbox base (PR target / worktree HEAD) | `3ec596f13d83687e4157691b767dabb9d5fd3dee` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| test_go_file_count | `70` (39 internal, 31 external) |
| test_go_files_sha256 | `5e0adc4443b4cdc9bde81420807b3428513e9de501a0ae7bb7345454bb2ce4e5` |
| go_mod_sha256 | `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf` |
| go_sum_sha256 | `774c268ff62266dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076` |
| package_count (plain, XUI-rooted) | `26` |
| test entrypoint functions | `418` (408 `Test*`, 0 `Benchmark*`, 0 `Fuzz*`, 10 `Example*`) |
| files not importing `testing` | `4` (`internal/contracts/result/example_test.go`, `internal/controller/httpapi/common/example_test.go`, `internal/node/install/fakes_test.go`, `internal/xraymodel/ir/example_test.go`) |

Each `*_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every file (sorted) — `go.mod`/`go.sum`
are hashed directly. All four were recomputed independently with shell +
`git show`/`sha256sum` from the git objects of the verified commit and match
the generator's values exactly. Inputs: git-tracked `*_test.go` files plus
`go.mod`/`go.sum` at the source base; excluded `vendor/` (none present) and
sidecar `zcode_docs/**`. Per-file content hashes are also embedded in
`test_files[].sha256` (70 entries).

## Tool

`zcode_docs/tools/ZSB-F09/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-F09`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). ONE `golang.org/x/tools/go/packages` load with
`NeedName | NeedTypes | NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps |
NeedImports | NeedModule`, `Tests:true`, `BuildFlags:[-mod=readonly]`,
pattern `./...`; each `*_test.go` file is type-checked exactly once in its
compiled variant (internal files in the `path [path.test]` variant, external
`package foo_test` files in the `path_test [path.test]` variant). All Go caches
are kept OUTSIDE the repository (temp dir, or `$ZSB_F09_CACHE_DIR`); deps
downloaded once, then offline (`GOPROXY=off`, `GOFLAGS=-mod=readonly`).

```
./run.sh <frozen-checkout> <source-commit> <mailbox-commit> <out.json> [out.tsv] [out.summary.json]
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-F09/main.go` | `c26f469887b4342d898cdeed8afd997f229fc654c6bc4ca5b3a2023d7fc1c035` |
| `tools/ZSB-F09/go.mod` | `bc5b9e6092c6ecf749b8b4c7cf2e7df1fe56a73ee6bc4019cacdb6b262500496` |
| `tools/ZSB-F09/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-F09/README.md` | `2a131e2b723f350a092d4233cce0f3c1d94531c21e11bd02bdc7f3e03c8fae05` |
| `tools/ZSB-F09/run.sh` | `8180e8270fbbfb55feb583d42b9c0e8edab5d6f1686a2531220a5deef6352887` |

`go vet ./...` on the generator: clean. `gofmt -l`: clean.

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-F09/test_lifecycle.json` | 385003 | `7d610de78ebb867eb8be58635b9f987b4d8eab0d93ec52473c3fd08387da8186` |
| `artifacts/ZSB-F09/test_lifecycle.tsv` | 96629 | `4d1a0b85e9a858bdef30aa3d1b48d12c6b3dade52b568ace53f92549cc5f9d2c` |
| `artifacts/ZSB-F09/summary.json` | 1604 | `45a78d72e49dba1d08cfbbdbacd9bd00981bbb58cda1373ab420dcf1f3228a93` |

JSON shape: stable `meta` block (task_id, source_base_commit,
mailbox_base_commit, module_path, go_directive, the three input hashes,
file/package/enclosure/site counts, method x classification counts,
site-form / receiver-binding / callback-shape distributions, the scope and
model strings, exclusions) plus four sorted arrays: `sites` (276),
`enclosures` (202), `test_files` (70), `lookalike_declarations` (2). Each site
carries `method`, `classification` (`resolved` | `dynamic_receiver` |
`non_testing_lookalike`), `site_form` (`call` | `value`), repo-relative
`file`/`line`/`column` (the **Sel** identifier position), `test_kind`
(`internal`/`external`), `test_package`, `package_under_test`,
`enclosing_function` + `enclosing_function_kind`
(`test`/`benchmark`/`fuzz`/`example`/`helper`/`package_top_level`),
`immediate_function_kind` (`top_level`/`func_literal`), `subtest_closure`,
`receiver_expr_kind`, `receiver_static_type`, `receiver_binding` (+detail:
parameter name, owner and 0-based position), `testing_receiver` (resolved),
`lookalike_kind`/`lookalike_object` (dynamic + lookalikes, with the runtime
target explicitly recorded as unknown), `arg_count`, and for `Cleanup` the
`callback` block (`shape` + resolved target name/object + declaration
file:line:column when inside the checkout). TSV is a flat 24-column view of
the same sites (276 rows + header); every row keeps all 24 columns with
absent optional values rendered as an explicit `-` placeholder (no trailing
whitespace).

## Counts (all reconciled)

- **sites:** 276 total = **271 resolved** + **5 dynamic_receiver** +
  **0 non_testing_lookalike**;
- **per helper kind:** `Helper` 154 (150 resolved + 4 dynamic), `Cleanup` 40
  (40 resolved), `TempDir` 82 (81 resolved + 1 dynamic), `Setenv` 0,
  `Parallel` 0 (no `Setenv`/`Parallel` selector exists in any tracked test
  file);
- **site forms:** 276 `call`, 0 `value` (no method-value bindings of the five
  helpers exist);
- **Cleanup argument shapes:** 39 `func_literal`, 1 `method_value`
  (`t.Cleanup(server.close)`), 0 named func / func variable / call result;
- **receiver bindings:** 276 `parameter` (each receiver identifier resolves to
  a parameter of its immediately enclosing function — 252 sites directly in a
  top-level function, 24 inside a func literal, 15 of those inside a `.Run(`
  subtest closure);
- **resolved testing receivers:** all 271 are `*testing.T` (no `testing.B`,
  `testing.F` or `testing.TB` receiver exists in the base);
- **enclosures containing sites:** 202 = 57 `test` + 145 `helper` (0
  `benchmark`, 0 `fuzz`, 0 `example`, 0 `package_top_level`); 198 of them
  declare a `*testing.T` parameter (57 test + 141 helper), the other 4 are the
  helpers taking the local `testingT` interface (below);
- **lookalike declarations:** 2 — the test-local interface `testingT`
  (`internal/node/install/fakes_test.go:145`) declares `Helper()` and
  `TempDir() string`; no concrete type in any test file declares any of the
  five method names, and no production file contains any of them (grep of the
  frozen tree: only a doc comment mentions `t.TempDir`).

## Object-identity resolution proof

Within the single `packages.Load(cfg, "./...")` with `Tests:true`, every
`*_test.go` file is type-checked exactly once in its compiled variant (the
generator asserts the walked test-file multiset equals the 70-file input set,
each exactly once, and every internal/external attribution against a loaded
production package path). Each candidate site is classified ONLY through
`Info.Selections` (field/method selections) and `Info.Uses` (package members):
a selection whose receiver base named type is declared in package `testing`
is `resolved`; a selection on any other interface is `dynamic_receiver`
(runtime target recorded as unknown); anything else (concrete method, field,
package member) is `non_testing_lookalike`. A selector that neither resolves
nor names a package member is an **ambiguous receiver identity** hard stop.
Spot-checks against source (file:line:col shown verbatim, all confirmed by
`sed`/`awk` on the frozen checkout):

- **top-level test, resolved TempDir** — `cmd/xnode/cli_test.go:188:12`
  (`temp := t.TempDir()`, enclosing `TestRealCLI_InitJSONPersistsIdentityAndRejectsDifferentID`,
  receiver `*testing.T`, binding `t of ... (position 0)`);
- **top-level test, external file** —
  `internal/controller/app/database_integration_test.go:16:40`
  (`DatabasePath: filepath.Join(t.TempDir(), "controller.db"),`, test_kind
  `external`, package under test `github.com/wcyws/xui/internal/controller/app`);
- **subtest closure** — `cmd/xnode/cli_test.go:90:14`
  (`root := t.TempDir()` inside `t.Run(..., func(t *testing.T) {...})` of
  `TestRun_InitAndBootstrapJSONShareOneInitResultPrinter`; immediate function
  `func_literal`, `subtest_closure: true`, binding
  `t of <func literal> (position 0)`);
- **helper enclosure with cleanup func literal** —
  `internal/controller/store/core/health_test.go:177:6`
  (`t.Cleanup(func() { _ = db.Close() })` inside a subtest closure of
  `TestHealthChecker_PreCanceledContextDoesNotOpenDatabase`; callback shape
  `func_literal`, decl at `177:14`);
- **cleanup method value** —
  `internal/controller/sshtransport/dial_external_test.go:251:4`
  (`t.Cleanup(server.close)` in helper `startTestSSHServer`; callback shape
  `method_value`, object
  `func (*...sshtransport_test.testSSHServer).close()`, declaration resolved
  to `dial_external_test.go:298:25` — `func (s *testSSHServer) close() {`);
- **dynamic receiver (separated, never guessed)** —
  `internal/node/install/fakes_test.go:31:11`
  (`dir := t.TempDir()` in helper `newMemFS(t testingT)`), plus
  `:30:4`, `:154:4`, `:171:4`, `:179:4` (`t.Helper()` in `newMemFS`,
  `writeDebianOSRelease`, `mkdir`, `writeBinary`): the static receiver is the
  test-local interface `testingT` (declared at `fakes_test.go:145`), so the
  runtime target is recorded as unknown; the file does not even import
  `testing`.

## Second pass: independent import-aware AST reconciliation

Built into the generator (and re-run externally with a separate throwaway
`go/parser`-only program against the committed artifact):

- generator-internal: `go/parser` re-parse of all 70 test files (no type
  information) re-enumerates every selector of the five names and re-resolves
  each file's import list; the multiset must equal the typed classification
  multiset and each file's `testing`-import fact must agree, else stop with no
  artifact — **passed** (276 == 276, 0 mismatches, 70/70 imports agree);
- external re-check on the final tree: `ast-sites=276 artifact-sites=276
  files=70 imports-ok=true mismatches=0`;
- text cross-check: `grep -oE '\.(Helper|Cleanup|TempDir)\('` over the tracked
  test files finds 154 + 40 + 82 = **276** occurrences (0 for `Setenv`/
  `Parallel`); the only other occurrences of the five names in test files are
  the two `testingT` interface method declarations (counted as
  `lookalike_declarations`, not sites).

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>`, mandatory `-source-commit <sha>` and
`-mailbox-commit <sha>` and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified (direct `go run .`, caches pre-populated,
offline):

| case | command basis | result |
|---|---|---|
| wrong HEAD | `-source-commit 3ec596f…` on a clean checkout at `1472317…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | untracked `DIRTY_MARKER` in the checkout (removed after) | exit 1, `working tree not clean`, **no artifact** |
| not a work tree | `-source /tmp/f09-notgit` (non-git dir) | exit 1, `not a git repository`, **no artifact** |

The committed artifact was produced on the clean detached frozen checkout
`/tmp/f09-src` (HEAD verified == `1472317…`, `status --porcelain` empty);
the mailbox-base worktree `/work/zcode-wt/F09` was never analyzed (it is
recorded in `meta.mailbox_base_commit` only).

## Test packages load and type-check

The generator hard-stops on any load/type error in any XUI package or test
variant and asserts every input test file is type-checked exactly once in its
compiled variant (stop condition of the Issue). Independently,
`go vet ./...` on the frozen checkout (exit 0) re-proves that all 26 plain
packages and every test variant load and type-check.

## Determinism / byte-identical proof

Two full runs, caches outside the repository, offline (`GOPROXY=off`,
`-mod=readonly`):

| run | checkout | cache | test_lifecycle.json sha-256 |
|---|---|---|---|
| A (committed) | `/tmp/f09-src` (HEAD `1472317…`) | `/tmp/f09-shared-cache` | `7d610de78ebb867eb8be58635b9f987b4d8eab0d93ec52473c3fd08387da8186` |
| B | fresh `git clone` + `checkout --detach 1472317…` at `/tmp/f09-run2` | fresh `/tmp/f09-cache-run2` | `7d610de78ebb867eb8be58635b9f987b4d8eab0d93ec52473c3fd08387da8186` |

`cmp` of both `test_lifecycle.json` → **identical**; `cmp` of both
`test_lifecycle.tsv` → **identical** (`4d1a0b85…`); `cmp` of both
`summary.json` → **identical** (`45a78d72…`). All sorting is explicit (sites
by `file, line, column, method, classification, site_form`; enclosures by
`file, name`; test_files by `file`; lookalike_declarations by `file, line,
column, name`); maps are key-sorted by `encoding/json`. No timestamps, host
paths, absolute paths or environment ordering in any artifact; repo-relative
paths only; JSON indent 2, trailing newline.

## Stop conditions honored

All 26 plain XUI packages and every test variant loaded and type-checked
cleanly (0 errors; `p.Types`/`p.TypesInfo` non-nil); the union of
type-checked `*_test.go` files equals the 70-file input set with each file
present exactly once; every internal/external attribution was asserted against
a loaded production package path; the AST/typed multiset and import
reconciliation passed; the per-file, per-enclosure and per-classification
count reconciliations passed; no ambiguous receiver identity occurred. Had any
of these failed, the generator would have stopped and written no artifact (no
regex/name-heuristic degradation).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-F09/main.go
zcode_docs/tools/ZSB-F09/go.mod
zcode_docs/tools/ZSB-F09/go.sum
zcode_docs/tools/ZSB-F09/README.md
zcode_docs/tools/ZSB-F09/run.sh
zcode_docs/artifacts/ZSB-F09/test_lifecycle.json
zcode_docs/artifacts/ZSB-F09/test_lifecycle.tsv
zcode_docs/artifacts/ZSB-F09/summary.json
zcode_docs/receipts/ZSB-F09.md
```

`git -C /work/zcode-wt/F09 diff --name-only 3ec596f..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-F09/**`, `zcode_docs/receipts/ZSB-F09.md`);
`git diff --check` clean. No `main`, `docs/**`, `.github/**`, product code
(`cmd/**`, `internal/**`, `web/**`, `migrations/**`, root `go.mod`/`go.sum`),
or another task directory touched.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-F09/test_lifecycle.json   # parses
jq -e . zcode_docs/artifacts/ZSB-F09/summary.json          # parses
git diff --check                                            # clean
git diff --name-only 3ec596f13d83687e4157691b767dabb9d5fd3dee..HEAD   # allowlist only
sha256sum zcode_docs/artifacts/ZSB-F09/test_lifecycle.json  # 7d610de7…
cd zcode_docs/tools/ZSB-F09 && go vet ./...                 # clean
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, migrations,
Codex/PM/Dependabot branches, the frozen source checkout, or another task
directory. No public contract, readiness, ownership, architecture, schema,
migration, security, compliance, legal, **coverage, isolation or quality**
conclusion. No labels changed, no PR opened/merged, no `gh`, no push. No
product dependencies added (`golang.org/x/tools` is a generator-side
dependency inside the sidecar module only).

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
