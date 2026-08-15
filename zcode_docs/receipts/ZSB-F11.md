# ZSB-F11 receipt — TypeScript async promise and timer surface index

- **Issue:** wcyws/xui #484 (ZSB-F11) — TypeScript async promise and timer surface index
- **Task ID:** `ZSB-F11`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, nothing pushed)
- **Branch:** `zcode/ZSB-F11-ts-async-timer-index`
- **Worktree:** `/work/zcode-wt/F11`
- **Mailbox base (worktree base):** `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- **Read-only frozen SOURCE base (analyzed):** `147231777d3e84e2519df8f27f4166bd506cc8be` (fresh shared-alternate clones under task-private `mktemp -d` scratch roots per run; never written to)
- **blocked_by:** none

## Value

An offline index of the **async surface** under `web/src`: async callables
(functions/methods/accessors/arrows), await expressions, Promise
constructor/combinator **value** sites, Promise **type** references, and
browser timer creation/clear sites — each with enclosing canonical symbol,
repo-relative path, line/column, and a literal/dynamic/missing classification
of timer delay/handle arguments. Global/browser symbol identity is resolved by
the TypeScript **TypeChecker** (`getSymbolAtLocation` → alias chain → canonical
declaration): a site counts only when the canonical declaration lives in a
TypeScript default library file; locally declared lookalikes are recorded and
excluded, never guessed. Pure index facts — no leak, ordering, retry, timeout
suitability or performance inference; diagnostics recorded raw.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `147231777d3e84e2519df8f27f4166bd506cc8be` |
| mailbox base | `3ec596f13d83687e4157691b767dabb9d5fd3dee` |
| typescript (frozen `web/package-lock.json` pin = installed = tool pin) | `5.6.3` |
| tsconfig used for the Program | `web/tsconfig.app.json` (`include: ["src"]`) |
| src `.ts` / `.tsx` files hashed | 11 / 14 (25) |
| web tsconfig files hashed | 3 (`tsconfig.json`, `tsconfig.app.json`, `tsconfig.node.json`) |
| package files hashed | 2 (`web/package.json`, `web/package-lock.json`) |
| total inputs hashed | 30 |
| input_sha256 | `c29d86c6fd16f1fe897e6a72a7382b5aa072c59f71a7343d02514774c8c2a780` |

`input_sha256` is the sha256 over sorted `webRel\n<file-sha256>\n` records
(web-relative paths). It was **recomputed independently** with shell
`git ls-tree`/`git show` + `sha256sum` (no analyzer code) and matches the
artifact value exactly; all 30 per-file records match.

## Tool

`zcode_docs/tools/ZSB-F11/` — `analyze.mjs` (compiler-aware analyzer),
`scan-syntax.mjs` (independent syntax-scan second pass), `run.sh`
(external deps + two fresh checkouts + reconcile + byte-identity proof),
`analyze-mismatch-test.sh` (provenance gate rejection proof),
`lookalike-probe.sh` (lookalike exclusion positive/negative probe),
`package.json` (pins `typescript` `5.6.3`; never installed in the repo),
`README.md`. Deps are `npm ci`-installed from the frozen
`web/package-lock.json` at the source base into a **task-private `mktemp -d`
scratch root** (default; `ZSB_F11_DEPS_DIR` overrides; external — `run.sh`
asserts pin == lock == installed). Every script puts all scratch state (deps,
clones, checkouts, logs, probe outputs) under ONE invocation-private
`mktemp -d` root (`${TMPDIR:-/tmp}/zsb-f11*.XXXXXX`) removed by an EXIT trap;
no fixed/global path is created or `rm -rf`'d, so concurrent invocations
never collide. Every analysis run uses a fresh shared-alternate clone
checked out at the frozen commit (nothing registered in or written to any
repo; the repo is only read via `git show`/`ls-tree`/`clone`). The analyzer
points the Program at a transient
symlinked `node_modules` inside the throwaway checkout only (after the gate;
`web/.gitignore` ignores `node_modules`).

```
./run.sh                                   # two-run byte-identical proof
./analyze-mismatch-test.sh                 # gate rejection proof
./lookalike-probe.sh                       # lookalike exclusion probe
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-F11/analyze.mjs` | `a66d550ce11441dc00128e079d94ecc448bb48f6347e8cca0556f067ee3554aa` |
| `tools/ZSB-F11/scan-syntax.mjs` | `893cc2458f1f677fb0b1dbb9b664ad7bdd86dc39a6b7c56a2837a1e2eb02b65b` |
| `tools/ZSB-F11/run.sh` | `9d1d1d6e6328fe4fe2ff4a20609b217bdf6b39d83f53ea64273960a72ef1d5d8` |
| `tools/ZSB-F11/analyze-mismatch-test.sh` | `a330c69111f9485eba901e1529cb03a79073321657fe43d18d43b0de2c46b0a8` |
| `tools/ZSB-F11/lookalike-probe.sh` | `e1964d71fb6982bfd3637b2f5b77a63da9f9da3fa573dbef8bf5c7b1d34d7db5` |
| `tools/ZSB-F11/package.json` | `cbce7be17fb12dc6c1a4135bb778b18dd686df7241e460bf81ebb6e0a31922a8` |
| `tools/ZSB-F11/README.md` | `dfb54d617eec40b61454cbe8957d9c86c16ddc85956a6f10edb6e3f1aba5b499` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-F11/async_surface.json` | 21344 | `450a040b6799b3da2a7be7bad94f0f09bfc70336de102bb71b14954e93509234` |
| `artifacts/ZSB-F11/summary.json` | 5616 | `3b0fefb34d00ec3ac6575c6d9f1205009fcfce1b776bdb438bc3ceebf861ad06` |

