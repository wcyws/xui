# ZSB-E15 — Web route and navigation surface index

Offline index of the **route declarations and navigation consumers** under
`web/src`, built with the `typescript` compiler API (Program + TypeChecker).
Pure navigation facts: pages and path literals become searchable. No routing
contract is defined, no product route is changed or validated.

## What it does

- Builds a TypeScript `Program` from the frozen `web/tsconfig.app.json`
  (which `include`s `src`) with the `typescript` version pinned by the frozen
  `web/package-lock.json` (5.6.3; external install, never inside the repo).
  Any **error** diagnostic is blocking → exit 1, no artifact.
- Resolves every router API usage by **SYMBOL IDENTITY** through the
  TypeChecker: a usage counts only when
  `getSymbolAtLocation → getAliasedSymbol (alias chain) → canonical
  declaration (source file + node start)` matches the exact export symbol of
  the `react-router-dom` module. **No text matching anywhere.**
- Records mechanically, exactly the frozen issue surface:
  - `createBrowserRouter` / `createHashRouter` / `createMemoryRouter` /
    `useRoutes` route-table calls (argument must be a literal array of route
    object literals, nested `children` included) and `<Route …>` JSX
    declarations (nesting via JSX parents);
  - each route's `path` (literal preserved verbatim; `:param` segments and
    `*` splat marked mechanically; non-literal → dynamic fact),
    `index`, and `element` component symbol resolved to its canonical
    declaration under `web/src` (attributes with literal values kept);
  - `<Link to=…>` / `<NavLink to=…>` destinations (literal preserved;
    expressions → dynamic fact with kind + verbatim source text);
  - `useNavigate()` bindings and `navigate(…)` call targets.
- Separates **dynamic facts** (non-literal path/to/target expressions,
  non-JSX elements) and **unresolved facts** into their own buckets — nothing
  is guessed, no data flow is interpreted.
- Reconciles counts (declarations vs literal/dynamic/index split, navigation
  sites vs literal/dynamic split, import bindings vs unresolved) and exits 1
  if any invariant breaks.
- Proves every recognized `react-router-dom` import binding resolves by
  identity (`router_imports[].resolved_identity`) and indexes all router
  symbol usage sites (`router_symbol_usage`).

## Stop conditions (exit 1, no artifact)

`react-router-dom` module symbol unresolved; any router import binding
unresolved by identity; a route-table argument / `children` not a static
array of object literals (route shape requires runtime interpretation);
blocking Program diagnostics. Never a guess, never a product-route change.

## Provenance gate (mandatory)

`analyze.js -source <checkout> -source-commit <sha> …` verifies, **before any
analysis or artifact is written**:

1. `-source` is inside a git work tree;
2. `git rev-parse HEAD` equals the declared `-source-commit`;
3. `git status --porcelain` is empty.

On any failure it exits `1` and writes **no** artifact.

## Files

- `analyze.js` — the analyzer (CommonJS Node script; uses the externally
  installed `typescript`, never writes `node_modules` into the repo).
- `package.json` — pins the frozen `typescript` version (5.6.3). NOT installed
  here; `run.sh` installs the frozen `web/package-lock.json` deps into an
  external temp dir and asserts pin == lock == installed.
- `run.sh <source-checkout> <source-commit> <out-dir>` — installs external
  deps, creates **two independent clean checkouts** of the frozen commit
  (shared-alternate clones in `/tmp`; nothing is registered in any existing
  repo), runs the gated analyzer on each, proves byte-identical output
  (`cmp`) and copies it to `<out-dir>/routes.json`.
- `analyze-mismatch-test.sh` — provenance rejection proof: wrong HEAD, dirty
  tree, non-git dir, and the read-only source base declared with a mismatched
  commit (each must exit 1 and write nothing).

## Usage

```sh
./run.sh /work/zcode-wt/src-E 772d0bb93401e62d52b9eaa272c89b810f413de6 \
  "$PWD/../../artifacts/ZSB-E15"

./analyze-mismatch-test.sh   # after run.sh (needs the external deps)
```

The compiler and all `web` dependencies live in `/tmp/e15-deps`
(`ZSB_E15_DEPS_DIR` overridable); the analyzer points the Program at a
transient `web/node_modules` symlink inside the throwaway checkout only
(after the gate). The read-only frozen source checkout is only read via
`git show` / `ls-tree` / `git clone --shared` and never written to.

## Output shape (`routes.json`)

```
meta                  task/source base commit, typescript + react-router-dom
                      lock versions, tsconfig used, resolution/dynamic-fact
                      models, input counts, input_sha256 (over sorted
                      "webRel\n<file-sha256>\n" records), per-file hashes,
                      reconciled counts.
router_exports[]      react-router-dom export anchors (name, decl key ok).
route_tables[]        createBrowserRouter/useRoutes calls: table key, api,
                      assigned variable, direct route count, options props.
route_declarations[]  sorted by route_key: api, route_table, parent_route_key,
                      depth, path/path_kind/path_params/path_splat, index,
                      element {component, component_module, component_line,
                      attributes}, property_names.
navigation_link_navlink[]  Link/NavLink sites: nav_key, api, to_kind
                      (literal|dynamic|missing), to / to_expression(_kind),
                      attribute_names.
navigate_bindings[]   useNavigate() call sites and bound variable names.
navigate_calls[]      navigate(...) calls with target literal/dynamic.
router_imports[]      every react-router-dom import binding with
                      resolved_identity + resolved_to.
router_import_statements[]  import statements (module symbol resolved flag).
router_symbol_usage[] every react-router-dom export usage site by identity.
dynamic_facts[]       non-literal expressions (what/module/line/kind/text).
unresolved_facts[]    empty by construction (unresolved router symbols stop).
diagnostics[]         raw ts diagnostics (none blocking; sorted).
```

All paths are `web/`-relative (e.g. `src/App.tsx`); no timestamps, host or
absolute paths; keys recursively sorted (JSON indent 2 + trailing newline) so
the artifact is byte-reproducible.
