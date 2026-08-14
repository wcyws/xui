# ZSB-E09 receipt — Go OS process and filesystem mutation call index

- **Issue:** wcyws/xui #446 (ZSB-E09) — Go OS process and filesystem mutation call index
- **Task ID:** `ZSB-E09`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-E09-go-os-process-filesystem-mutation-index`
- **Worktree:** `/work/zcode-wt/E09`
- **Mailbox base (worktree HEAD before commit):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

An exact offline static index of Go standard-library OS process (`os/exec`) and
filesystem-mutation (`os`, `path/filepath`) call sites in the XUI production
source, for operational navigation. Call sites are resolved by **go/types object
identity** (`Info.Uses` matched against the exact `*types.Func` objects read from
the loaded `os` / `os/exec` package scopes), never text/name matching. Literal
command/path arguments are captured verbatim; non-literal arguments are marked
dynamic with their verbatim source text and never interpreted. Callees whose name
matches a target but whose resolved object is not the standard-library target are
recorded separately and never asserted to be mutations. No security/risk/
readiness/ownership conclusion is made.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` |
| prod_go_files_sha256 | `053b0c1019f02ed6c62f1b008c0e1f01008d9a5b4235c45d136c1d2f0247e2a8` |
| package_count | `26` |
| resolved_call_site_count | `10` |
| unresolved_candidate_count | `11` |
| generated files excluded | `0` |