JSON shape: stable `meta` (task/source base/mailbox base commits, compiler
version, tsconfig used, identity/classification models, input counts +
`input_sha256` + 30 per-file hashes, counts; keys recursively sorted, indent 2
+ trailing newline) plus sorted sections `async_callables` (kind, name,
`assigned_to`/`argument_of`, enclosing kind+name+qualified, declared return
type, `await_count`), `awaits` (expression kind + verbatim text),
`promise_ops` (new/all/allSettled/race/any/resolve/reject, resolved identity),
`promise_type_references` (type positions, separate from value sites),
`timers` (receiver form, delay/handle literal/dynamic/missing),
`lookalike_exclusions`, `local_lookalike_declarations`, `unresolved_facts`,
`diagnostics` (raw). All paths web-relative; no timestamps, host or absolute
paths.

## Minimum proof — results

**Program build:** 0 syntactic + 0 semantic + 0 global diagnostics (raw,
recorded as empty `diagnostics`); the Program's `web/src` file set equals the
25-file frozen input set exactly (enforced, else exit 1).

**Counts (compiler-aware, reconciled with the independent syntax scan):**

| fact | count |
|---|---|
| async callables | **9** = 7 `async_method` + 2 `async_arrow` (0 functions/accessors/constructors) |
| — `src/api/mockApiClient.ts` | 7 async methods of `MockApiClient` (145, 158, 163, 170, 177, 182, 246) |
| — `src/hooks/useApiData.ts` | 2 async arrows passed to `useAsync` (30 in `useNode`, 44 in `useXrayConfig`) |
| await expressions | **7** (all in mockApiClient.ts: 146, 159, 164, 171, 178, 183, 254; each `await delay(...)` — 6× `READ_LATENCY_MS`, 1× `1500`) |
| promise ops (value sites) | **1** = `new Promise` × 1; `all`/`allSettled`/`race`/`any`/`resolve`/`reject` × 0 each (none in source, as found) |
| promise type references | **14** (ApiClient.ts 6, mockApiClient.ts 7, useAsync.ts 1) |
| timers | **1** = `setTimeout` × 1; `setInterval`/`clearTimeout`/`clearInterval` × 0 each (as found) |
| delay classification | literal 0 / **dynamic 1** / missing 0 |
| handle classification | literal 0 / dynamic 0 / missing 0 (no clear sites) |
| lookalike exclusions | **0** (no local declarations of watched names exist in web/src) |
| local lookalike declarations | **0** (enumerated: none) |
| unresolved identity sites | **0** |
| diagnostics | **0** |

Every count path of the independent syntax scan (standalone
`createSourceFile` parse + lexical-scope shadow model; no Program/TypeChecker)
equals the compiler-aware counts — `reconcile OK` enforced in `run.sh`
(exit 1 on any difference), on both runs, in all three two-run proofs.

**Lookalike verification:** the analyzer and the scanner each enumerate local
declarations of `setTimeout`/`setInterval`/`clearTimeout`/`clearInterval`/
`Promise` under `web/src` — **none exist** (`local_lookalike_declarations: 0`),
so `lookalike_exclusions: 0` is legitimate, not a silent zero. To prove the
machinery classifies rather than silently passing, `lookalike-probe.sh` builds
a throwaway mutated tree in a task-private scratch clone (committed in the
scratch clone so the
provenance gate legitimately passes) containing a local
`function setTimeout(...)` + same-file call (must be excluded) and a genuine
global `setTimeout(() => …, 250)` in another file (must count, literal 250).
Result (both methods agreeing): `setTimeout` sites 2 (frozen dynamic one +
probe literal one), delays {literal 1, dynamic 1}, exclusions 1 pinned to the
local declaration, declaration enumeration 1 — PASS.

