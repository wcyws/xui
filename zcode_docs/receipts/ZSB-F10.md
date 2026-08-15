# ZSB-F10 receipt — TypeScript direct static call graph

- **Issue:** wcyws/xui #483 (ZSB-F10) — TypeScript direct static call graph
- **Task ID:** `ZSB-F10`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` writes)
- **Branch:** `zcode/ZSB-F10-ts-direct-call-graph`
- **Worktree:** `/work/zcode-wt/F10`
- **Mailbox base (worktree HEAD at start):** `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- **Read-only frozen SOURCE base (analyzed):** `147231777d3e84e2519df8f27f4166bd506cc8be`
- **blocked_by:** none

## Value

A compiler-resolved **direct static call graph** of XUI web `web/src`: every
local callable declaration (functions, arrows, class/object-literal methods,
interface method signatures, callable interface property signatures,
constructors, accessors, classes, anonymous function expressions, plus one
module pseudo-scope per file anchoring module-initializer call sites) and
every direct call edge (`call` / `new` / tagged template) whose callee
resolves — via the frozen TypeScript TypeChecker, by **symbol identity**
(`getSymbolAtLocation` → `getAliasedSymbol` chain → canonical declaration
symbol matched by object identity, self-declaration verified) — to one of
those declarations. Edges carry canonical caller/callee keys, path/line,
function/method/generic classification and optional-chaining. Barrel
re-exports resolve through the alias chain to the original declaration.
External, intrinsic, dynamic (local function-typed values / unresolved) calls
and indirect (non-call) references are separated into their own buckets and
never guessed into the local graph. Compiler diagnostics recorded raw. Pure
navigation facts — no architecture, ownership or contract conclusions.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `147231777d3e84e2519df8f27f4166bd506cc8be` |
| mailbox base (worktree HEAD / PR target) | `3ec596f13d83687e4157691b767dabb9d5fd3dee` |
| frozen compiler | `typescript` `5.6.3` (pin in `web/package-lock.json` at the source base; tool `package.json` pins the same; `run.sh` triple-checks tool pin == frozen lock == installed) |
| tsconfig used | `web/tsconfig.app.json` (include `src`; Program host cwd pinned to `web/` so `types: ["vite/client"]` resolves exactly as `tsc -b`) |
| input files | `29` = `25` `web/src` `.ts/.tsx` (`11` `.ts` + `14` `.tsx`) + `3` tsconfig json + `web/package-lock.json` |
| input_sha256 | `56a1ff4462ed76cdd7048a32db84af5d19f00451d72ac9e2bed57c341f3f9d5c` |

`input_sha256` is the sha256 over the concatenation of
`webrel\n<file-sha256>\n` for all 29 inputs (sorted). It was recomputed
independently with shell `git ls-tree`/`git show` + `sha256sum` (58-line
payload) and matches the artifact exactly. `web/package.json` is read from the
git object store only as the vehicle for `npm ci` in the external deps dir;
the frozen authority is the lockfile, and only the 29 files above are hashed
as task inputs.

## Tool

`zcode_docs/tools/ZSB-F10/` — `analyze.mjs` (provenance-gated ESM analyzer),
`verify.mjs` (independent second-pass verifier over the artifact JSON alone),
`run.sh` (orchestrator), `gate-test.sh` (gate rejection proofs),
`package.json` (pins `typescript` `5.6.3`; nothing is installed inside the
repo), `README.md`. The compiler and all web deps are installed by `run.sh`
via `npm ci` against the frozen `web/package-lock.json` into an EXTERNAL temp
dir (`/tmp/f10-deps`, `ZSB_F10_DEPS_DIR` overridable). `run.sh` analyzes a
throwaway clean clone at the declared commit (`git clone --shared
--no-checkout` + `git checkout --detach`, both in `/tmp`); the read-only
source checkout `/work/zcode-wt/F10` is only READ (objects via alternates).
The analyzer's own gate independently verifies that clone (HEAD == commit,
clean porcelain) and points the Program at a transient `web/node_modules`
symlink inside the throwaway clone only (after the gate). Nothing is ever
written into the repo or the source checkout during analysis.