`prod_go_files_sha256` is the sha-256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production file (sorted) with
`go.mod` and `go.sum` appended (the issue's stated inputs: "all git-tracked
production Go files plus go.mod/go.sum"). It was recomputed independently with
shell `git show <commit>:<path> | sha256sum` (reading blobs straight from the
commit, not the worktree) and matches the generator's value exactly. Excluded
`*_test.go`, `vendor/` (none present), generated files (0 found), and sidecar
`zcode_docs/**`.

## Tool

`zcode_docs/tools/ZSB-E09/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-E09`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Uses `golang.org/x/tools/go/packages` with `NeedName | NeedTypes |
NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps | NeedImports | NeedModule`,
`Tests:false`, `BuildFlags:[-mod=readonly]`. Target `*types.Func` objects are
read from the loaded `os` / `os/exec` package scopes and matched to call sites by
pointer identity. All Go caches are kept OUTSIDE the repository (temp dir, or
`$ZSB_E09_CACHE_DIR`).

```
./run.sh <frozen-checkout> <source-commit> <out.json> [out.tsv]
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E09/main.go` | `701a6ac2da59c22ec9060d233799b691d23daeb9b4e9587a437ef8cb5ad31e2c` |
| `tools/ZSB-E09/go.mod` | `5b5e417d4aef545a79734f69b9cff1a838b824c2059c4cdb4aea063d84cfdd13` |
| `tools/ZSB-E09/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-E09/README.md` | `f5f5719f4800900ea1cf66df0154627f5b1f518f201adda68383c068117dc9ae` |
| `tools/ZSB-E09/run.sh` | `770a55579421b5befdf4e8e30d8c76f5d5128b1ec93edb13a9b518f05b26f7ee` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E09/calls.json` | 21745 | `4ed06f87c8f9c8831a186f1d3f2588ae97088a41cb2b8980b209ff4d14badf13` |
| `artifacts/ZSB-E09/calls.tsv` | 1295 | `b995080ea21985eae9105779c9c26f6aa2ddbff4b99d61c7bbac9a3dbe3bc00b` |

JSON shape (2-space indent, **sorted keys**, trailing newline): stable `meta`
block (task id, source commit, module/go directive, prod file count + sha-256,
package list, target callee table, mutation-kind table, resolved-call counts by
callee/package/kind, callee-resolution / argument-capture / dynamic-facts models,
exclusions, openfile + filepath notes) plus a sorted `resolved_calls` array and a
sorted `unresolved_candidates` array. Each resolved call records `callee_package`,
`callee`, `mutation_kinds`, repo-relative `file`/`line`/`column`, its
`enclosing_function`, the primary `command_or_path` (kind + param + literal value
when present) and an `arguments` list (position, resolved parameter name, kind
`string_literal`/`dynamic`, verbatim value or verbatim source text, and a
`path_or_command` flag). Each unresolved candidate records the verbatim selector,
its exact resolved callee identity (package, receiver, name, kind), position, and
a note that it is not asserted to be a mutation. TSV is a flat navigation view:
`callee_package, callee, mutation_kinds, file, line, column, enclosing_package,
enclosing_func, command_or_path_value, command_or_path_kind` (column order chosen
so the always-non-empty `command_or_path_kind` is last, avoiding trailing
whitespace when the literal value is empty).

## Count reconciliation

Resolved call sites: **10** (3 `os/exec` + 7 `os`; `path/filepath` 0).

by callee:

| callee | count |
|---|---|
| `os/exec.Command` | 2 |
| `os/exec.CommandContext` | 1 |
| `os.MkdirAll` | 1 |
| `os.OpenFile` | 1 |
| `os.WriteFile` | 1 |
| `os.Chmod` | 1 |
| `os.Rename` | 1 |
| `os.RemoveAll` | 1 |
| `os.Remove` | 1 |
| **total** | **10** |

by package: `internal/node/install` 9, `internal/node/xray` 1.
by mutation kind (a call may carry several): `exec` 3, `remove` 2, and 1 each of
`chmod`, `create`, `mkdir`, `open_file`, `rename`, `truncate`, `write`.

Unresolved candidates: **11** — 8 dispatch through the `install.Filesystem`
wrapping interface (`MkdirAll`×2, `Chmod`×2, `Rename`×2, `Remove`, `WriteFile`)
and 3 are unrelated same-named `Create` methods
(`CredentialCreatorRepository.Create`, `NodeCreatorRepository.Create`,
`DirectoryCreator.Create`). None are asserted to be mutations.

## Object-identity resolution + independent source-check

Target `*types.Func` objects were read from the loaded `os` and `os/exec` package
scopes (`osPkg.Types.Scope().Lookup(name)`) and each call site matched by pointer
identity against `Info.Uses` — no name/text matching. Every resolved site was
independently source-checked (file:line read from the source tree, callee
confirmed present on that line):

- `internal/node/install/runner.go:26` `exec.Command(name, args...)` (enclosing
  `ExecRunner.Run`) — arg1 `name` (command, dynamic), arg2 `arg` variadic spread
  `args...` (dynamic).
- `internal/node/install/runner.go:36` `exec.Command(name, args...)` (enclosing
  `ExecRunner.Output`).
- `internal/node/xray/test_config.go:96` `exec.CommandContext(ctx, binary, args...)`
  (enclosing `TestConfig`) — arg1 `ctx`=`context.Background()` (dynamic), arg2
  `name`=`binary` (command, dynamic), arg3 `arg` spread `args...` (dynamic).
- `internal/node/install/fs.go:56` `os.MkdirAll(path, perm)` (enclosing
  `OSFilesystem.MkdirAll`).
- `internal/node/install/fs.go:82` `os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)`
  (enclosing `OSFilesystem.Copy`) — `open_file` kind; the flags argument is
  captured verbatim as `os.O_CREATE|os.O_WRONLY|os.O_TRUNC` and not interpreted.
- `internal/node/install/fs.go:95` `os.WriteFile(path, data, perm)`.
- `internal/node/install/fs.go:105` `os.Chmod(path, perm)`.
- `internal/node/install/fs.go:110` `os.Rename(old, new)` (both `oldpath` and
  `newpath` flagged path_or_command).
- `internal/node/install/fs.go:115` `os.RemoveAll(path)`.
- `internal/node/install/fs.go:120` `os.Remove(path)`.

All 10 file:line positions resolve to the claimed callee (independent `sed -n`
probe). All command/path arguments at these sites are non-literal (variables /
parameters / variadic spreads), hence marked `dynamic` with verbatim source text;
none were guessed. `os.Open`, `os.Stat`, `os.ReadFile`, `os.FileMode` and
`os.Exit` appear in production but are not mutations (read/stat/conversion/exit)
and are excluded by the target-callee set, not by name. `os.Create`, `os.Mkdir`,
`os.MkdirTemp`, `os.Symlink`, `os.Chown`, `os.Lchown`, `os.Truncate` are in the
target set but have 0 production sites.

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified:

| case | command | result |
|---|---|---|
| wrong HEAD | `-source /work/zcode-wt/E09` (HEAD `fd5eacae…`) `-source-commit 772d0bb…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | local clone of `src-E` at `772d0bb…` + untracked `DIRTY_MARKER` | exit 1, `working tree not clean`, **no artifact** |
| not a work tree | `-source <empty temp dir>` | exit 1, `not a git repository`, **no artifact** |