**Representative sites source-checked (frozen source shown verbatim at the
exact file:line:column):**

- `web/src/api/mockApiClient.ts:145:3` — `async getDashboardSummary(): Promise<Result<DashboardSummary>> {`
  (async method of `MockApiClient`, declared return type recorded).
- `web/src/api/mockApiClient.ts:146:5` — `await delay(READ_LATENCY_MS);`
  (await inside `MockApiClient.getDashboardSummary`).
- `web/src/api/mockApiClient.ts:246:3` — `private async runScript(id: string): Promise<void> {`
  (async method; its await at 254:7 is `await delay(1500);`).
- `web/src/api/mockApiClient.ts:39:31` — `new Promise<void>((resolve) => …`
  (promise op `new`, type argument `void`, enclosing arrow `delay`,
  resolved by identity to `lib.es5.d.ts::Promise`).
- `web/src/api/mockApiClient.ts:39:62` — `setTimeout(resolve, ms)`
  (timer site, receiver `global`, delay argument `ms` → **dynamic**
  (Identifier, not a plain numeric literal), resolved by identity to
  `lib.dom.d.ts::setTimeout`). No `clearTimeout`/`clearInterval` counterpart
  sites exist in the frozen source (as found; recorded as 0, not guessed).
- `web/src/hooks/useApiData.ts:30:5` and `:44:5` — `async (c) => {`
  (async arrows, `argument_of: useAsync`, enclosing `useNode` /
  `useXrayConfig`).
- `web/src/api/ApiClient.ts:38:26` — `Promise<Result<DashboardSummary>>`
  (promise type reference, enclosing `ApiClient.getDashboardSummary`
  interface method signature, resolved to `lib.es5.d.ts::Promise`).

**Diagnostics factual:** recorded raw in `diagnostics` — empty (0 syntactic,
0 semantic, 0 global across the 25 web/src files).

## Provenance gate + mismatch-rejection proof

`analyze.mjs` / `scan-syntax.mjs -source <checkout> -source-commit <sha>`
verify, **before any analysis or artifact write**: (1) `-source` is inside a
git work tree; (2) `git rev-parse HEAD` equals the declared commit; (3)
`git status --porcelain` empty. On failure: exit 1, **no artifact**. Verified
(`analyze-mismatch-test.sh`, all PASS for both tools):

| case | result |
|---|---|
| wrong HEAD (checkout at mailbox base `3ec596f…` declared as `1472317…`) | exit 1, `HEAD … != declared …`, no artifact |
| dirty tree (checkout at `1472317…` + appended line in `web/src/main.tsx`) | exit 1, `working tree not clean`, no artifact |
| not a work tree (`-source` a plain non-git directory under the task-private scratch root) | exit 1, no artifact |

## Determinism / byte-identical proof

Three independent two-run proofs (six analyzer + six scanner runs over fresh
shared-alternate clones at `1472317…`), the final one on the final tree —
every run byte-identical:

| run | async_surface.json sha-256 | summary.json sha-256 |
|---|---|---|
| proof 1 A/B (pre enum-name fix baseline discarded) | — | — |
| proof 2 run A | `450a040b6799b3da2a7be7bad94f0f09bfc70336de102bb71b14954e93509234` | `3b0fefb34d00ec3ac6575c6d9f1205009fcfce1b776bdb438bc3ceebf861ad06` |
| proof 2 run B | identical (`cmp` PASS) | identical (`cmp` PASS) |
| proof 3 runs A/B (final tree) | identical (`cmp` PASS) | identical (`cmp` PASS) |
| committed artifact | `450a040b6799b3da2a7be7bad94f0f09bfc70336de102bb71b14954e93509234` | `3b0fefb34d00ec3ac6575c6d9f1205009fcfce1b776bdb438bc3ceebf861ad06` |

The syntax-scan outputs were also byte-identical per proof
(`089a632927703554a75c5b41d733d53d46c2524ec458b808171578b892dcf906` for the
final tree). All sorting explicit (sections by module/line/column, keys
recursively sorted); no timestamps, host paths or map-iteration order.

## Stop condition honored

