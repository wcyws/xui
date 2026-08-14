# ZSB-F10 — TypeScript direct static call graph tool

Frozen-compiler analyzer for Issue #483 (ZSB-F10): emits the local callable
declarations and every DIRECT static call edge of `web/src` at a declared
source base commit, using the TypeScript TypeChecker and symbol identity only
(never name/text matching).

## Components

| file | role |
|---|---|
| `analyze.mjs` | provenance-gated analyzer (ESM Node). Builds the TS Program from `web/tsconfig.app.json` with the compiler pinned by the frozen `web/package-lock.json`, enumerates local callable declarations, resolves every call/new/tagged-template callee by canonical symbol identity, and writes `call_graph.json` (+ `summary.json`) |
| `verify.mjs` | INDEPENDENT second-pass verifier. Re-derives every reconciliation count from the artifact JSON alone (no compiler, no source checkout, no analyzer code reuse) |
| `run.sh` | orchestrator: installs frozen lockfile deps into an EXTERNAL temp dir (`ZSB_F10_DEPS_DIR`, default `/tmp/f10-deps`), clones a throwaway clean checkout at the declared commit, runs the analyzer + verifier, prints sha256 |
| `gate-test.sh` | provenance mismatch-rejection proof (wrong HEAD, dirty tree — both must exit 1 and write NO artifact) |
| `package.json` | pins `typescript` `5.6.3` (the frozen `web/package-lock.json` pin); nothing is ever installed inside the repo |

## Usage

```
./run.sh <source-checkout> <source-commit> <out-dir>
# writes <out-dir>/call_graph.json and <out-dir>/summary.json
./gate-test.sh [source-checkout] [frozen-commit] [other-commit]
```

`<source-checkout>` is only READ (`git show`, clone objects via alternates);
analysis happens in a throwaway `git clone --shared --no-checkout` +
`git checkout --detach` under `/tmp`. The compiler and all web dependencies
live in the external deps dir; a transient `web/node_modules` symlink inside
the throwaway checkout (created only after the gate passes, removed in a
`finally`) makes them resolvable. Nothing is written into the repo worktree
or the source checkout.

## Provenance gate (in `analyze.mjs`, before any analysis/artifact)

1. `-source` is inside a git work tree;
2. `git rev-parse HEAD` == declared `-source-commit` (resolved to a full sha
   in the same object database);
3. `git status --porcelain` is empty;
4. the loaded `typescript` version == the pin in the frozen
   `web/package-lock.json` at the declared commit (and `run.sh` additionally
   checks it against this tool's `package.json` pin and the installed copy).

Any failure exits `1` and writes NO output file.

## Model

- Declarations: every local callable under `web/src` — function declarations,
  name-bound function expressions/arrows, standalone/anonymous function
  expressions and arrows, class and object-literal methods, interface method
  signatures, callable interface property signatures (checker-verified call
  signatures), constructors, get/set accessors, classes (callable via `new`),
  plus one module pseudo-scope per file (kind `module`) anchoring
  module-initializer call sites. Each carries path/line/column, kind,
  `generic` (declares type parameters), export-reachability, container kind,
  and reconciled out/in degrees.
- Direct edges: `CallExpression` / `NewExpression` / `TaggedTemplateExpression`
  whose callee resolves — `getSymbolAtLocation` → `getAliasedSymbol` chain →
  canonical declaration symbol matched by OBJECT IDENTITY against the
  enumerated declaration symbols (self-declaration verified so contextually
  typed object-literal members can never masquerade as a target) — to a local
  callable declaration. Barrel re-exports resolve through the alias chain to
  the original declaration. Occurrences record file/line/column, call kind
  (`call|new|tagged_template`) and optional chaining.
- Separate buckets (never guessed into the local graph):
  `external_calls` (npm packages), `intrinsic_calls` (typescript standard
  library), `dynamic_calls` (local function-typed values with exact binding
  identity, e.g. `setState(...)`, `fetcher(client)`; or unresolved callee
  expressions), `indirect_references` (value references that are NOT call
  sites to local callables), `jsx_references` (JSX tags — components are
  invoked by the JSX runtime factory, not by a direct `CallExpression`),
  `diagnostics` (raw).
- Stop conditions (exit 1, no artifact): gate failure, program `web/src` file
  set != frozen input set, ambiguous keys / symbol collisions, unknown edge
  endpoints, forward/reverse or call-site reconciliation failure.

## Determinism

All arrays are explicitly sorted (declarations by key; edges by
caller/callee; occurrences and every bucket by fixed field orders), every
object key is recursively sorted, all paths are `web/`-relative, and there
are no timestamps or host paths. Two fresh runs produce byte-identical
output.
