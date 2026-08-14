# ZSB-E03 receipt — Go production-symbol test reference index

- **Issue:** wcyws/xui #440 (ZSB-E03) — Go production-symbol test reference index
- **Task ID:** `ZSB-E03`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-E03-go-prod-symbol-test-reference-index`
- **Worktree:** `/work/zcode-wt/E03`
- **Mailbox base (worktree HEAD):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none; dependencies: none (no other sidecar artifact consumed)

## Value

An exact offline index from XUI-owned **production** Go declarations to their
**test** reference sites, complementing ZSB-C01 (production-only reference
index). Pure navigation facts — no architecture, ownership, schema, migration,
contract, readiness, security, compliance, coverage or priority inference.
References are resolved by **go/types object identity** (`Info.Uses`) within a
single `go/packages` load with tests enabled — never text/name matching.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| test_go_file_count | `70` (39 internal, 31 external) |
| test_go_files_sha256 | `5e0adc4443b4cdc9bde81420807b3428513e9de501a0ae7bb7345454bb2ce4e5` |
| go_mod_sha256 | `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf` |
| go_sum_sha256 | `774c268ff622c6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076` |
| package_count | `26` |
| declaration_count | `835` |
| test_reference_count | `3259` (1870 internal, 1389 external) |
| unresolved_use_count | `39214` |
| generated files excluded | `0` |

Each `*_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every file (sorted) — `go.mod`/`go.sum`
are hashed directly. All four were recomputed independently with shell +
`git show`/`sha256sum` from the git objects of the verified commit and match
the generator's values exactly. Inputs: git-tracked production `*.go` and
`*_test.go` plus `go.mod`/`go.sum` at the source base; excluded `vendor/`
(none present), sidecar `zcode_docs/**`, and generated files
(`// Code generated … DO NOT EDIT.` header, 0 found).

## Tool

`zcode_docs/tools/ZSB-E03/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-E03`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). ONE `golang.org/x/tools/go/packages` load with
`NeedName | NeedTypes | NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps |
NeedImports | NeedModule`, `Tests:true`, `BuildFlags:[-mod=readonly]`,
pattern `./...`. Production declaration objects are enumerated from the
production files of every package and test variant in that single load, so a
use inside any `*_test.go` file resolves to exactly one production
declaration by pointer identity. All Go caches are kept OUTSIDE the repository
(temp dir, or `$ZSB_E03_CACHE_DIR`); deps downloaded once, then offline
(`GOPROXY=off`, `GOFLAGS=-mod=readonly`).

```
./run.sh <frozen-checkout> <source-commit> <out.json> [out.tsv]
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E03/main.go` | `fbaa0f879ecdf747dba792381f013fb0b3f96ce7fa5727e9079b7faafdcf1c01` |
| `tools/ZSB-E03/go.mod` | `27ec9299178701ada552d3786e7f320e6c7ea6d0d520ef23d318e140ded1c5e6` |
| `tools/ZSB-E03/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-E03/README.md` | `f8c41094ed4e41ad3a85695cc5df144e564329be37f5f3dacb89197276d3871b` |
| `tools/ZSB-E03/run.sh` | `216b33866659cb290d42609890d12fc3e864b138bb68ca74d0d6f159e3e39a3f` |