The Program builds with 0 blocking diagnostics; the Program `web/src` file set
equals the frozen input set; every timer/promise site identity resolved (0
unresolved). The index was therefore produced. Had syntax/resolution failure
prevented identity, the tool would exit 1 and write nothing (enforced in
code). No product behavior was changed or validated; no leak/ordering/retry/
timeout/performance conclusion is drawn.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-F11/analyze.mjs
zcode_docs/tools/ZSB-F11/scan-syntax.mjs
zcode_docs/tools/ZSB-F11/run.sh
zcode_docs/tools/ZSB-F11/analyze-mismatch-test.sh
zcode_docs/tools/ZSB-F11/lookalike-probe.sh
zcode_docs/tools/ZSB-F11/package.json
zcode_docs/tools/ZSB-F11/README.md
zcode_docs/artifacts/ZSB-F11/async_surface.json
zcode_docs/artifacts/ZSB-F11/summary.json
zcode_docs/receipts/ZSB-F11.md
```

`git status --porcelain` shows only these paths (all new files);
`git diff --check` clean (artifacts are JSON — no TSV rows, no trailing
tabs). No `main`, `docs/**`, `.github/**`, product code (`cmd/**`,
`internal/**`, `web/**`, `go.mod`, `go.sum`), migrations, or another task
directory touched. All node_modules/clones/caches external to the repo
(task-private `mktemp` roots); nothing pushed.

## Rework (2026-08-15, Codex fixed-head review finding)

**Finding** (Issue #484, state=finding): `run.sh` used global fixed
`/tmp/f11-runA` / `/tmp/f11-runB` paths (and the sibling scripts
`/tmp/f11-deps`, `/tmp/f11-mismatch*`, `/tmp/f11-lookalike-probe*`) and
recursively cleaned them — conflicting with independent high-concurrency
task execution.

**Fix** (tool-only; output contract unchanged): every script now creates ONE
invocation-private `mktemp -d` scratch root (`${TMPDIR:-/tmp}/zsb-f11*.XXXXXX`)
and places all scratch state under it — deps, clones, checkouts, logs, probe
outputs — removed by an EXIT trap of exactly that root. No fixed/global path
is created or `rm -rf`'d anymore; `install_deps` no longer pre-cleans its
target (`mkdir -p` only; `npm ci` manages `node_modules` itself).
`ZSB_F11_DEPS_DIR` still overrides the deps location and now defaults to
`$WORK_DIR/deps` (task-private); `analyze-mismatch-test.sh` and
`lookalike-probe.sh` bootstrap their own deps when no override is set (their
old message assumed the removed shared `/tmp/f11-deps` cache). Artifacts were
NOT regenerated into the commit — they were regenerated by the reworked
scripts in a fresh clone and proven byte-identical to the committed ones
below, so the committed artifact blobs are unchanged.

**Fresh evidence (rework verification, from a fresh clone of the rework tree
at the frozen source base `1472317…`):**

| check | result |
|---|---|
| `./run.sh` fresh invocation #1 | reconcile OK ×2; A/B byte-identical; artifacts `450a040b…` / `3b0fefb3…` == committed |
| `./run.sh` fresh invocation #2 (new private root) | reconcile OK ×2; byte-identical; `git status` in the clone shows artifacts unmodified |
| two `./run.sh` invocations run **concurrently** | both PASS, both byte-identical to committed (private roots never collide) |
| `./lookalike-probe.sh` (default private paths, self-bootstrapped deps) | PASS — exclusions 1, literal 250 counted, both methods agree |
| `ZSB_F11_DEPS_DIR=<task-private cache> ./analyze-mismatch-test.sh` | all 6 gate cases PASS (exit 1, no artifact) |
| counts re-check | 9 async callables / 7 awaits / 1 `new Promise` / 1 `setTimeout` (dynamic delay) / 0 lookalikes — identical to the receipt table above |
| leftover scan after all runs | no `/tmp/f11-*`; every `zsb-f11*` root trap-removed on exit |

Changed in this rework: `tools/ZSB-F11/run.sh`,
`tools/ZSB-F11/analyze-mismatch-test.sh`, `tools/ZSB-F11/lookalike-probe.sh`,
`tools/ZSB-F11/README.md`, `receipts/ZSB-F11.md` (this note + tool hash
table). `analyze.mjs`, `scan-syntax.mjs`, `package.json` and both committed
artifacts are untouched (hashes above unchanged).

## Verification commands (re-runnable)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-F11/async_surface.json > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-F11/summary.json > /dev/null        # parses
sha256sum zcode_docs/artifacts/ZSB-F11/*.json        # 450a040b… / 3b0fefb3…
git diff --check                                     # clean
zcode_docs/tools/ZSB-F11/run.sh                      # two-run byte-identical
zcode_docs/tools/ZSB-F11/analyze-mismatch-test.sh    # 6 gate cases PASS
zcode_docs/tools/ZSB-F11/lookalike-probe.sh          # exclusion probe PASS
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, or another task directory. No architecture, ownership,
schema, migration, contract, readiness, security, compliance, coverage or
priority conclusion. No labels changed, no PR opened/merged, nothing pushed.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
