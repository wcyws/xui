# ZSB-E14 — React hook and dependency-array inventory

Offline, symbol-resolved map of **React hook call sites under `web/src`**:
hook kind (React built-in / local custom / external package), resolved hook
identity, enclosing declaration, assigned binding, and literal
dependency-array facts — built with the `typescript` compiler API
(Program + TypeChecker).

## What it does

- Builds a TypeScript `Program` from the frozen `web/tsconfig.app.json`
  (which `include`s `src`) using the `typescript` version locked by the
  frozen `web/package-lock.json` (5.6.3). Any blocking (error) diagnostic
  aborts the run (exit 1, no artifact).
- Collects hook-call candidates mechanically: `CallExpression` with an
  `Identifier` callee matching `/^use[A-Z0-9]/`. This is a **candidate
  filter only** — classification is never by name.
- Resolves every candidate by **symbol identity** through the TypeChecker:
  `getSymbolAtLocation(callee)` → `getAliasedSymbol` chain → canonical
  declaration. Classification:
  - declaration under `web/src` → **local custom hook**;
  - declaration in the `react` / `@types/react` package AND name in the
    frozen built-in list (`useState`, `useReducer`, `useEffect`,
    `useLayoutEffect`, `useMemo`, `useCallback`, `useRef`, `useContext`)
    → **react_builtin**;
  - any other external declaration (e.g. `react-router-dom`'s `useParams`)
    → separate **external_package_use_calls** fact bucket;
  - unresolvable candidate → **stop condition**: exit 1, no artifact.
- For each hook call site records, mechanically:
  - **enclosing declaration** (function/method/arrow, name, module, line,
    exported flag);
  - **assigned binding** (identifier / array pattern / object pattern /
    statement, with const-ness and element names);
  - **dependency-array facts**: the first `ArrayLiteralExpression` argument
    is recorded with each element classified (identifier → resolved identity
    via the checker; spread/other → syntax-kind fact). For
    `useEffect`/`useLayoutEffect`/`useMemo`/`useCallback` a present
    non-literal argument at index 1 (e.g. a forwarded `deps` parameter) is
    recorded as `dynamic`; otherwise `not_present`. No dependency
    completeness, rendering or performance judgment is made.
- Also inventories every local `use*` function declaration under `web/src`
  (kind, line, exported, number of resolved calls).
- Records raw TypeScript diagnostics (expected empty; blocking ones abort).

## Provenance gate (mandatory)

`analyze.js -source <checkout> -source-commit <sha> ...` verifies, **before
any analysis or artifact is written**:

1. `-source` is inside a git work tree;
2. `git rev-parse HEAD` equals the declared `-source-commit`;
3. `git status --porcelain` is empty.

On any failure it exits `1` and writes **no** artifact.

## Files

- `analyze.js` — the analyzer (CommonJS Node script; loads the EXTERNAL
  `typescript`, verifies the pinned version `5.6.3`, never writes
  `node_modules` into the repo).
- `package.json` — pins the frozen TypeScript version (5.6.3). Never
  installed here; `run.sh` installs the full frozen `web/package-lock.json`
  into an external temp dir instead.
- `run.sh` — `./run.sh <source-checkout> <source-commit> <out-dir>`:
  installs frozen deps externally, pre-verifies the source base, creates two
  independent throwaway clones of the frozen commit (the read-only frozen
  checkout is never written to or analyzed), runs the analyzer on each, and
  proves byte-identical output (`cmp` on both files) before copying
  `hook_inventory.json` + `hook_calls.tsv` into `<out-dir>`.
- `analyze-gate-test.sh` — provenance mismatch-rejection proof (wrong HEAD,
  dirty tree, non-git dir each rejected with exit 1 and no artifact).

## Usage

```sh
# full two-run determinism proof + write artifacts:
./run.sh /work/zcode-wt/src-E 772d0bb93401e62d52b9eaa272c89b810f413de6 \
  ../../artifacts/ZSB-E14

# provenance mismatch rejection proof:
./analyze-gate-test.sh /work/zcode-wt/src-E 772d0bb93401e62d52b9eaa272c89b810f413de6
```

Deps (typescript 5.6.3 + the full frozen `web` lockfile: `@types/react`,
`react-router-dom`, …) are installed via `npm ci` into an **external** temp
dir (`/tmp/e14-deps` by default, override with `ZSB_E14_DEPS_DIR`). The
analyzer points the Program at a transient `web/node_modules` symlink inside
the throwaway analyzed clone only (after the gate). Throwaway clones are made
with `git clone --shared --no-checkout` + `checkout --detach` so nothing is
ever written into the frozen read-only checkout or its git dir.

## Output shape (`hook_inventory.json`)

```
meta                   task_id, source_base_commit, typescript_version,
                       tsconfig_used, candidate_rule, resolution_model,
                       react_builtin_hook_list, deps_rule, input_counts,
                       input_sha256 (over sorted "relpath\n<file-sha256>\n",
                       relpath relative to web/), input_files[], counts{}.
hook_calls[]           sorted by (module, line, column, call_name).
                       module/line/column of the callee, call_name,
                       hook_kind (react_builtin|local_custom), resolved{}
                       (package | module+key+declaration_line), argument
                       counts/kinds, enclosing{}, binding{}, deps{}.
local_hook_definitions[]  every local use* declaration under web/src, with
                       call_count (resolved calls mapped by canonical key).
external_package_use_calls[]  external use* calls (facts, e.g. useParams).
unresolved_use_calls[] must be empty (else the run stopped).
diagnostics[]          raw ts diagnostics (file, category, code, message,
                       line, column), sorted.
```

`hook_calls.tsv` is a flat one-line-per-call-site view.

All paths are `web/`-relative (e.g. `src/hooks/useAsync.ts`); no timestamps,
host paths or environment-derived ordering; JSON is serialized with sorted
object keys, indent 2, trailing newline, so the artifact is byte-reproducible.
