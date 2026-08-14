# ZSB-E05 receipt — Go interface declaration and method-set catalog

- **Issue:** wcyws/xui #442 (ZSB-E05) — Go interface declaration and method-set catalog
- **Task ID:** `ZSB-E05`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-E05-go-interface-method-set-catalog`
- **Worktree:** `/work/zcode-wt/E05`
- **Mailbox base (worktree HEAD / PR target):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

A complete, exact offline catalog of named Go interfaces at the frozen source
base: declaration positions, test-only flag, explicit methods, embedded
interface elements and fully expanded method sets. Pure navigation facts
resolved by **go/types object identity** — no ownership, provider, consumer,
contract or completeness inference. The catalog is complete on its own,
including interfaces with zero discovered implementers (implementers/usage are
deliberately not recorded; `meta.not_recorded`).

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| input_go_file_count | `153` |
| production_go_file_count | `83` |
| test_go_file_count | `70` |
| input_go_files_sha256 | `8cbe57031e660d5a64602d89fa61978b7e2a9096e08ec7ad4d9e5f392fab3b30` |
| go_mod_sha256 | `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf` |
| go_sum_sha256 | `774c268ff622c6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076` |
| package_count (incl. external `_test` package paths) | `40` |
| interface_count | `27` |
| production_interface_count | `26` |
| test_only_interface_count | `1` |
| explicit_method_count | `40` |
| embedded_element_count | `1` |
| expanded_method_count | `41` |
| generated files excluded | `0` |

Inputs: git-tracked production AND `*_test.go` files plus `go.mod`/`go.sum`
at the source base (exactly as the issue defines); excluded `vendor/` (none
present), sidecar `zcode_docs/**`, generated files
(`// Code generated … DO NOT EDIT.` header, 0 found) and untracked files.

`input_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every input `.go` file (sorted). All
three hashes were recomputed independently with shell + `git show` +
`sha256sum` from the commit blobs and match the artifact `meta` exactly:

```
git -C /work/zcode-wt/src-E ls-tree -r --name-only 772d0bb | grep '\.go$' \
  | grep -v '^vendor/' | grep -v '^zcode_docs/' | sort \
| while read -r p; do printf '%s\n%s\n' "$p" \
    "$(git show 772d0bb:"$p" | sha256sum | cut -d' ' -f1)"; done | sha256sum
# 8cbe57031e660d5a64602d89fa61978b7e2a9096e08ec7ad4d9e5f392fab3b30
git show 772d0bb:go.mod  | sha256sum   # 57017f61…
git show 772d0bb:go.sum  | sha256sum   # 774c268f…
```

## Tool

`zcode_docs/tools/ZSB-E05/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-E05`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Uses `golang.org/x/tools/go/packages` with `NeedName | NeedTypes |
NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps | NeedImports | NeedModule`,
`Tests: true` (inputs include `*_test.go`), `BuildFlags: [-mod=readonly]`. One
representative variant per package path (the fullest: production + internal
test files) is enumerated so each interface appears exactly once per
`package_path + name`. All Go caches are kept OUTSIDE the repository (temp
dir, or `$ZSB_E05_CACHE_DIR`); module deps download once, then the generator
runs fully offline (`GOPROXY=off`, `GOFLAGS=-mod=readonly`).

```
./run.sh <frozen-checkout> <source-commit> <out.json> [out.tsv]
```

`go build ./...` and `go vet ./...` on the generator: clean. `gofmt -l`: clean.

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E05/main.go` | `a38fd22819ffc340425b3dbdef43cf639f31cf3138a2e1506742f5008dbde78f` |
| `tools/ZSB-E05/go.mod` | `3a1a2cf39b64b66834e7cbff10b2f31a69f0b791584558a692cccfe3447f9608` |
| `tools/ZSB-E05/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-E05/README.md` | `6eecd60c4a5d4ae0fe9025149dd57a9fc8e17c6778dc9d521fce5cbfbc5bdb7e` |
| `tools/ZSB-E05/run.sh` | `1295a4813df18868febae43cae18d0df5ce98583ac10e1b3614eaa4c08f582bd` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E05/interfaces.json` | 40096 | `80280561ac1f5a5b1e0cf999356d194380d2433117149c0824aeea511db113a6` |
| `artifacts/ZSB-E05/interfaces.tsv` | 24223 | `5762133342f3b22f52c27d162331806399b8db3427aed0329ad231d58bfa6d34` |

JSON shape: stable `meta` block (task_id, source_base_commit, module_path,
go_directive, all input counts + input hashes, package_count, all interface /
method / element counts, model strings, exclusions, not_recorded) plus a
sorted `interfaces` array. JSON is emitted with **sorted keys at every level**,
indent 2 and a trailing newline (verified programmatically). Each interface
has the stable key (`package_path`, `name`), `test_only`, its declaration
position (`declaration_file`/`_line`/`_column`), per-kind counts, and three
lists:

- `explicit_methods`: `{name, file, line, column, signature}` for each method
  declared directly in the interface literal (`signature` is
  `types.TypeString(fn.Type(), nil)`, fully qualified).
- `embedded_elements`: `{file, line, column, element_kind, target_package,
  target_name, target_key, xui_owned, tilde}` — each embedded element resolved
  by `Info.Uses` **object identity** to a `*types.TypeName`.
- `expanded_method_set`: `{name, signature, origin (explicit|embedded),
  declared_by, via}` — computed with `types.NewMethodSet` on the named
  interface type, cross-checked against `types.Interface.Complete()`
  (`NumMethods` equality enforced, mismatch is a stop condition).

TSV is a flat view: `package_path, interface, test_only, declaration_file,
declaration_line, declaration_column, element (interface | explicit_method |
embedded_element | expanded_method), name, detail`.

## Determinism / byte-identical proof

Four offline runs (`GOPROXY=off`, `-mod=readonly`), all producing sha256
`80280561ac1f5a5b1e0cf999356d194380d2433117149c0824aeea511db113a6`:

| run | checkout | caches |
|---|---|---|
| A | `/work/zcode-wt/src-E` (HEAD `772d0bb`) | fresh `/tmp/e05-cache-a` |
| B | `/work/zcode-wt/src-E` | fresh independent `/tmp/e05-cache-b` |
| C | `/work/zcode-wt/src-E` | reuses `/tmp/e05-cache-a` |
| D | fresh `git worktree add --detach /tmp/e05-frozen-detached 772d0bb` (own checkout, clean, HEAD == source base) | fresh `/tmp/e05-cache-c` |

`cmp` of both `interfaces.json` and `interfaces.tsv` across A/B/C/D →
**identical** (JSON sha256 `80280561…`); the committed TSV was also re-run on
two independent caches (`/tmp/e05-cache-a`, `/tmp/e05-cache-b`) after the
final tool build and is byte-identical
(`5762133342f3b22f52c27d162331806399b8db3427aed0329ad231d58bfa6d34`).
`grep -cP '[ \t]+$' interfaces.tsv` → 0 (no trailing whitespace; `git diff
--check` clean). All ordering is explicit (interfaces by `package_path, name`;
explicit methods and embedded elements by declaration position; expanded
methods by name); keys sorted at every level; repo-relative paths only; no
timestamps, host paths, or map iteration order in the artifact (verified
programmatically: keys sorted at every level, interfaces sorted and unique).

## Object-identity resolution proof

All resolution is `go/types` object identity: interface `TypeName` objects
from `Info.Defs`, embedded-element `TypeName` objects from `Info.Uses`, and
expanded-method origin/declarer attribution by `*types.Func` **pointer
identity** — never text/name matching. Spot-checks against source
(file:line shown verbatim):

- `internal/controller/credentials` `CredentialUpdaterRepository`
  (`internal/controller/credentials/update.go:31`) declares explicit
  `Update(context.Context, SSHCredential) (SSHCredential, error)`
  (`update.go:33`) and embeds `CredentialGetter` (`update.go:32`). Expanded
  set = `Update` (`origin=explicit`) + `Get` (`origin=embedded`,
  `declared_by=…/credentials.CredentialGetter`,
  `via=[…/credentials.CredentialGetter]`), matching the embedded interface's
  own explicit `Get(context.Context, string) (SSHCredential, error)` declared
  at `internal/controller/credentials/resolve_auth.go:26`.
- `internal/controller/store/credentials` `TxRunner`
  (`internal/controller/store/credentials/repository.go:37`) and
  `internal/controller/store/nodes` `TxRunner`
  (`internal/controller/store/nodes/repository.go:43`) — **duplicate interface
  name in different packages remains two distinct catalog entries**, each with
  the identical expanded method `WithTx` signature
  `func(context.Context, func(*database/sql.Tx) error) error`.
- `internal/node/install` `Filesystem` (`internal/node/install/fs.go:15`):
  10 explicit methods (MkdirAll, Exists, Stat, Copy, WriteFile, ReadFile,
  Chmod, Rename, RemoveAll, Remove) — independently counted in source with
  `grep -cE '^\t(MkdirAll|Exists|Stat|Copy|WriteFile|ReadFile|Chmod|Rename|RemoveAll|Remove)\('`
  → 10, matching the artifact.
- test-only `testingT` (`internal/node/install/fakes_test.go:145`,
  `test_only=true`): Helper / TempDir / Fatalf exactly as declared at
  `fakes_test.go:146-148`.
- Signatures preserve source parameter names and fully qualify types
  (e.g. `func(path string, perm os.FileMode) error`; `SSHCredential` as
  `github.com/wcyws/xui/internal/controller/credentials.SSHCredential`).

## Count reconciliation (independent, shell + grep)

Every catalog declaration reconciled file+line+name against an independent
`grep -rnE '^[[:space:]]*type[[:space:]]+\w+[[:space:]]+interface'` pass over
the frozen checkout:

- production: artifact 26 vs grep 26 → **MATCH** (all file/line/name equal)
- test-only: artifact 1 vs grep 1 → **MATCH** (`fakes_test.go:145 testingT`)
- expanded = explicit + embedded contribution: 41 = 40 + 1
  (`CredentialUpdaterRepository` contributes 2 expanded from 1 explicit + 1
  inherited `Get`; all other 26 interfaces have expanded == explicit).

No interface has an empty expanded method set (no `interface{}` placeholder
declarations at this base).

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified:

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit fd5eacae…` on a checkout at `772d0bb…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | fresh `772d0bb` worktree + untracked `DIRTY_MARKER` | exit 1, `working tree not clean`, **no artifact** |
| not a work tree | `-source /tmp/e05-notgit` (non-git dir) | exit 1, gate failure, **no artifact** |

The committed artifact was produced on the clean detached frozen checkout
`/work/zcode-wt/src-E` whose HEAD exactly equals the source base (re-verified
after all runs: HEAD `772d0bb…`, `git status --porcelain` empty — the
read-only checkout was never written to; the two proof worktrees were created
from the main repo and removed afterwards).

## Stop condition honored

All **40** package paths (26 production + 14 external `_test` package paths)
loaded and type-checked cleanly across every `Tests: true` variant (0 errors,
`p.Types`/`p.TypesInfo` non-nil); the union of analyzed repo files equals the
153-file input set exactly (no file missing, no extra). The single embedded
interface element resolved exactly by object identity; the
`types.NewMethodSet` / `types.Interface.Complete()` cross-check passed for all
27 interfaces. Had any package failed to type-check, any input file been
missing, or any embedded element/method been unattributable, the generator
would have stopped and written no artifact (no regex or name-matching
degradation).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E05/main.go
zcode_docs/tools/ZSB-E05/go.mod
zcode_docs/tools/ZSB-E05/go.sum
zcode_docs/tools/ZSB-E05/README.md
zcode_docs/tools/ZSB-E05/run.sh
zcode_docs/artifacts/ZSB-E05/interfaces.json
zcode_docs/artifacts/ZSB-E05/interfaces.tsv
zcode_docs/receipts/ZSB-E05.md
```

`git diff --name-only fd5eacae..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E05/**`, `zcode_docs/receipts/ZSB-E05.md`);
`git diff --check` clean. No `main`, `docs/**`, `.github/**`, product code
(`cmd/**`, `internal/**`, `web/**`, root `go.mod`/`go.sum`), migrations, or
another task directory touched; no product dependencies added (the generator
module is sidecar-only and depends solely on `golang.org/x/tools`).

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-E05/interfaces.json   # parses
git diff --check                                        # clean
git diff --name-only fd5eacae..HEAD                     # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E05/interfaces.json  # 80280561…
cd zcode_docs/tools/ZSB-E05 && ./run.sh <frozen-checkout> 772d0bb… /tmp/r.json /tmp/r.tsv
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, migrations,
Codex/PM/Dependabot branches, or another task directory. No architecture,
ownership, schema, migration, contract, readiness, security, compliance,
coverage or priority conclusion; implementers and providers are explicitly
not recorded. No labels changed, no PR opened/merged, no `gh` used for repo
state.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
