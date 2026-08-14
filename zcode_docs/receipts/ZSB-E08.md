# ZSB-E08 receipt — Go timer/ticker and duration-use index

- **Issue:** wcyws/xui #445 (ZSB-E08) — Go timer ticker and duration-use index
- **Task ID:** `ZSB-E08`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-E08-go-timer-ticker-duration-use-index`
- **Worktree:** `/work/zcode-wt/E08`
- **Mailbox base (worktree HEAD / PR target):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

A deterministic offline map of timers, tickers, sleeps, deadlines and duration
constants for time-behavior navigation: every resolved `time`-package call and
every `time.Duration` declaration/use, with enclosing declaration, duration
expression text, literal constant value when computable and dynamic status
otherwise. Pure navigation facts — no suitability, correctness, performance,
architecture, ownership, schema, migration, contract, readiness, security,
compliance, coverage or priority inference. All resolution is by **go/types
object identity**, never text/name matching; all constant values come from
**go/constant**, never evaluation guesses.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| go_mod_sha256 | `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf` |
| go_sum_sha256 | `774c268ff622c6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076` |
| prod_go_file_count | `83` |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| package_count | `26` |
| generated files excluded | `0` |

`go_mod_sha256`/`go_sum_sha256` are the sha256 of `go.mod`/`go.sum` as tracked at
the source base; `prod_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production `.go` file (sorted). All
three were **recomputed independently with shell + `git show` + `sha256sum`**
against `git ls-tree -r --name-only 772d0bb…` and match the generator's values
exactly. Inputs: git-tracked production `*.go`, `go.mod`, `go.sum` at the source
base; excluded `*_test.go`, `vendor/` (none present), generated files
(`// Code generated … DO NOT EDIT.` header, 0 found), and sidecar `zcode_docs/**`.

## Tool

`zcode_docs/tools/ZSB-E08/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-E08`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Uses `golang.org/x/tools/go/packages` with `NeedName | NeedTypes |
NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps | NeedImports | NeedModule`,
`Tests:false`, `BuildFlags:[-mod=readonly]`. All Go caches are kept OUTSIDE the
repository (temp dir, or `$ZSB_E08_CACHE_DIR`); deps are downloaded once, then
the generator runs offline with `GOPROXY=off GOFLAGS=-mod=readonly`.

```
./run.sh <frozen-checkout> <source-commit> <out.json> [out.tsv]
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E08/main.go` | `bf963850de49e6d99ce21dcd738371f5318b2c2bcabc278cefe5415b61c01dd9` |
| `tools/ZSB-E08/go.mod` | `c2f13fe40b155a911120379aa5a497b2fd3be9465fec367bcce0908c85bdd2c1` |
| `tools/ZSB-E08/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-E08/README.md` | `1ba3880078416ee08e3b185b2a12c25d0e9cc1839ca020b1ba4115c13eb0dbe9` |
| `tools/ZSB-E08/run.sh` | `2e791fc44c23df934d1f2bb33270b599a3346d4153b305a7ca0428dc7a99fb0c` |

