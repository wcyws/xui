# ZSB-F11 — TypeScript async / Promise / browser-timer surface index

Offline, compiler-aware index of the **async surface** under `web/src` at the
frozen source base: async callables, await expressions, Promise
constructor/combinator value sites, Promise type references, and browser timer
creation/clear sites — each with enclosing canonical symbol, repo-relative
path, line/column, and a literal/dynamic/missing classification of timer
delays/handles. Pure index facts; **no** leak, ordering, retry,
timeout-suitability or performance inference.

## What it does

- `analyze.mjs` builds a TypeScript `Program` from the frozen
  `web/tsconfig.app.json` (`include: ["src"]`) with the `typescript` version
  pinned by the frozen `web/package-lock.json` (compiler supplied from an
  EXTERNAL `node_modules`; nothing is written into the repo), then walks every
  git-tracked `web/src` `.ts`/`.tsx` input and emits:
  - **async callables** — every function-like with the `async` modifier
    (functions, methods, method signatures, accessors, constructors,
    function expressions, arrows). Arrows assigned to variables carry
    `assigned_to`; arrows passed inline carry `argument_of`; each row records
    its own enclosing canonical symbol and its `await_count`.
  - **await expressions** — every `AwaitExpression` with the enclosing
    canonical symbol and the awaited expression recorded verbatim
    (kind + text).
  - **promise ops (value sites)** — `new Promise` and
    `Promise.all/allSettled/race/any/resolve/reject` (as found), resolved by
    TypeChecker identity to the global Promise.
  - **promise type references** — `Promise<...>` in type positions, kept in a
    separate section because type positions are not value sites.
  - **timers** — `setTimeout`/`setInterval`/`clearTimeout`/`clearInterval`
    calls (bare identifier or `window.`/`globalThis.`/`self.` receiver form),
    with delay (creation: argument index 1) / handle (clear: argument index 0)
    classified `literal` (plain `NumericLiteral`, value recorded) /
    `dynamic` (any other expression; kind + verbatim text) / `missing`.
- **Identity, not text matching:** every timer / Promise site is resolved
  through the checker (`getSymbolAtLocation` → alias chain → canonical
  declaration). A site counts as a **global/browser** site only when the
  canonical declaration lives in a TypeScript default library file.
  Locally declared lookalikes (same name declared under `web/src`) are
  recorded in `lookalike_exclusions` (and enumerated as
  `local_lookalike_declarations`) and are NOT counted as timer/promise sites.
  Identity that cannot be resolved is recorded in `unresolved_facts`, never
  guessed.
- **Diagnostics are recorded raw** (syntactic + semantic + global); no
  PASS/RED interpretation.
- The Program's `web/src` file set is asserted equal to the frozen input file
  set (exit 1 otherwise).

## Independent second pass (count reconciliation)

`scan-syntax.mjs` re-counts the same categories with a **different method**:
standalone `ts.createSourceFile` parses (no Program, no TypeChecker) plus a
lexical-scope shadow model for lookalike exclusion, and the identical
literal/dynamic/missing argument rule. `run.sh` reconciles every count path
of the syntax scan against the compiler-aware counts and exits 1 on any
difference.

## Provenance gate (mandatory)

`analyze.mjs`/`scan-syntax.mjs -source <checkout> -source-commit <sha>` verify,
**before any analysis or artifact is written**:

1. `-source` is inside a git work tree;
2. `git rev-parse HEAD` equals the declared `-source-commit`;
3. `git status --porcelain` is empty.

On failure: exit 1, **no output** (proved by `analyze-mismatch-test.sh` for
wrong HEAD, dirty tree and non-work-tree, for both tools).

## Files

- `analyze.mjs` — compiler-aware analyzer (ESM Node script).
- `scan-syntax.mjs` — independent syntax-scan second pass.
- `run.sh` — installs the frozen lockfile deps into an external temp dir,
  makes two fresh shared-alternate checkouts of the frozen commit, runs the
  scan + analyzer on each, reconciles counts, proves byte-identical outputs
  and writes `async_surface.json` + `summary.json` into the artifact dir.
