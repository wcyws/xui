# ZSB-E13 — React component JSX consumer graph

Offline map from local React component declarations under `web/src` to their
JSX usage sites, built with the `typescript` compiler API (Program +
TypeChecker) and **checker symbol identity** — never text/name matching.

## What it does

- Builds a TypeScript `Program` from the frozen `web/tsconfig.app.json`
  (`include: src`, `jsx: react-jsx`) using the `typescript` version pinned by
  the frozen `web/package-lock.json` (5.6.3), installed **externally**.
- Identifies local component declarations (function / const-arrow / class)
  under `web/src`: a declaration is a component **iff** (a) its canonical
  symbol is used as a JSX tag anywhere in the program, OR (b) one of its own
  (non-nested) `return` statements returns JSX syntax. Both predicates are
  mechanical; no component architecture is inferred.
- Records **every JSX element site** (`JsxOpeningElement` +
  `JsxSelfClosingElement`) and resolves the consumed tag through the
  TypeChecker: `getSymbolAtLocation` → `getAliasedSymbol` chain → canonical
  declaration. This follows imports **and barrel re-exports** to the canonical
  declaration (`components/index.ts`, `pages/index.ts`).
- Buckets every site:
  - `local` — canonical declaration under `web/src` (the consumer graph edge);
  - `intrinsic` — lowercase-first identifier tags (JSX name rule → host/DOM
    string tag, never a value binding);
  - `external` — resolved to a declaration outside `web/src` (react,
    react-router-dom, member-expression tags like `<Ctx.Provider/>`);
  - `unresolved` / `dynamic` — checker could not resolve / non-identifier tag
    form. **Never guessed.**
- Each site records consumer file/line/column, the innermost enclosing local
  component (or module scope), and for local sites the alias chain plus the
  binding kind (`same_file` | `direct_import` | `reexport_import` with the
  import module specifier and its resolved barrel module).
- JSX fragments (no tag) are counted separately and are not element sites.
- Compiler diagnostics are recorded **raw**.

## Stop condition honored

If the Program has module-resolution errors (TS2307/TS2306/“Cannot find
module”) in `web/src`, or the Program's `web/src` file set differs from the
frozen input set, the tool exits 1, writes **no artifact**, and prints a
BLOCKER message. No inference on incomplete resolution.

## Provenance gate (mandatory)

`analyze.js -source <checkout> -source-commit <sha> ...` verifies, **before
any analysis or artifact is written**:

1. `-source` is inside a git work tree;
2. `git rev-parse HEAD` equals the declared `-source-commit`;
3. `git status --porcelain` is empty.

On any failure it exits `1` and writes **no** artifact.

## Files

- `analyze.js` — the analyzer (CommonJS Node script; uses the externally
  installed `typescript`, never writes `node_modules` into the repo).
- `package.json` — pins the frozen compiler version (`typescript` 5.6.3).
  Dependencies are NOT installed here; `run.sh` installs the frozen
  `web/package-lock.json` into an external temp dir instead.
- `run.sh` — orchestrator. `./run.sh <source-checkout> <source-commit>
  <out-dir>` runs the analyzer once; `./run.sh proof <source> <commit>
  [<artifact-out>]` performs the full two-run byte-identical proof on two
  independent fresh clones of `<source>` at `<commit>` (normally the frozen
  source base `772d0bb9…`) and then writes the artifact (default:
  `zcode_docs/artifacts/ZSB-E13/jsx-consumer-graph.json` relative to this
  script's repository root). All repo-relative paths are derived from the
  script's own location (`BASH_SOURCE`), so it runs from any checkout at any
  HEAD; there is no `install` subcommand — external deps are installed
  automatically on first use.
- `analyze-mismatch-test.sh` — provenance mismatch-rejection proof (wrong
  HEAD, dirty tree, non-git dir each rejected with exit 1 and no artifact).
  Takes the clone source explicitly: `./analyze-mismatch-test.sh
  <source-remote-or-checkout>` (must contain both the frozen source base
  commit and the mailbox-base commit).

## Usage

```sh
# single-run mode:
./run.sh <source-checkout> <source-commit> <out-dir>

# two-run byte-identical proof + write artifact:
./run.sh proof <source-containing-772d0bb> 772d0bb93401e62d52b9eaa272c89b810f413de6

# provenance mismatch rejection proof:
./analyze-mismatch-test.sh <source-containing-772d0bb-and-fd5eaca>
```

External deps (typescript 5.6.3 + the frozen lockfile) are installed
automatically into the **external** temp dir on the first invocation
(`ZSB_E13_DEPS_DIR`, default `/tmp/e13-deps`); there is no separate install
step.

The `typescript` compiler and all `web` dependencies are installed into an
**external** temp dir (`/tmp/e13-deps` by default) via `npm ci` against the
frozen `web/package-lock.json` at the source base; `node_modules` is never
written into the repo. The analyzer points the program at a transient symlinked
`node_modules` inside the throwaway clone only (after the gate).

## Output shape (`jsx-consumer-graph.json`)

```
meta              task/source base commit, typescript version, tsconfig, jsx
                  option, input counts, input_sha256 (over sorted
                  "webRel\n<file-sha256>\n"), per-file hashes, summary counts,
                  resolution/component/tag-classification models, exclusions.
components[]      sorted by component_key = "<web-rel>::<name>"; module, name,
                  kind, exported, line, column, returns_jsx, used_as_jsx_tag,
                  jsx_tag_use_count, consumers[].
  consumers[]     sorted by file/line/column; tag, binding
                  (same_file|direct_import|reexport_import), import module
                  specifier + resolved barrel module, scope
                  (component|module), enclosing consumer component.
local_sites[]     every local-resolution JSX site with the full checker alias
                  chain (import specifier -> [barrel hops] -> declaration).
intrinsic_sites[] lowercase DOM/host tags.
external_sites[]  tags resolving outside web/src (react, react-router-dom,
                  <Ctx.Provider/> member tags), with external package.
unresolved_sites[] checker-could-not-resolve tags (with reason).
dynamic_sites[]   member-expression / non-identifier tags that cannot be
                  resolved statically (with reason).
diagnostics[]     raw ts diagnostics (category/code/message/line), sorted.
```

All paths are `web/`-relative (e.g. `src/pages/DashboardPage.tsx`); external
declarations are labeled by package (`<package:react-router-dom>`); no
timestamps, host paths or environment-derived ordering; arrays are explicitly
sorted so the artifact is byte-reproducible.
