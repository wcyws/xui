# ZSB-F08 receipt — Go error observation and wrapping index

- **Issue:** wcyws/xui #481 (ZSB-F08) — Go error observation and wrapping index
- **Task ID:** `ZSB-F08`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-F08-go-error-observation-index`
- **Worktree:** `/work/zcode-wt/F08`
- **Mailbox base (worktree HEAD at start):** `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- **Read-only frozen SOURCE base (analyzed):** `147231777d3e84e2519df8f27f4166bd506cc8be`
- **blocked_by:** none; dependencies: none (no other sidecar artifact consumed)

## Value

An exact offline index of Go error **observation** and **wrapping** call sites:
`errors.Is`, `errors.As`, `errors.Join`, `errors.Unwrap`, and `fmt.Errorf`
(split into `%w`-wrapping / non-`%w` / dynamic-format buckets). Pure
navigation facts — no error-contract, correctness, quality, readiness,
ownership, security, coverage or priority inference. Recognition uses
**import-aware go/types identity** (`Info.Uses` on the callee identifier,
restricted to the function objects of package path `errors` / `fmt`) — never
text/name matching — so aliased imports such as `stderrors "errors"` are
handled exactly and same-name methods/fields of other types are rejected by
construction.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `147231777d3e84e2519df8f27f4166bd506cc8be` |
| mailbox base (PR target / worktree HEAD) | `3ec596f13d83687e4157691b767dabb9d5fd3dee` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| test_go_file_count | `70` (39 internal, 31 external) |
| test_go_files_sha256 | `5e0adc4443b4cdc9bde81420807b3428513e9de501a0ae7bb7345454bb2ce4e5` |
| go_mod_sha256 | `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf` |
| go_sum_sha256 | `774c268ff6226dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076` |
| package_count | `26` (production) |
| file_count | `153` (83 production + 39 internal + 31 external test) |
| generated files excluded | `0` |

