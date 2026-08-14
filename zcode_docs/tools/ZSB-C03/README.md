# ZSB-C03 — TypeScript exported-symbol consumer index

Symbol-level offline map from **EXPORTED declarations under `web/src`** to their
imports, re-exports, and resolved consumer references, built with the
`typescript` compiler API (Program + TypeChecker).

## What it does

- Builds a TypeScript `Program` from the frozen `web/tsconfig.app.json` (which
  `include`s `src`) using the `typescript` version pinned by the frozen
  `web/package-lock.json`.
- Enumerates every exported declaration under `web/src`:
  - local declarations (`export function|class|interface|type|const|enum|...`,
    `export default`) → `declaration: "local"`
  - re-exports (`export {x} from './y'`, `export type {x} from './y'`) →
    `declaration: "reexport"`
- For every import / re-export reference, resolves it through the checker
  (`getSymbolAtLocation` → `getAliasedSymbol` → canonical declaration) and emits
  a consumer **only** when it resolves to the **same declaration symbol** as the
  exported declaration. Value vs type-only usage and re-exports are separated.
- Records external (non-`web/src`) imports, unresolved imports, dynamic
  `import()` calls, `export *` wildcards and namespace imports explicitly.
- Records compiler diagnostics **raw** (no PASS/RED interpretation). No
  DTO/route/product contracts are inferred.

## Provenance gate (mandatory)

`analyze.js -source <checkout> -source-commit <sha> ...` verifies, **before any
analysis or artifact is written**:

1. `-source` is inside a git work tree;
2. `git rev-parse HEAD` equals the declared `-source-commit`;
3. `git status --porcelain` is empty.

On any failure it exits `1` and writes **no** artifact.

## Files

- `analyze.js` — the analyzer (CommonJS Node script; uses the externally
  installed `typescript`, never writes `node_modules` into the repo).
- `run.sh` — installs frozen deps in an external dir, runs the analyzer **twice**
  on independent clean detached frozen checkouts (`7eb22808`), and proves the two
  outputs are byte-identical before copying one to
  `zcode_docs/artifacts/ZSB-C03/consumers.json`.
- `analyze-mismatch-test.sh` — provenance mismatch-rejection proof (wrong HEAD
  and dirty working tree each rejected with exit 1 and no artifact).

## Usage

```sh
# external deps install (typescript 5.6.3 + the frozen lockfile):
./run.sh install

# two-run byte-identical proof + write artifact:
./run.sh

# provenance mismatch rejection proof:
./analyze-mismatch-test.sh
```

The `typescript` compiler and all `web` dependencies are installed into an
**external** temp dir (`/tmp/c03-deps` by default) via `npm ci` against the
frozen `web/package-lock.json`; `web/package*.json` and `node_modules` are never
written into the repo. The analyzer points the program at a transient symlinked
`node_modules` inside the throwaway frozen checkout only (after the gate).

## Output shape (`consumers.json`)

```
meta            task/source base commit, typescript version, input counts,
                input_sha256 (over sorted "relpath\n<file-sha256>\n"), per-file
                hashes, summary counts.
exports[]       sorted by export_key = "<web-rel>::<kind>::<name>"
                module, name, kind, declaration (local|reexport), type_only,
                canonical_key/module/name, line, consumers[].
  consumers[]   sorted; usage value|type|reexport, module, name, line, column.
                Attached to the canonical (local) declaration; barrel
                re-export records carry the canonical link and empty consumers
                (they themselves appear as usage=reexport on the canonical).
external_imports[]    resolved imports outside web/src (react, etc.), value/type.
unresolved_imports[]  references the checker could not resolve.
dynamic_imports[]     import() expressions.
wildcard_reexports[]  `export * [as ns] from './x'`.
namespace_imports[]   `import * as ns from './x'`.
diagnostics[]         raw ts diagnostics (category/code/message/line), sorted.
```

All paths are `web/`-relative (e.g. `src/api/ApiClient.ts`); no timestamps or
absolute paths; arrays are stably sorted so the artifact is reproducible.
