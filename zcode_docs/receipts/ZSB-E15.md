# ZSB-E15 receipt — Web route and navigation surface index

- **Issue:** wcyws/xui #452 (ZSB-E15) — Web route and navigation surface index
- **Task ID:** `ZSB-E15`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh` except read-only fetch of issue #452)
- **Branch:** `zcode/ZSB-E15-web-route-navigation-surface-index`
- **Worktree:** `/work/zcode-wt/E15`
- **Mailbox base (worktree HEAD):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6` (`/work/zcode-wt/src-E`, verified clean, never written to)
- **blocked_by:** none

## Value

An offline index of the **route declarations and navigation consumers** under
`web/src` so pages and path literals are searchable — pure navigation facts.
Router API usage (`createBrowserRouter`, `useRoutes`, `<Route>`, `<Link>`,
`<NavLink>`, `useNavigate`/`navigate`) is resolved by **TypeChecker symbol
identity** (`getSymbolAtLocation` → `getAliasedSymbol` alias chain → canonical
declaration file + node start, matched against the exact `react-router-dom`
module export symbols). **No text matching.** Literal paths are preserved
verbatim; params (`:seg`), splat (`*`) and every non-literal expression are
marked mechanically as dynamic facts. No routing contract is defined; no
product route is changed or validated.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| typescript (frozen `web/package-lock.json` pin = installed = tool pin) | `5.6.3` |
| react-router-dom (frozen lock) | `6.30.4` |
| tsconfig used for the Program | `web/tsconfig.app.json` (`include: ["src"]`) |
| src `.ts` / `.tsx` files hashed | 11 / 14 (25) |
| web tsconfig files hashed | 3 (`tsconfig.json`, `tsconfig.app.json`, `tsconfig.node.json`) |
| frozen lock hashed | 1 (`web/package-lock.json`) |
| total inputs hashed | 29 |
| input_sha256 | `56a1ff4462ed76cdd7048a32db84af5d19f00451d72ac9e2bed57c341f3f9d5c` |

`input_sha256` is the sha256 over sorted `webRel\n<file-sha256>\n` records
(web-relative paths). It was **recomputed independently** with shell
`git ls-tree`/`git show` + `sha256sum` (no analyzer code) and matches the
artifact value exactly; all 29 per-file records match.

## Tool

`zcode_docs/tools/ZSB-E15/` — `analyze.js` (Node + frozen external
`typescript`), `package.json` (pins `typescript` `5.6.3`; never installed in
the repo), `run.sh <source-checkout> <source-commit> <out-dir>`,
`analyze-mismatch-test.sh`, `README.md`. Deps are `npm ci`-installed from the
frozen `web/package-lock.json` at the source base into `/tmp/e15-deps`
(external; `run.sh` asserts pin == lock == installed). The two analysis runs
each use a **fresh shared-alternate clone** in `/tmp` checked out at the
frozen commit (nothing registered in or written to any existing repo; the
read-only source base is only read via `git show`/`ls-tree`/`clone`).