Each `*_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every file (sorted) — `go.mod`/`go.sum`
are hashed directly. The input set is the git-tracked list at the verified
commit (`git ls-tree -r`), excluding `vendor/` (none present), sidecar
`zcode_docs/**`, and generated files (0 found). The values coincide with the
ZSB-E03 receipt's because no tracked `*.go`/`go.mod`/`go.sum` file changed
between the two source bases (`git diff --name-only 772d0bb..1472317 -- '*.go'`
is empty; go.mod/go.sum unchanged), corroborating both computations.

## Tool

`zcode_docs/tools/ZSB-F08/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-F08`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). ONE `golang.org/x/tools/go/packages` load with
`NeedName | NeedTypes | NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps |
NeedImports | NeedModule`, `Tests:true`, `BuildFlags:[-mod=readonly]`,
pattern `./...`. Production files are walked exactly once in their plain
package, each `*_test.go` exactly once in its compiled variant (internal in
`path [path.test]`, external `package foo_test` in `path_test [path.test]`),
internal/external attribution from the package clause asserted against the
compiled variant (same model as ZSB-E03). All Go caches live OUTSIDE the
repository (temp dir, or `$ZSB_F08_CACHE_DIR`); deps downloaded once, then
offline (`GOPROXY=off`, `GOFLAGS=-mod=readonly`).

```
./run.sh <frozen-checkout> <source-commit> <mailbox-commit> <out.json> [out.tsv] [out.summary.json]
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-F08/main.go` | `e532a51ee975b444e4d6c393d241ae1baaeb9ee74e5ab2ae147a1f686d66f057` |
| `tools/ZSB-F08/go.mod` | `8f1b2f93f04259ca24c22795d81d98e9573104711ec2c401b80337aa6abe038a` |
| `tools/ZSB-F08/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-F08/README.md` | `8b0e974b1f54512e5678e6c60a4b13d08d404f478304f6bc76b3e09439ab69af` |
| `tools/ZSB-F08/run.sh` | `a6bf5da5fa6265ceeefc89a5ff4f7362b7988e7727f05ad8f1a39cc842f537ad` |

`go vet ./...` on the generator: clean. `gofmt -l`: clean.

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-F08/error_observations.json` | 374811 | `4e65f779bdf6efe3f99755187fc016ef6443c6b99a1457a9491badedffc0952a` |
| `artifacts/ZSB-F08/error_observations.tsv` | 124558 | `c2cd08be3e08e0955016c5015d627b3b7d8147898c78e469cdaf8e0fd0e0d2d2` |
| `artifacts/ZSB-F08/summary.json` | 1739 | `29a0b05f8eabc7ad0620937dfad74d7222a863dca97cc8780f923e14f6695ebe` |

JSON shape: stable `meta` block (task_id, source_base_commit,
mailbox_base_commit, module_path,
go_directive, all four input hashes, file/package/observation counts,
operation/file-class counts, resolution/attribution/format models, exclusions,
no_judgment) plus a sorted `observations` array and a sorted per-`files`
summary array. Each observation carries: `operation`, `wrap` (fmt.Errorf only:
`w` | `non_w` | `dynamic_format`), repo-relative `file`/`line`/`column`
(callee-expression start), `file_class` (`production` | `internal_test` |
`external_test`), `test_kind`, `compiled_package`, `package_under_test`,
`enclosing_declaration` (`Recv.Method` for methods; `""` + kind
`package_top_level` outside every top-level function; test files additionally
get the mechanical `test`/`benchmark`/`fuzz`/`example`/`helper` classification
by name prefix only), `err_expr`/`target_expr` exact source text, and the
statically resolved facts:

- `errors.Is` — `target_status` `resolved` (142) with
  `target_resolved_object` (`pkgpath.Name` via `Info.Uses` identity),
  `target_object_kind` (`var` 141 / `const` 1), `target_scope`
  (`package` 86 / `local` 56), `target_static_type`; or `dynamic` (12, e.g.
  `derrors.New(...)` call results — never guessed).
- `errors.As` — `target_static_type`, mechanically pointer-peeled
  `as_base_type`/`as_pointer_depth`, `as_base_kind` (`named_type` 114 /
  `alias` 5 — Go type aliases as statically written, e.g.
  `deploy.BundleTargetValidationError = derrors.DomainError`,
  `os.PathError = fs.PathError`), `as_resolved_type_object`,
  `as_type_owner` (`module` 92 / `stdlib` 21 / `external` 6).
- `errors.Join` — every argument as a wrapped expression (22 total: 18
  resolved, 4 dynamic); a variadic spread would be marked `spread` (0 occur).
- `errors.Unwrap` — the operand as one wrapped expression (7 resolved).
- `fmt.Errorf` — the exact constant format string (go/types constant value of
  the first argument), `verb_count`, and the expressions mapped to `%w` verbs
  by a mechanical fmt-verb scanner (`%%` none, other verbs one, `*` width/
  precision one each before the verb's own argument, `%[n]v` explicit
  indexing); 12 `%w` calls with 12 wrapped expressions (8 resolved, 4
  dynamic). Non-`%w` Errorf (35) is separately counted and NEVER guessed as
  wrapping; a non-constant format would be `dynamic_format` (0 occur) and
  never classified either way; a `%w` verb without an argument would be
  `arg_missing` (0 occur).

TSV: flat view, 338 rows + header, same fields comma-joined for wrapped
expressions; trailing empty fields are trimmed per row (ragged rows, same rule
as ZSB-E10) so the artifact carries no trailing whitespace. `summary.json`:
counts (per operation, per file class, resolution status breakdowns) for quick
auditing.

## Counts

| operation | production | internal test | external test | total |
|---|---|---|---|---|
| `errors.Is` | 30 | 79 | 45 | **154** |
| `errors.As` | 9 | 63 | 47 | **119** |
| `errors.Join` | 10 | 0 | 1 | **11** |
| `errors.Unwrap` | 0 | 2 | 5 | **7** |
| `fmt.Errorf(w)` | 7 | 4 | 1 | **12** |
| `fmt.Errorf(non_w)` | 11 | 9 | 15 | **35** |
| `fmt.Errorf(dynamic_format)` | 0 | 0 | 0 | **0** |
| **total** | **67** | **157** | **114** | **338** |

Resolved vs dynamic/unresolved: `errors.Is` targets 142 resolved (141 var +
1 const; 86 package-scope + 56 local) / 12 dynamic; `errors.As` targets 1
resolved / 118 dynamic (`&v` shapes — the statically resolved fact is the
target TYPE: 114 named_type + 5 alias, 0 interface/basic); wrapped expressions
41 total (33 resolved, 8 dynamic: Join 18/4, Errorf-`%w` 8/4, Unwrap 7/0).

## Count reconciliation (independently recomputed)

All of the following hold exactly (jq + an independently coded recount):

- `.observations | length` == `.meta.observation_count` ==
  `sum(.files[].observation_count)` == **338**; `.files | length` == **153**;
- per-file-class sums: production **67**, internal_test **157**,
  external_test **114** (columns of the table above add up row- and
  column-wise);
- **independent second pass (in-tool, hard gate):** a separately coded
  `ast.Walk` traversal re-derives every per-file per-bucket candidate count
  from the same type-checked syntax and compares with the emitted records;
  any drift is a hard stop with no artifact (it ran clean on the committed
  artifact);
- **external independent recount:** a separately written probe using a
  different recognition path (`types.Func.FullName()` membership instead of
  `Pkg().Path()`+`Name()`, `Tests:true` load of `./...`, walk-once) yields
  exactly `errors.Is=154, errors.As=119, errors.Join=11, errors.Unwrap=7,
  fmt.Errorf=47` (= 12 `w` + 35 `non_w` + 0 `dynamic_format`), **total 338** —
  identical to the artifact;
- text-grep corroboration: `fmt.Errorf(` greps to 47 (18 production + 29
  test) — matches 12+35; bare `errors.Is/As/Join/Unwrap(` greps higher (348
  occurrences incl. 9 comment lines and 53 string-literal mentions) because
  text matching cannot exclude comments/strings — exactly why recognition is
  AST + go/types identity only;
- TSV rows 338 + header == JSON observations.

## Object-identity resolution proof

Recognition is `Info.Uses[calleeIdent]` must be a `*types.Func` whose defining
package path is `errors` (name in Is/As/Join/Unwrap) or `fmt` (Errorf). This
resolves through the import graph, so **aliased imports work**: the frozen base
uses `stderrors "errors"` in `internal/controller/sshtransport/{dial.go,
manager.go, dial_test.go, dial_external_test.go, manager_test.go}` and
`internal/xraymodel/ir/example_test.go`; those files contribute 19
observations, 12 of them invoked through the `stderrors` alias — those 12
are what a plain text grep for `errors\.` would miss (the other 7 are plain
`fmt.Errorf` calls a text grep sees), e.g.
`internal/controller/sshtransport/dial_test.go:208` `stderrors.Is(err,
syscall.ECONNREFUSED)` — emitted with
`target_resolved_object: syscall.ECONNREFUSED` (kind const, type
`syscall.Errno`). Same-name members of other types (e.g. a struct method
named `Is`) resolve to objects with a different package path and are rejected
by construction. Spot-checks against source (file:line verbatim, confirmed
with `awk` on the frozen checkout):

- **errors.Is, production, package-scope stdlib sentinel** —
  `internal/controller/httpapi/common/decode.go:105` →
  `if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {`;
  `target_resolved_object: io.EOF` (var, package, `error`).
- **errors.Is, production, local var target** —
  `internal/controller/app/database.go:57` →
  `if contextErr := ctx.Err(); contextErr != nil && !errors.Is(cause, contextErr) {`;
  resolved object `…/internal/controller/app.contextErr` (var, local).
- **errors.Is, external test, module sentinel** —
  `internal/contracts/result/example_test.go:59` →
  `if errors.Is(err, derrors.ErrNotFound) {`; resolved object
  `github.com/wcyws/xui/internal/contracts/errors.ErrNotFound`, enclosing
  `ExampleResult_failureWithDomainError` (example), file_class external_test.
- **errors.Is, dynamic target (never guessed)** —
  `internal/controller/app/database_test.go:299`
  `errors.Is(err, derrors.New(storecore.CodeDBUnhealthy, ""))` →
  `target_status: dynamic`.
- **errors.As, production, named type** —
  `internal/contracts/errors/errors.go:243` → `if errors.As(cause, &existing) {`;
  `as_base_type …errors.DomainError`, `as_base_kind named_type`, depth 2,
  owner module.
- **errors.As, alias target** — `internal/node/deploy/bundle_target_test.go:469`
  `errors.As(err, &validationErr)` → base `…deploy.BundleTargetValidationError`,
  `as_base_kind alias` (declared `= derrors.DomainError`).
- **errors.Join, production, all args resolved** —
  `internal/controller/app/database.go:58` →
  `cause = errors.Join(cause, contextErr)` (both wrapped exprs resolved,
  local vars).
- **errors.Join, dynamic arg** — `internal/node/state/core/state.go:48` →
  `cause = errors.Join(cause, fmt.Errorf("close database after %s failure: %w", phase, closeErr))`
  — second arg dynamic (call result); the nested `fmt.Errorf` is itself
  indexed separately at the same line with wrap `w` and wrapped expr
  `closeErr` (resolved).
- **errors.Unwrap, external test** — `internal/controller/app/migrations_test.go:171` →
  `if errors.Unwrap(domainErr) != domainErr.Err {` (operand resolved).
- **fmt.Errorf %w, production, method** —
  `internal/controller/store/core/transactor.go:62` →
  `return fmt.Errorf("core.Transactor.WithTx: begin transaction: %w", err)`;
  enclosing `Transactor.WithTx` (method), wrapped expr `err` resolved.
- **fmt.Errorf %w, multi-verb mapping** — `internal/node/install/fs.go:138` →
  `return fmt.Errorf("%w; failed to clean staging file %q: %v", primary, path, cleanupErr)`;
  verb_count 3, exactly one wrapped expr `primary` (resolved) — `%q`/`%v` args
  are NOT recorded as wrapping.
- **fmt.Errorf non-%w (separately counted, never guessed as wrapping)** —
  `cmd/xnode/bootstrap.go:90` → `return fmt.Errorf("upgrade requires -agent-binary")`
  (wrap `non_w`, 0 verbs).

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>`, mandatory `-source-commit <sha>` and
mandatory `-mailbox-commit <sha>` (the accepted mailbox base / PR-target
commit, recorded in every artifact's provenance) and before any analysis
verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty; (4)
`git -C <source> rev-parse --verify <mailbox-commit>^{commit}` succeeds and
resolves to exactly the declared full mailbox SHA (input-existence proof, same
exactness class as the source base). On any mismatch it exits 1 and writes
**no artifact**. Verified (direct `go run .`, caches pre-populated,
offline):

| case | command basis | result |
|---|---|---|
| wrong HEAD | `-source-commit 3ec596f…` on the clean checkout at `1472317…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | untracked `DIRTY_MARKER` added to the checkout | exit 1, `working tree not clean`, **no artifact** (marker removed after) |
| not a work tree | `-source /tmp/f08-notgit` (non-git dir) | exit 1, `not a git repository`, **no artifact** |
| missing mailbox base (rework) | `-mailbox-commit ""` (flag omitted/empty) | exit 1, `-mailbox-commit is required (mandatory)`, **no artifact**; `run.sh` without the mailbox arg exits 2 (usage) |
| nonexistent mailbox base (rework) | `-mailbox-commit deadbeef…` (no such object) | exit 1, `mailbox commit … does not exist in repository (rev-parse --verify …^{commit})`, **no artifact** |
| wrong mailbox object type (rework) | `-mailbox-commit <tree sha of 3ec596f>` | exit 1, `expected commit type, but the object dereferences to tree type`, **no artifact** |

The committed artifact was produced on a clean detached frozen checkout of
`1472317…` (`status --porcelain` empty, HEAD verified BEFORE generation;
originally `/tmp/f08-src`, recreated at `/tmp/f08rw-src` for the rework — a
local clone of the repo object database, detached at the same commit); the
mailbox-base worktree `/work/zcode-wt/F08` was never analyzed.

## Determinism / byte-identical proof

Two full runs, each with caches outside the repository, offline after
population (`GOPROXY=off`, `-mod=readonly`):

| run | checkout | cache | error_observations.json sha-256 |
|---|---|---|---|
| A | `/tmp/f08rw-src` (HEAD `1472317…`) | fresh temp cache | `4e65f779bdf6efe3f99755187fc016ef6443c6b99a1457a9491badedffc0952a` |
| B | `/tmp/f08rw-src` | fresh `/tmp/f08rw-cache-b` | `4e65f779bdf6efe3f99755187fc016ef6443c6b99a1457a9491badedffc0952a` |

`cmp` of both runs → **identical** for `error_observations.json`,
`error_observations.tsv` (`c2cd08be…`) and `summary.json` (`29a0b05f…`);
each is byte-identical to the newly committed artifact at
`zcode_docs/artifacts/ZSB-F08/`. Versus the pre-rework committed artifacts,
the two JSON files differ ONLY by the inserted
`"mailbox_base_commit": "3ec596f13d83687e4157691b767dabb9d5fd3dee"` provenance
line (verified by diffing both sides with that line removed: empty diff) and
the TSV is byte-identical (it carries no provenance block). All sorting is
explicit (observations by `file, line, column, operation, wrap,
err_expr`; files by `file`). No timestamps, host paths, absolute paths or map
iteration order in any artifact (grep for `/tmp|/work|/root` over all three
artifacts: 0 matches); repo-relative paths only; JSON indent 2,
`SetEscapeHTML(false)`, trailing newline.

## Stop conditions honored

All 26 production packages AND every test variant loaded and type-checked
cleanly (0 `p.Errors`, `p.Types`/`p.TypesInfo` non-nil — the generator hard-
stops on any error, with no degradation); the union of analyzed production
files equals the 83-file input set exactly; every `*_test.go` is type-checked
exactly once in exactly one variant; every internal/external attribution was
asserted against a loaded production package; no invoked callee named
`Is`/`As`/`Join`/`Unwrap`/`Errorf` failed to resolve (ambiguous callee
identity would stop the run); the built-in independent second-pass recount
matched the emitted records exactly. Had any of these failed the generator
would have stopped and written no artifact.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-F08/main.go
zcode_docs/tools/ZSB-F08/go.mod
zcode_docs/tools/ZSB-F08/go.sum
zcode_docs/tools/ZSB-F08/README.md
zcode_docs/tools/ZSB-F08/run.sh
zcode_docs/artifacts/ZSB-F08/error_observations.json
zcode_docs/artifacts/ZSB-F08/error_observations.tsv
zcode_docs/artifacts/ZSB-F08/summary.json
zcode_docs/receipts/ZSB-F08.md
```

`git -C /work/zcode-wt/F08 diff --name-only 3ec596f…HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-F08/**`, `zcode_docs/receipts/ZSB-F08.md`);
`git diff --check` clean. No `main`, `docs/**`, `.github/**`, product code
(`cmd/**`, `internal/**`, `web/**`, root `go.mod`/`go.sum`), migrations, or
another task directory touched.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-F08/error_observations.json        # parses
jq -e . zcode_docs/artifacts/ZSB-F08/summary.json                   # parses
git diff --check                                                     # clean
git diff --name-only 3ec596f13d83687e4157691b767dabb9d5fd3dee..HEAD  # allowlist only
sha256sum zcode_docs/artifacts/ZSB-F08/*                             # table above
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, migrations,
Codex/PM/Dependabot branches, the frozen source checkout, or another task
directory. No public contract, readiness, ownership, architecture, schema,
migration, security, compliance, legal, coverage or priority conclusion, and
no error-contract or correctness judgment. No labels changed, no PR
opened/merged, no `gh`, no push. No product dependencies added
(`golang.org/x/tools` is a generator-side dependency inside the sidecar module
only).

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.

## Rework note (Codex fixed-head finding, 2026-08-15)

- **Finding** (`state=finding`, 2026-08-15): the frozen contract requires the
  exact mailbox commit in deterministic artifact provenance;
  `run.sh`/`main.go`/artifacts recorded the source commit but omitted the
  mailbox base `3ec596f13d83687e4157691b767dabb9d5fd3dee`.
- **Fix:** `-mailbox-commit` is now a MANDATORY input (flag empty → hard fail
  exit 1 before any analysis or output; `run.sh` invoked without it → exit 2
  usage). The provenance gate additionally proves the mailbox commit object
  EXISTS in the repository before output (`rev-parse --verify <sha>^{commit}`
  resolving to exactly the declared full SHA — same input-existence proof
  class as the source base). `mailbox_base_commit` is recorded in the
  provenance of `error_observations.json` (meta) and `summary.json`; the TSV
  carries no provenance block and is unchanged.
- **New evidence:** artifacts regenerated at the frozen source base
  `1472317…` — two fresh runs (independent fresh caches) byte-identical to
  each other AND to the newly committed artifacts
  (`4e65f779…` / `c2cd08be…` / `29a0b05f…`); vs the pre-rework artifacts the
  two JSON files differ ONLY by the inserted `mailbox_base_commit` line and
  the TSV is byte-identical; **338 observations** and every count/field
  otherwise unchanged (the 19-observations/12-via-`stderrors`-alias proof is
  unaffected). Negative tests: missing/empty mailbox base → exit 1 (run.sh
  arg form exit 2), nonexistent SHA and wrong object type (tree) → exit 1;
  all with **zero artifacts written**. `go vet` + `gofmt -l` + `bash -n` on
  the generator: clean.