`go vet ./...` on the generator: clean. `gofmt -l`: clean.

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E03/test_references.json` | 1920887 | `efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b` |
| `artifacts/ZSB-E03/test_references.tsv` | 1091483 | `f97b6c77450f2586e3253a5a5c68f415b01ff9a57506e61137a7465f0c881d52` |

JSON shape: stable `meta` block (task_id, source_base_commit, module_path,
go_directive, all four input hashes, file/package/declaration/reference
counts, declaration_model, declaration_key, resolution_model,
test_attribution_model, role_classification, exclusions, role_tags) plus a
sorted `declarations` array and a sorted `test_files` summary array. Each
declaration has the stable key (`package_path`, `receiver`, `name`, `kind`),
its declaration position (`declaration_file`/`_line`/`_column`),
`test_reference_count`, and a sorted `references` list of
`{test_kind, test_package, package_under_test, file, line, column, role,
enclosing_function, enclosing_function_kind}`. `test_kind` is `internal` or
`external` (from the test file's package clause, asserted against the compiled
variant: internal files sit in a variant whose PkgPath is a loaded production
package path; external files sit in a package whose PkgPath is that path +
`_test`). `enclosing_function_kind` ∈ {`test`,`benchmark`,`fuzz`,`example`,
`helper`,`package_top_level`} is name-prefix-mechanical (Test/Benchmark/Fuzz/
Example, else helper; `package_top_level` outside every top-level function);
no signature or call-graph inference. `role` ∈ {`call`,`conversion`,
`selector`,`address`,`assign`,`type`,`read`} is derived mechanically from the
identifier's immediate AST parent and the object kind. TSV is a flat view:
`package_path, receiver, name, kind, declaration_file, declaration_line,
test_kind, test_package, package_under_test, reference_file, reference_line,
reference_column, role, enclosing_function, enclosing_function_kind`
(3259 rows + header).

## Count reconciliation (independently recomputed with jq)

All of the following hold exactly:

- `declarations | length` == `meta.declaration_count` == **835**;
- `sum(declarations[].test_reference_count)` == `meta.test_reference_count` == **3259**;
- `sum(test_files[].production_reference_count)` == **3259** (per-file vs per-declaration views agree);
- references with `test_kind=="internal"` == **1870**, `=="external"` == **1389** (sum 3259);
- `test_files | length` == `meta.test_go_file_count` == **70** (39 internal + 31 external, matching the package-clause survey of the tracked test files);
- `sum(test_files[].unresolved_use_count)` == **39214** and
  `sum(test_files[].resolved_use_count)` == 3259 + 39214 = **42473**;
- test entrypoints: source greps over all 70 tracked test files find 408
  `Test*` + 0 `Benchmark*` + 0 `Fuzz*` + 10 `Example*` = **418** ==
  `sum(test_files[].test_function_count)`;
- `role` distribution: `call` 1349, `selector` 910, `type` 548, `read` 431,
  `assign` 12, `conversion` 9, `address` 0 (sum 3259);
- `enclosing_function_kind` distribution: `test` 2805, `helper` 381,
  `example` 43, `package_top_level` 30 (sum 3259).

## Object-identity resolution proof

Within the single `packages.Load(cfg, "./...")` with `Tests:true`, each
`*_test.go` file is type-checked exactly once in its compiled variant
(internal test files in the `path [path.test]` variant, external
`package foo_test` files in the `path_test [path.test]` variant — the
generator asserts the walked test-file multiset equals the 70-file input set,
each exactly once). Production declaration objects were enumerated from the
production files of every variant in the same load, so an `Info.Uses` entry
inside a test file matches exactly one declaration record by `*types.Object`
pointer identity — **no name/text matching**. Spot-checks against source
(file:line:col shown verbatim, all confirmed by `sed`/`awk` on the frozen
checkout):

- **internal** — `internal/contracts/errors` func `New` (declared
  `internal/contracts/errors/errors.go:216` `func New(code Code, message
  string) *DomainError`) → site `internal/contracts/errors/errors_test.go:12:7`
  (`e := New("", "")`), role `call`, enclosing `TestNewDefaults` (test).
- **external** — `internal/controller/credentials` method
  `SecretCodec.Encode` → site
  `internal/controller/credentials/codec_test.go:19:37`
  (`stored := requireResultOK(t, codec.Encode(plain))`, package clause
  `credentials_test`), role `call`, enclosing `TestSecretCodecRoundTrip`
  (declared at line 15, test).
- **external, package_top_level** — `internal/controller/credentials` type
  `CredentialDeleterRepository` → site
  `internal/controller/credentials/delete_test.go:262:19`
  (`var _ credentials.CredentialDeleterRepository = (*recordingCredentialDeleter)(nil)`),
  role `selector`.
- **external, package_top_level** — type use → site
  `internal/controller/httpapi/credentials/handler_test.go:799:26`
  (`view  domaincredentials.CredentialView` inside a top-level var decl),
  role `selector`.

Unresolved/dynamic facts are separated, never guessed: test-file identifier
uses whose `Info.Uses` object is not a production declaration of the module
(test-local declarations, stdlib/third-party objects, blank identifier,
fields/methods recorded only in `Info.Selections`, reflection,
`//go:linkname`, runtime string lookup) are excluded from the index by
construction and counted per file in
`test_files[].unresolved_use_count` (recorded in `meta.resolution_model` and
`meta.exclusions.unresolved`).

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified (direct `go run .`, caches pre-populated,
offline):

