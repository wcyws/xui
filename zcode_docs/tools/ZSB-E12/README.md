# ZSB-E12 — TypeScript named-type dependency graph

Compiler-resolved dependency graph between LOCAL TypeScript named-type
declarations under `web/src`, built with the `typescript` compiler API
(Program + TypeChecker) at the version pinned by the frozen
`web/package-lock.json` (5.6.3).

## What it does

- Builds a TypeScript `Program` from the frozen `web/tsconfig.app.json`
  (which `include`s `src`) using the `typescript` version pinned by the frozen
  lockfile (installed into an EXTERNAL temp dir, never into the repo).
- Enumerates graph nodes:
  - module-top-level **interface / type alias / class / enum** declarations
    under `web/src` (exported or not);
  - **exported function signatures** (exported function declarations and
    exported const function expressions).
- Walks each node's **signature-level type positions** only (members,
  heritage clauses, alias RHS, parameters, return types) and resolves every
  named-type reference through the checker
  (`getSymbolAtLocation` → `getAliasedSymbol` → canonical declaration symbol)
  matched by **symbol object identity** against the enumerated declaration
  symbols — never by name/text.
- Emits declaration-to-declaration edges with a role from the frozen
  contract: `field`, `parameter`, `result`, `extends`, `implements`, `union`,
  `intersection`, `generic argument` (`generic_argument`), `alias target`
  (`alias_target`). The role is derived from the nearest role-bearing
  syntactic ancestor (array/tuple/paren/type-operator/indexed-access/
  conditional containers are transparent).
- Separates **external** references (react, lib types, …), **unresolved**
  references, **dynamic facts** (type-position `import()` and `typeof`
  queries that do not resolve to a local named type) and **unclassified**
  role positions instead of guessing any of them into the graph.
- Records compiler diagnostics **raw**. No DTO/product contracts inferred.

## Stop conditions honored

The run fails (exit 1, no artifact) if:

- the provenance gate fails (see below);
- the frozen compiler cannot build the Program / the Program's `web/src`
  file set differs from the frozen input set;
- local symbol identity is incomplete (ambiguous declaration keys, symbol
  collisions, or a reference resolving to a `web/src` declaration outside the
  enumerated node set);
- forward/reverse edge reconciliation fails.

## Provenance gate (mandatory)

`analyze.mjs -source <checkout> -source-commit <sha> ...` verifies, **before
any analysis or artifact is written**:

1. `-source` is inside a git work tree;
2. `git rev-parse HEAD` equals the declared `-source-commit`;
3. `git status --porcelain` is empty.

On any failure it exits `1` and writes **no** artifact. It also verifies the
loaded `typescript` version equals the version pinned by
`web/package-lock.json` at the source base.

## Files

- `analyze.mjs` — the analyzer (ESM Node script; uses the externally
  installed `typescript`, never writes `node_modules` into the repo).
- `package.json` — pins the frozen compiler version (`typescript` 5.6.3);
  `run.sh` cross-checks pin == frozen lock == installed. No install happens
  inside the repo.
- `run.sh` — orchestrator: `./run.sh <source-checkout> <source-commit>
  <out-dir>`. Installs the frozen web lockfile deps into an external temp dir
  (if missing), creates a throwaway clean clone at the declared commit
  (the read-only source checkout is only read, never written), runs the
  analyzer once, and writes `<out-dir>/type_graph.json`.
- `gate-test.sh` — provenance mismatch-rejection proof (wrong HEAD and dirty
  working tree each rejected with exit 1 and no artifact).

## Usage

```sh
# single run against the frozen source base:
./run.sh /work/zcode-wt/src-E 772d0bb93401e62d52b9eaa272c89b810f413de6 \
  zcode_docs/artifacts/ZSB-E12

# determinism proof (byte-identical):
./run.sh <source> <commit> /tmp/e12-out-a
./run.sh <source> <commit> /tmp/e12-out-b
cmp /tmp/e12-out-a/type_graph.json /tmp/e12-out-b/type_graph.json

# provenance mismatch rejection proof:
./gate-test.sh
```

The `typescript` compiler and all `web` dependencies are installed into an
**external** temp dir (`/tmp/e12-deps` by default, override with
`ZSB_E12_DEPS_DIR`) via `npm ci` against the frozen `web/package-lock.json`;
`node_modules` is never written into the repo. The analyzer points the
Program at a transient `web/node_modules` symlink inside the throwaway
checkout only (after the gate).

## Output shape (`type_graph.json`)

```
meta                     task/source base commit, typescript version, tsconfig,
                         resolution/node/role models, input counts + input_sha256
                         (over sorted "relpath\n<file-sha256>\n"), per-file hashes,
                         program file count, reconciliation counts, syntax facts.
declarations[]           sorted by key "<web-rel>::<name>"; kind
                         (interface|type_alias|class|enum|function), file, line,
                         column, exported, default_export, out_edges, in_edges.
edges[]                  sorted by (from_key, to_key, role); occurrences[]
                         (file, line, column) sorted — one per reference site.
external_references[]    resolved references outside web/src (module label,
                         name, role, site), sorted.
unresolved_references[]  references the checker could not resolve.
dynamic_facts[]          type-position import() and non-local typeof queries.
unclassified_type_references[]  named refs in positions with no contract role
                         (e.g. type-parameter constraints), never guessed.
diagnostics[]            raw ts diagnostics (category/code/message/line), sorted.
```

All paths are `web/`-relative (e.g. `src/api/types.ts`); no timestamps or
absolute paths; all arrays are stably sorted and all object keys are
recursively sorted, so the artifact is byte-reproducible.