`gofmt -l` → empty; `go vet ./...` → clean.

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E08/time-index.json` | 47181 | `e1eea80a364f20cff9023ec65583bd0a49634edab13ab627917abe65307c856d` |
| `artifacts/ZSB-E08/time-index.tsv` | 11748 | `b6af5d29bfaa780da91770960fc2eb5d9bcb7f5ed8492507b8300e5fb34ec517` |

JSON shape: `meta` + `time_calls` + `duration_declarations` + `duration_uses` +
`unresolved`, with 2-space indent, **alphabetically sorted keys at every level**
and a trailing newline; all paths repo-relative; no timestamps or host paths.

### Counts (frozen source base 772d0bb…)

| fact | count |
|---|---|
| time calls (resolved) | **39** |
| └ by callee | `time.Now` 5, `(time.Time).UTC` 12, `(time.Time).Format` 10, `time.Parse` 9, `(time.Duration).Milliseconds` 2, `time.Since` 1 |
| └ by behavior tag | `clock` 6, `parse` 9, `other` 24, **`timer` 0, `ticker` 0, `sleep` 0, `duration_parse` 0, `duration_conversion` 0** |
| duration declarations | **3** (1 `const`, 2 `field`) |
| duration uses | **17** (`object_use` 8, `value` 7, `type_ref` 2) |
| unresolved | **0** |
| maximal Duration-typed expression sites | **8** |

### Count reconciliation (independently reproduced)

The generator asserts internally, before writing, that
`maximal Duration sites (8) == duration_uses kind=value (7) + time calls with duration_typed=true (1)`.
Independently reproduced with `grep -rEn … --include='*.go' . | grep -v '_test.go'`
on a fresh checkout of `772d0bb…`:

| fact | grep | artifact |
|---|---|---|
| `time.NewTimer(`/`NewTicker(`/`AfterFunc(`/`time.Tick(`/`time.After(`/`time.Sleep(`/`WithTimeout(`/`WithDeadline(` | **0** | 0 |
| `time.Now(` | 5 | 5 |
| `time.Since(` | 1 | 1 |
| `time.Parse(` | 9 | 9 |
| `.UTC()` | 12 | 12 |
| `.Format(` | 10 | 10 |
| `.Milliseconds()` | 2 | 2 |
| total time calls | 39 | 39 |
| `time.Duration` field declarations (grep) + `5 * time.Second` const (state.go:27) | 3 | 3 |

All 26 production packages loaded and type-checked cleanly (0 errors); the union
of analyzed production files equals the 83-file input set exactly.

## Object-identity resolution proof

The canonical `*types.Package` instance for stdlib `time` is located **once** by
walking the import graph of the same `packages.Load("./...")` call that
type-checks the module; the generator asserts exactly one distinct instance and
fails closed otherwise. A call is a time call iff the callee object's `Pkg()`
**is** that instance (pointer equality) — this catches package functions
(`time.Now`, `time.Since`, `time.Parse`), methods (`(time.Time).UTC`,
`(time.Duration).Milliseconds`) and conversions (`time.Duration(x)`) without any
name matching. Duration facts use `types.Identical` against
`timePkg.Scope().Lookup("Duration").Type()`, so a named type defined *from*
`time.Duration` would be a distinct type and not a Duration fact. Constant
values come from `go/constant` only (`*types.Const.Val()` for declarations,
`Info.Types[expr].Value` for expressions); expressions without a constant value
are recorded `kind=dynamic` with a reason and are never guessed.

### Source spot-checks (file:line verbatim, fresh checkout of 772d0bb…)

Timer/ticker/timeout/duration representatives, all independently source-checked:

- **timeout constant** — `internal/node/state/core/state.go:27`
  `stateDBBusyTimeout   = 5 * time.Second` → const, evaluation
  `constant` / `Int` / exact `5000000000` / duration `5s`.
- **duration constant use** — `internal/node/state/core/state.go:28`
  `stateDBBusyTimeoutMS = int64(stateDBBusyTimeout / time.Millisecond)` →
  maximal value site, constant exact `5000`, duration `5µs`; operand uses of
  `stateDBBusyTimeout` and `time.Millisecond` recorded separately.
- **timeout field declaration** — `internal/controller/app/database.go:32`
  `DatabaseBusyTimeout time.Duration` → `field`, dynamic; its `time.Duration`
  type reference recorded as `type_ref`.
- **timeout field use** — `internal/controller/app/database.go:47`
  `if cfg.DatabaseBusyTimeout.Milliseconds() <= 0 {` → value + object_use.
- **connect timeout field** — `internal/controller/sshtransport/dial.go:39`
  `ConnectTimeout time.Duration` → `field`, dynamic.
- **connect timeout guard** — `internal/controller/sshtransport/dial.go:208`
  `if endpoint.ConnectTimeout <= 0 {` → operand value site; the untyped `0` is
  duration-typed in context and recorded as `constant` `0s`.
- **connect timeout consumption** — `internal/controller/sshtransport/dial.go:255`
  `netDialer := net.Dialer{Timeout: endpoint.ConnectTimeout}` → `field_value`
  site plus an `object_use` of `net.Dialer.Timeout` (duration-typed field).
- **clock pair (elapsed-time measurement)** —
  `internal/controller/store/core/transactor.go:31` `started := time.Now()` and
  `:43` `slog.Duration("duration", time.Since(started))` → the `time.Since`
  call is the single `duration_typed=true` time call (result `time.Duration`).
- **representative timer/ticker sites** — **none exist in production code**: 0
  `time.NewTimer`, 0 `time.NewTicker`, 0 `time.After`, 0 `time.AfterFunc`,
  0 `time.Tick`, 0 `time.Sleep`, 0 `context.WithTimeout`,
  0 `context.WithDeadline` in the 83 production files (independently confirmed
  by grep above). Recorded as factual counts, not a judgment.
- **parse/format** — `internal/controller/store/credentials/get.go:66`
  `createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)` → argument
  `time.RFC3339Nano` carries its exact go/constant String value
  `"2006-01-02T15:04:05.999999999Z07:00"`.

A full positional audit of **all 59** records (39 time calls + 3 declarations +
17 uses) against the source lines of a fresh `772d0bb…` checkout reported
**0 mismatches** (each record's `file:line:column` was checked to contain the
recorded token on the recorded line).

Unresolved/dynamic facts are separated, never guessed: `unresolved` count is 0
(no `time` selector lacks a `go/types` binding), and every non-constant duration
expression carries `evaluation.kind="dynamic"` with a mechanical reason.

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
| dirty tree | add `DIRTY_MARKER` file to the checkout | exit 1, `working tree not clean`, **no artifact** |
| not a work tree | `-source /tmp/e08-notgit` (non-git dir) | exit 1, `not a git repository`, **no artifact** |

Provenance was verified BEFORE generation: `git -C /work/zcode-wt/src-E
rev-parse HEAD` == `772d0bb93401e62d52b9eaa272c89b810f413de6` and
`git status --porcelain` empty; the tree was still clean after every run. The
committed artifact was produced on the clean read-only frozen checkout; the
mailbox-base worktree `/work/zcode-wt/E08` was never analyzed.

## Determinism / byte-identical proof (two independent clean frozen checkouts)

Two separate fresh checkouts (`git clone` + `git checkout --detach 772d0bb…`),
each with its **own** GOCACHE/GOMODCACHE/GOPATH, analyzed offline (`GOPROXY=off`,
`-mod=readonly`) via `run.sh`:

| run | checkout | output sha-256 (time-index.json) |
|---|---|---|
| A | `/tmp/e08-det1` (HEAD `772d0bb…`, cache `/tmp/e08-cache1`) | `e1eea80a364f20cff9023ec65583bd0a49634edab13ab627917abe65307c856d` |
| B | `/tmp/e08-det2` (HEAD `772d0bb…`, cache `/tmp/e08-cache2`) | `e1eea80a364f20cff9023ec65583bd0a49634edab13ab627917abe65307c856d` |

`cmp` of both `time-index.json` → **identical**; `cmp` of both `time-index.tsv`
→ **identical**; both also byte-identical to the committed artifacts. All
sorting is explicit (`file, line, column` plus stable tiebreakers per section);
keys are sorted at every level via a `map[string]interface{}` round-trip with
`json.Number`, so there is no map-order dependence; no timestamps, absolute or
host paths anywhere in the artifact.

## Stop conditions honored

No stop condition fired: all 26 production packages type-checked cleanly, the
stdlib `time` package resolved to exactly one canonical instance, every
go/constant evaluation succeeded, the count-reconciliation identity held, and
`unresolved` is empty. Had any of those failed the generator would have stopped
and written no artifact (no regex or source-repair degradation). No timeout
suitability judgment was made at any point.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E08/main.go
zcode_docs/tools/ZSB-E08/go.mod
zcode_docs/tools/ZSB-E08/go.sum
zcode_docs/tools/ZSB-E08/README.md
zcode_docs/tools/ZSB-E08/run.sh
zcode_docs/artifacts/ZSB-E08/time-index.json
zcode_docs/artifacts/ZSB-E08/time-index.tsv
zcode_docs/receipts/ZSB-E08.md
```

`git diff --name-only fd5eacae…HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E08/**`, `zcode_docs/receipts/ZSB-E08.md`);
`git diff --check` clean. No `main`, `docs/**`, `.github/**`, product code
(`cmd/**`, `internal/**`, `web/**`, `migrations/**`, root `go.mod`/`go.sum`),
another task directory, or Codex/PM/Dependabot branch touched; no product
dependencies added (the generator's `golang.org/x/tools` is a tool-only
dependency inside `zcode_docs/`).

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-E08/time-index.json    # parses
git diff --check                                        # clean
git diff --name-only fd5eacae5c1bae9cd1002fca32a75e4f70656ef1..HEAD   # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E08/time-index.json  # e1eea80a…
gofmt -l zcode_docs/tools/ZSB-E08                       # empty
( cd zcode_docs/tools/ZSB-E08 && go vet ./... )          # clean
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches, or another task directory. No public contract, readiness, ownership,
provider, schema/migration, security, compliance, coverage or priority
conclusion; no timeout-suitability or correctness judgment. No labels changed,
no PR opened/merged, no `gh`.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