| case | command basis | result |
|---|---|---|
| wrong HEAD | `-source-commit fd5eacae…` on a clean checkout at `772d0bb…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | add untracked `DIRTY_MARKER` to the checkout | exit 1, `working tree not clean`, **no artifact** |
| not a work tree | `-source /tmp/e03-notgit` (non-git dir) | exit 1, `not a git repository`, **no artifact** |

The committed artifact was produced on the clean detached frozen checkout
`/work/zcode-wt/src-E` (HEAD verified == `772d0bb…`, `status --porcelain`
empty) BEFORE generation; the mailbox-base worktree `/work/zcode-wt/E03` was
never analyzed.

## Determinism / byte-identical proof

Three full runs, each with caches outside the repository, offline
(`GOPROXY=off`, `-mod=readonly`):

| run | checkout | cache | output sha-256 (test_references.json) |
|---|---|---|---|
| A | `/work/zcode-wt/src-E` (HEAD `772d0bb…`) | `/tmp/zsb-e03-shared-cache` | `efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b` |
| B | fresh `git clone` + `checkout --detach 772d0bb…` at `/tmp/e03-run2` | fresh `/tmp/zsb-e03-cache-run2` | `efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b` |
| C | `/work/zcode-wt/src-E` (after gofmt-only tool change) | `/tmp/zsb-e03-shared-cache` | `efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b` |

`cmp` of all three `test_references.json` → **identical**; `cmp` of all
`test_references.tsv` → **identical** (`f97b6c77…`). All sorting is explicit
(declarations by `package_path, receiver, name, kind, declaration_file,
declaration_line, declaration_column`; references by `file, line, column,
role, test_kind, enclosing_function`; test_files by `file`). No timestamps,
host paths, absolute paths or map iteration order in any artifact;
repo-relative paths only; JSON indent 2, maps key-sorted, trailing newline.

## Stop conditions honored

All **26** production packages AND every test variant loaded and
type-checked cleanly (0 errors; `p.Types`/`p.TypesInfo` non-nil); the union of
analyzed production files equals the 83-file input set exactly; the union of
type-checked `*_test.go` files equals the 70-file input set with each file
present exactly once; every internal/external attribution was asserted
against a loaded production package path. Had any package/variant failed to
load or type-check, or any file been missing/duplicated, or attribution been
unassertable, the generator would have stopped and written no artifact (no
regex/name-heuristic degradation — matching never degrades from object
identity).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E03/main.go
zcode_docs/tools/ZSB-E03/go.mod
zcode_docs/tools/ZSB-E03/go.sum
zcode_docs/tools/ZSB-E03/README.md
zcode_docs/tools/ZSB-E03/run.sh
zcode_docs/artifacts/ZSB-E03/test_references.json
zcode_docs/artifacts/ZSB-E03/test_references.tsv
zcode_docs/receipts/ZSB-E03.md
```

`git -C /work/zcode-wt/E03 diff --name-only fd5eacae..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E03/**`, `zcode_docs/receipts/ZSB-E03.md`);
`git diff --check` clean. No `main`, `docs/**`, `.github/**`, product code
(`cmd/**`, `internal/**`, `web/**`, root `go.mod`/`go.sum`), migrations, or
another task directory touched.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-E03/test_references.json   # parses
git diff --check                                             # clean
git diff --name-only fd5eacae5c1bae9cd1002fca32a75e4f70656ef1..HEAD  # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E03/test_references.json # efd12c6f…
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, migrations,
Codex/PM/Dependabot branches, the frozen source checkout, or another task
directory. No public contract, readiness, ownership, architecture, schema,
migration, security, compliance, legal, coverage or priority conclusion. No
labels changed, no PR opened/merged, no `gh`. No product dependencies added
(`golang.org/x/tools` is a generator-side dependency inside the sidecar
module only).

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