```
./run.sh /work/zcode-wt/src-E 772d0bb93401e62d52b9eaa272c89b810f413de6 \
  /work/zcode-wt/E15/zcode_docs/artifacts/ZSB-E15
./analyze-mismatch-test.sh
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E15/analyze.js` | `b1d8ac44514a342ef59588a1601d3fef7d1666b1999466e75d781e0dd53e46da` |
| `tools/ZSB-E15/package.json` | `4fe75925e6d537fa4d971c15485be62c261161817fbb858b877d18454ed3275a` |
| `tools/ZSB-E15/README.md` | `71db057cddd960efcb09f9ead4c48f2a94fb110eef937ee6a8b9594eca4c1350` |
| `tools/ZSB-E15/run.sh` | `7f48ad8d336f0ac6d407989591c495dfd6145c9b07a8621d82a81e97fe905145` |
| `tools/ZSB-E15/analyze-mismatch-test.sh` | `958dc964059d9ff6f39848481490fe2edec82bcc06293f62db3b8a6e2b65831b` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E15/routes.json` | 38211 | `235d9cc55a7422c42dfdb9fc0b4d88f24bd71a53955a950bc52e7c1f9a188fda` |

JSON shape: stable `meta` (task/source commit, compiler + react-router-dom
lock versions, tsconfig used, resolution/dynamic-fact models, input counts +
`input_sha256` + per-file hashes, reconciled counts, keys recursively sorted,
indent 2 + trailing newline) plus sorted sections: `router_exports`,
`route_tables`, `route_declarations` (route_key, api, route_table,
parent_route_key, depth, path/path_kind/path_params/path_splat, index,
element with component symbol resolved to its canonical web/src declaration,
attributes with literal values, property_names), `navigation_link_navlink`
(to_kind literal/dynamic/missing + preserved literal or verbatim expression),
`navigate_bindings`, `navigate_calls`, `router_imports` (per-binding
identity resolution), `router_import_statements`, `router_symbol_usage`,
`other_router_module_imports`, `dynamic_facts`, `unresolved_facts` (empty by
construction), `diagnostics` (raw). All paths web-relative; no timestamps,
host or absolute paths.

## Minimum proof — results

**Program build:** 0 syntactic + 0 semantic + 0 global diagnostics
(`blocking_diagnostics: 0`); the Program's `web/src` file set equals the
25-file frozen input set exactly (enforced, else exit 1).

**All recognized router imports resolve to react-router-dom:** 6 import
statements, **9/9 bindings resolved by identity** (`resolved_identity: true`,
`resolved_to: react-router-dom::<name>`): `createBrowserRouter`,
`RouterProvider` (App.tsx), `NavLink`, `Outlet` (AppShell.tsx), `Link` x4,
`useParams` (pages). 0 unresolved; 0 other `react-router*` module imports.
Usage sites resolved by identity: `Link` 10, `NavLink` 2, `Outlet` 1,
`RouterProvider` 1, `createBrowserRouter` 1, `useParams` 1 (16 total; JSX
opening and closing tags each contribute their identifier occurrence).

**Count reconciliation (all enforced in-tool, exit 1 on mismatch):**

| fact | count |
|---|---|
| route tables (`createBrowserRouter`) | 1 (assigned to `router`, `src/App.tsx:10`) |
| route declarations | 13 = 12 path-literal + 0 path-dynamic + 1 index + 0 no-path |
| nested (depth 1, root `/` at depth 0) | 12 children under `src/App.tsx:11` |
| routes with path params | 1 (`nodes/:nodeId/xray`, param `nodeId`; `path_params_total: 1`) |
| splat routes | 1 (`*`) |
| route elements resolved to JSX components | 13 (AppShell, DashboardPage, NodesPage, XrayPage x2, PlaceholderPage x7, NotFoundPage); 0 dynamic |
| navigation sites | 6 = 5 `Link` + 1 `NavLink` + 0 `navigate()` |
| navigation literal / dynamic / missing | 3 / 3 / 0 |
| `useNavigate` bindings | 0 |
| Route JSX / useRoutes declarations | 0 each (none in source) |

**Sample sites source-checked (frozen source shown verbatim):**

- `web/src/App.tsx:10` — `const router = createBrowserRouter([` (table;
  assigned_to `router`).
- `web/src/App.tsx:11` — `{` root route `path: '/'` → element `<AppShell />`
  (component declaration `src/AppShell.tsx:26` `export function AppShell() {`).
- `web/src/App.tsx:15` — `{ index: true, element: <DashboardPage /> },` (index
  route, no path).
- `web/src/App.tsx:17` — `{ path: 'nodes/:nodeId/xray', element: <XrayPage /> },`
  (nested, param `nodeId`; XrayPage declared `src/pages/XrayPage.tsx:20`).
- `web/src/App.tsx:27` — `{ path: '*', element: <NotFoundPage /> },` (splat).
- `web/src/AppShell.tsx:34-36` — `<NavLink` … `to={item.to}` (dynamic
  destination, `PropertyAccessExpression`, recorded not guessed).
- `web/src/pages/NodesPage.tsx:49` — `<Link to={`/nodes/${node.id}/xray`}>{node.name}</Link>`
  (dynamic `TemplateExpression` destination).
- `web/src/pages/DashboardPage.tsx:49` — `<Link className="panel__link" to="/nodes">View nodes &rarr;</Link>`
  (literal `/nodes`).
- `web/src/pages/PlaceholderPage.tsx:15` — `export function PlaceholderPage({ title, wave }: PlaceholderPageProps) {`
  (element component for the 7 reserved slots; `title`/`wave` attribute
  literals recorded, e.g. `title="Clients" wave="Wave 3"` at `App.tsx:20`).

## Provenance gate + mismatch-rejection proof

`analyze.js -source <checkout> -source-commit <sha>` verifies, **before any
analysis or artifact write**: (1) `-source` is inside a git work tree; (2)
`git rev-parse HEAD` equals the declared commit; (3) `git status --porcelain`
empty. On failure: exit 1, **no artifact**. `run.sh` additionally asserts the
declared source base itself is clean at the declared commit before starting.
Verified (`analyze-mismatch-test.sh`, all PASS):

| case | result |
|---|---|
| wrong HEAD (checkout at `fd5eacae…` declared as `772d0bb…`) | exit 1, `HEAD … != declared …`, no artifact |
| dirty tree (checkout at `772d0bb…` + modified `web/src/main.tsx`) | exit 1, `working tree not clean`, no artifact |
| not a work tree (`-source /tmp/e15-notgit`) | exit 1, `not a git work tree`, no artifact |
| read-only base `/work/zcode-wt/src-E` declared with mismatched commit | exit 1, no artifact; base still clean (0 dirty entries) afterwards |

## Determinism / byte-identical proof

Three independent two-run proofs (six analyzer runs total over fresh
shared-alternate clones at `772d0bb…`), plus an earlier probe run — every run
produced byte-identical output:

| run | output sha-256 (`routes.json`) |
|---|---|
| proof 1 run A | `235d9cc55a7422c42dfdb9fc0b4d88f24bd71a53955a950bc52e7c1f9a188fda` |
| proof 1 run B | `235d9cc55a7422c42dfdb9fc0b4d88f24bd71a53955a950bc52e7c1f9a188fda` |
| proof 2 runs A/B (post-run.sh-edit re-verification) | identical (`cmp` PASS) |
| committed artifact | `235d9cc55a7422c42dfdb9fc0b4d88f24bd71a53955a950bc52e7c1f9a188fda` |

All sorting explicit (sections by stable keys, sites by module/line/column,
keys recursively sorted); no timestamps, host paths, or map-iteration order.

## Stop condition honored

The `react-router-dom` module symbol resolved; all 9 import bindings resolved
by identity; the `createBrowserRouter` argument and all `children` are static
array/object literals (no runtime interpretation required); 0 blocking
diagnostics — so the index was produced. Had any of those failed, the tool
would exit 1 and write nothing (enforced in code). No product route was
changed or validated; no contract inferred.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E15/analyze.js
zcode_docs/tools/ZSB-E15/package.json
zcode_docs/tools/ZSB-E15/README.md
zcode_docs/tools/ZSB-E15/run.sh
zcode_docs/tools/ZSB-E15/analyze-mismatch-test.sh
zcode_docs/artifacts/ZSB-E15/routes.json
zcode_docs/receipts/ZSB-E15.md
```

`git diff --name-only fd5eacae…HEAD` ⊆ allowlist; `git diff --check` clean.
No `main`, `docs/**`, `.github/**`, product code (`cmd/**`, `internal/**`,
`web/**`, `go.mod`, `go.sum`), migrations, or another task directory touched.
All node_modules/caches/checkouts external to the repo (`/tmp`); the frozen
read-only source base was never written to.

## Verification commands (re-runnable)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-E15/routes.json > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-E15/routes.json                        # 235d9cc5…
git diff --check                                                          # clean
git diff --name-only fd5eacae..HEAD                                       # allowlist only
zcode_docs/tools/ZSB-E15/run.sh /work/zcode-wt/src-E \
  772d0bb93401e62d52b9eaa272c89b810f413de6 /tmp/e15-verify                # byte-identical
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, or another task directory. No architecture, ownership,
schema, migration, contract, readiness, security, compliance, coverage or
priority conclusion. No labels changed, no PR opened/merged.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