The committed artifact was produced on the clean detached read-only checkout
(`/work/zcode-wt/src-E`, HEAD exactly `772d0bb…`, verified clean before
generation); the mailbox-base worktree `/work/zcode-wt/E09` was never analyzed.

## Determinism / byte-identical proof (two fresh out-dirs)

Two runs into two fresh output directories, each with its own invocation over the
same frozen checkout and shared offline cache (`GOPROXY=off`, `-mod=readonly`):

| run | output sha-256 (calls.json) |
|---|---|
| A | `4ed06f87c8f9c8831a186f1d3f2588ae97088a41cb2b8980b209ff4d14badf13` |
| B | `4ed06f87c8f9c8831a186f1d3f2588ae97088a41cb2b8980b209ff4d14badf13` |

`cmp` of both `calls.json` → **identical**; `cmp` of both `calls.tsv` →
**identical**. All sorting is explicit (resolved calls by
`file, line, column, callee_package, callee`; unresolved candidates by
`file, line, column, selector`); JSON keys are emitted sorted (round-tripped
through `interface{}` so every object is a lexicographically-keyed map). No
timestamps, absolute paths, host names or map-iteration order in any artifact;
repo-relative paths only; pure ASCII.

## Stop condition honored

All **26** production packages loaded and type-checked cleanly (0 errors,
`p.Types`/`p.TypesInfo` non-nil for every XUI package); the union of analyzed
production files equals the 83-file input set exactly; every indexed
standard-library target `*types.Func` resolved from the `os` / `os/exec` package
scopes. `go vet ./...` and `gofmt` on the generator: clean. Had any package
failed to type-check, any file been missing, or any target symbol been
unresolvable, the generator would have stopped and written no artifact (no
regex/source-repair degradation). Callee identity is never guessed; dynamic /
unresolved facts are recorded separately.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E09/main.go
zcode_docs/tools/ZSB-E09/go.mod
zcode_docs/tools/ZSB-E09/go.sum
zcode_docs/tools/ZSB-E09/README.md
zcode_docs/tools/ZSB-E09/run.sh
zcode_docs/artifacts/ZSB-E09/calls.json
zcode_docs/artifacts/ZSB-E09/calls.tsv
zcode_docs/receipts/ZSB-E09.md
```

`git -C /work/zcode-wt/E09 diff --name-only fd5eacae…..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E09/**`, `zcode_docs/receipts/ZSB-E09.md`).
No `main`, `docs/**`, `.github/**`, product code (`cmd/**`, `internal/**`,
`web/**`, `go.mod`, `go.sum`), migrations, or another task directory touched.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-E09/calls.json     # parses
git -C /work/zcode-wt/E09 diff --check              # clean
git -C /work/zcode-wt/E09 diff --name-only fd5eacae..HEAD   # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E09/calls.json   # 4ed06f87…
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches, or another task directory. No public contract, readiness, ownership,
provider, schema/migration, security, compliance, legal, coverage or priority
conclusion. No labels changed, no PR opened/merged, no `gh`. The read-only source
checkout was never written to.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