```
./run.sh <source-checkout> <source-commit> <out-dir>   # writes call_graph.json + summary.json, then verify.mjs
./gate-test.sh                                          # gate rejection proofs
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-F10/analyze.mjs` | `4c19e31b43eaaee40accf0dc05d009a68d7c8515d1c250a1c8488f18386a2af8` |
| `tools/ZSB-F10/verify.mjs` | `6af1eee00422f1f5f1353ac40517956a82c70cfc01141a28da6e5de5459c3e7f` |
| `tools/ZSB-F10/run.sh` | `e231195ad6c02e440557ce64e44571c5adf26ca6b1ebc3c7b377e7c88239dff3` |
| `tools/ZSB-F10/gate-test.sh` | `c32cf3c3d11f134668fd1c981a3de68b2b66e24fd9dde394873475a2f12d6a8f` |
| `tools/ZSB-F10/package.json` | `9d8974be7e25abe89b8681900ba42019fc3b73423e9ffeedc57e9ddaea500b3e` |
| `tools/ZSB-F10/README.md` | `0d88abd246e7aaa11559d78aadac2cdab9e42828a2132a80bd20aa0ac883036d` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-F10/call_graph.json` | 146917 | `71d486ce4b975b56d6ac951f3731c71f073f5053caa7c2a7e22ba74cd19c3281` |
| `artifacts/ZSB-F10/summary.json` | 2454 | `481f9902e4b798cd79f485df6e854de4705acbcbf6af41e2b7ebe7d662012f50` |

`call_graph.json` shape: `meta` (task id `ZSB-F10`, source base commit, mailbox
base commit, typescript version, tsconfig used, resolution/declaration/call/
bucket models, exclusions, input counts + `input_sha256` + per-file hashes,
program file count, full counts) + `declarations[]` (sorted by key; key, kind
`function|method|method_signature|property_signature|constructor|accessor|class|module`,
name, file, line, column, `generic`, `exported`, container kind/name, out/in
degrees) + `edges[]` (sorted by caller/callee; caller/callee kind + generic
classification; `occurrences[]` `{file,line,column,kind,optional_chain}`
sorted) + separate `external_calls[]`, `intrinsic_calls[]`, `dynamic_calls[]`,
`indirect_references[]`, `jsx_references[]`, `diagnostics[]` (raw). All paths
`web/`-relative; all arrays stably sorted; all object keys recursively
sorted; no timestamps, no absolute/host paths. `summary.json` carries the same
meta digest plus the sha256 of `call_graph.json`.

## Count reconciliation (issue contract)

| count | value |
|---|---|
| declarations | `122` (function `79`, module `25`, method `8`, method_signature `7`, property_signature `2`, class `1`, constructor `0`, accessor `0`); generic `5` |
| direct local edges (deduped) | `60` |
| direct local edge occurrences | `93` (call `92`, new `1`, tagged_template `0`) |
| forward_total | `60` |
| reverse_total | `60` |
| reconciled | `true` (asserted in-tool; re-derived independently from the JSON alone) |
| call_sites_total | `178` == `93` local + `11` external + `66` intrinsic + `8` dynamic (asserted in-tool and by verify.mjs) |
| external_calls | `11` (`@types/react` `7`, `@types/react-dom` `2`, `react-router-dom` `1`, `react-router` `1` — `useParams` canonically re-exported from `react-router`) |
| intrinsic_calls | `66` (`typescript:lib` builtins: `map` 11, `find` 7, `filter` 7, `push` 7, `get` 5, `delete` 3, `values` 2, `set` 2, `add` 2, `Map` 2, `Set` 2, `Error` 2, `Date`, `Promise`, `setTimeout`, `structuredClone`, `JSON.parse`, `JSON.stringify`, `toISOString`, `reduce`, `slice`, `catch`, `then`, `String`, `getElementById`, `has`) |
| dynamic_calls | `8`, all resolution `local-value` (`setState` ×7 — 4 in `useAsync`, 3 in `useWatchTask`, bound by the two `useState` destructure bindings — plus `fetcher(client)` in `useAsync`); `0` unresolved |
| indirect_references (NOT calls) | `2` (`value` `1`: `clone` passed to `.map(clone)` `src/api/mockApiClient.ts:179`; `typeof_query` `1`: `ReturnType<typeof useTasks>` `src/pages/XrayPage.tsx:16`) |
| jsx_references | `217` (local `53`, external `164`) — components are invoked by the JSX runtime factory, not by a direct `CallExpression`; host tags resolve canonically to `@types/react` `IntrinsicElements` members |
| diagnostics (raw) | `0` |
| program web/src files | `25` == frozen input src set (asserted both directions in-tool) |

Independent second pass (`verify.mjs`, artifact-only, no compiler, no analyzer
code reuse): declarations `122` unique+sorted keys, edge endpoints closed over
keys `0` violations, per-declaration out/in degrees re-summed `60`/`60`,
occurrences `93`, call-site bucket total `178`, every `meta.counts` field
re-counted from the arrays, `summary.json` meta + `call_graph_sha256` match —
`ZSB-F10 VERIFY OK`. The frozen compiler builds the Program with **0
diagnostics** (syntactic + semantic + global + options + config parse).

## Symbol-identity resolution proof (source-checked, file:line verbatim)

Edges were built by matching each callee's canonical symbol
(`getSymbolAtLocation` → `getAliasedSymbol` chain) against the enumerated
declaration symbols by **object identity** in a single Program — no name or
text matching anywhere. Representative edges source-checked against the
frozen source text at the recorded file:line:

- direct function call, generic callee —
  `src/hooks/useApiData.ts::useDashboardSummary` → `src/hooks/useAsync.ts::useAsync`
  [function/function, callee generic] — `web/src/hooks/useApiData.ts:18`
  `return useAsync<DashboardSummary>(client, (c) => c.getDashboardSummary(), []);`
- **barrel-aliased call** — `src/hooks/useApiData.ts::useDashboardSummary` →
  `src/api/context.tsx::useApiClient` — `useApiClient` is imported from the
  barrel `../api` (`web/src/api/index.ts:33`
  `export { ApiProvider, useApiClient } from './context';`) and resolves
  through the alias chain to the original declaration
  (`web/src/api/context.tsx:29` `export function useApiClient(): ApiClient {`);
  edge occurrence `web/src/hooks/useApiData.ts:17`
  `const client = useApiClient();`
- class construction (new) — `src/api/mockApiClient.ts::<module>` →
  `src/api/mockApiClient.ts::MockApiClient` [module/class] —
  `web/src/api/mockApiClient.ts:273`
  `export const mockApiClient: ApiClient = new MockApiClient();`
- method call, class implementation — `src/api/mockApiClient.ts::watchTask` →
  `src/api/mockApiClient.ts::runScript` [method/method] —
  `web/src/api/mockApiClient.ts:233` `void this.runScript(id);`
- method call, interface signature — `src/hooks/useWatchTask.ts::anonymous` →
  `src/api/ApiClient.ts::watchTask` [function/method_signature] — callee
  resolves to the `ApiClient` interface member declared at
  `web/src/api/ApiClient.ts:49`
  `watchTask(id: string, observer: TaskObserver): () => void;`; occurrence
  `web/src/hooks/useWatchTask.ts:31`
  `const unsubscribe = client.watchTask(taskId, {`
- callable property-signature call, optional chain —
  `src/api/mockApiClient.ts::runScript` → `src/api/ApiClient.ts::onLog`
  [method/property_signature] — occurrence
  `web/src/api/mockApiClient.ts:261`
  `if (appendedLog) observer.onLog?.(clone(appendedLog));`
  (`kind: "call"`, `optional_chain: true`)
- cross-module direct import — `src/api/mockApiClient.ts::notFound` →
  `src/api/errors.ts::err` [function/function] —
  `web/src/api/mockApiClient.ts:134`
  ``err('not_found', 'not_found', `${what} not found`, { refId });``

Dynamic/indirect separation: `setState(...)` (×7) and `fetcher(client)` are
recorded as `dynamic_calls` resolution `local-value` with the exact binding
declaration site (`web/src/hooks/useAsync.ts:29` / `:26`, `web/src/hooks/useWatchTask.ts:18`)
— calls through function-typed values are never guessed into the local graph.
`clone` passed to `.map(clone)` and `typeof useTasks` are recorded as
`indirect_references` (not calls). React hooks / router / DOM-builtins land in
`external_calls` / `intrinsic_calls`; JSX tags in `jsx_references`.

Rework note (2026-08-15, Codex fixed-head finding): receipt prose said `setState` ×6 while the authoritative table/artifact/fresh rebuild say ×7 — recounted the committed artifact (`jq '[.dynamic_calls[] | select(.callee_text == "setState")] | length' zcode_docs/artifacts/ZSB-F10/call_graph.json` → `7`: `useAsync.ts:38,43,45,53` + `useWatchTask.ts:26,29,33`) and corrected the prose above to ×7; receipt text only, tools/artifacts and all other frozen scope byte-identical to `0dbc8628`.

## Determinism / byte-identical proof

Three fresh runs (each with its own throwaway clone and fresh out-dir; B
invoked from cwd `/tmp`, C writing the committed artifact):

| run | out-dir | call_graph.json sha-256 | summary.json sha-256 |
|---|---|---|---|
| A | `/tmp/f10-out-a` | `71d486ce4b975b56d6ac951f3731c71f073f5053caa7c2a7e22ba74cd19c3281` | `481f9902e4b798cd79f485df6e854de4705acbcbf6af41e2b7ebe7d662012f50` |
| B (cwd `/tmp`) | `/tmp/f10-out-b` | `71d486ce…` (identical) | `481f9902…` (identical) |
| C (committed) | `zcode_docs/artifacts/ZSB-F10` | `71d486ce…` (identical) | `481f9902…` (identical) |

`cmp` A vs B → **identical**; `cmp` A vs C → **identical**. All sorting is
explicit (declarations by key; edges by caller/callee; occurrences and every
bucket by fixed field orders) and every object key is recursively sorted, so
no map-insertion or host ordering can leak.

## Provenance gate + mismatch-rejection proof

`analyze.mjs -source <checkout> -source-commit <sha>` verifies, before any
analysis or artifact: (1) `-source` inside a git work tree; (2)
`git rev-parse HEAD` == declared commit (resolved to full sha in the same
object database); (3) `git status --porcelain` empty; (4) loaded typescript
version == frozen lock pin. On any failure it exits `1` and writes **no**
artifact. `./gate-test.sh` proved:

| case | checkout | result |
|---|---|---|
| wrong HEAD | clone at `3ec596f…` declared `1472317…` | exit 1, `HEAD … != declared …`, **no artifact** |
| dirty tree | clone at `1472317…` + appended marker line | exit 1, `working tree not clean`, **no artifact** |

The committed artifact was produced on a clean checkout whose HEAD exactly
equals the source base `1472317…`; nothing was written into the repo worktree
during analysis (the transient `web/node_modules` symlink existed only inside
the `/tmp` clone).

## Stop condition honored

The frozen compiler built the Program cleanly (0 diagnostics; program
`web/src` file set == the 25-file frozen input set, asserted both
directions). Local symbol identity is complete: 0 key/symbol collisions,
0 edge endpoints outside the enumerated declaration set, forward/reverse
reconciliation `60` = `60`, and the call-site bucket reconciliation `178`
closes exactly. No edge required name matching (resolution is symbol-object
identity only). Had any of these failed, the tool would have exited 1 and
written no artifact.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-F10/README.md
zcode_docs/tools/ZSB-F10/analyze.mjs
zcode_docs/tools/ZSB-F10/gate-test.sh
zcode_docs/tools/ZSB-F10/package.json
zcode_docs/tools/ZSB-F10/run.sh
zcode_docs/tools/ZSB-F10/verify.mjs
zcode_docs/artifacts/ZSB-F10/call_graph.json
zcode_docs/artifacts/ZSB-F10/summary.json
zcode_docs/receipts/ZSB-F10.md
```

`git diff --name-only 3ec596f..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-F10/**`, `zcode_docs/receipts/ZSB-F10.md`).
No `main`, `docs/**`, `.github/**`, product code (`cmd/**`, `internal/**`,
`web/**`, `go.mod`, `go.sum`), migrations, other `ZSB-*` directories, other
worktrees, or the source checkout touched; no product dependencies added.

## Verification commands (re-runnable)

```
node -e "require('./zcode_docs/artifacts/ZSB-F10/call_graph.json')"     # parses
jq -e . zcode_docs/artifacts/ZSB-F10/call_graph.json                    # parses
jq -e . zcode_docs/artifacts/ZSB-F10/summary.json                       # parses
git diff --check                                                        # clean
git diff --name-only 3ec596f..HEAD                                      # allowlist only
sha256sum zcode_docs/artifacts/ZSB-F10/call_graph.json                  # 71d486ce…
zcode_docs/tools/ZSB-F10/run.sh /work/zcode-wt/F10 \
  147231777d3e84e2519df8f27f4166bd506cc8be /tmp/f10-out-verify           # reproducible
zcode_docs/tools/ZSB-F10/gate-test.sh                                   # both PASS
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows,
Codex/PM/Dependabot branches, another task directory, or Codex
HOME/config/auth/token. No architecture, ownership, schema, migration,
contract, readiness, product-completion, security, compliance, legal,
coverage or priority conclusions. No labels changed, no PR opened/merged,
nothing pushed.