- `analyze-mismatch-test.sh` — provenance mismatch-rejection proof.
- `lookalike-probe.sh` — positive/negative probe of the lookalike exclusion
  machinery on a throwaway mutated tree in a task-private scratch clone (a
  local `function setTimeout` must be excluded; a genuine global
  `setTimeout(..., 250)` must be counted with a literal delay; analyzer and
  syntax scan must agree).
- `package.json` — pins `typescript` `5.6.3` (asserted equal to the frozen
  lockfile pin and the installed version; never installed in the repo).

## Usage

```sh
./run.sh                                    # defaults: this repo, frozen
                                            # commit 1472317..., artifact dir
./run.sh <repo> <source-commit> <out-dir>   # explicit
./analyze-mismatch-test.sh                  # gate rejection proof
./lookalike-probe.sh                        # lookalike exclusion probe
```

Deps (`typescript 5.6.3` + frozen `web` lockfile) are `npm ci`-installed into
a task-private `mktemp -d` scratch root (`ZSB_F11_DEPS_DIR` overrides the
deps location). Clones, checkouts, logs and scratch outputs live under the
same invocation-private root, which an EXIT trap removes; no fixed/global
path is created or recursively deleted, so concurrent invocations never
collide. `web/` is never written except for a transient `node_modules`
symlink inside the throwaway frozen checkout (after the gate;
`web/.gitignore` ignores it).

## Output shape

`artifacts/ZSB-F11/async_surface.json`:

```
meta            task/source base/mailbox base commits, typescript version,
                tsconfig used, identity/classification models, input counts,
                input_sha256 (over sorted "webRel\n<file-sha256>\n"), per-file
                hashes, reconciled counts.
async_callables[]  key/module/kind/name/assigned_to/argument_of/enclosing
                   (kind+name+qualified)/line/column/declared_return_type/
                   await_count.
awaits[]           module/enclosing/line/column/expression_kind/
                   expression_text.
promise_ops[]      kind (new|all|allSettled|race|any|resolve|reject)/name/
                   enclosing/line/column/type_arguments/argument_count/
                   resolved_identity/resolved_to.
promise_type_references[]  module/enclosing/line/column/type_arguments/
                   verbatim/resolved_to.
timers[]           kind/receiver/enclosing/line/column/argument_count/
                   resolved_to/delay|handle {classification,value,
                   expression_kind,expression_text}.
lookalike_exclusions[]  sites whose name matched but resolved local/external.
local_lookalike_declarations[]  watched names declared under web/src.
unresolved_facts[] identity that could not be resolved (explicit).
diagnostics[]      raw ts diagnostics.
```

`artifacts/ZSB-F11/summary.json` — compact meta + counts + per-module
breakdown.

All paths are `web/`-relative (e.g. `src/api/mockApiClient.ts`); no
timestamps, host or absolute paths; all object keys recursively sorted and
arrays stably sorted, so the artifacts are byte-reproducible.

## Rework note (2026-08-15)

Codex fixed-head review finding (Issue #484): the scripts used global fixed
`/tmp/f11-*` paths (deps cache, checkouts, logs, probe outputs) and
recursively cleaned them, which conflicts with independent high-concurrency
task execution. Fix: every script now creates ONE invocation-private
`mktemp -d` scratch root (`${TMPDIR:-/tmp}/zsb-f11*.XXXXXX`), puts everything
under it, and removes exactly that root via an EXIT trap; no fixed/global
path is created or `rm -rf`'d anymore (`ZSB_F11_DEPS_DIR` still overrides the
deps location and defaults to a private subdir). Output contract unchanged:
artifacts regenerated by the reworked scripts are byte-identical to the
previously committed ones.
