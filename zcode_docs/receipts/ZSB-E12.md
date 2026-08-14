# ZSB-E12 receipt — TypeScript named-type dependency graph

- **Issue:** wcyws/xui #449 (ZSB-E12) — TypeScript named-type dependency graph
- **Task ID:** `ZSB-E12`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh` except read-only fetch of this issue)
- **Branch:** `zcode/ZSB-E12-ts-named-type-dependency-graph`
- **Worktree:** `/work/zcode-wt/E12`
- **Mailbox base (worktree HEAD at start):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

A compiler-resolved dependency graph between XUI web **local named-type
declarations** (interfaces, type aliases, classes, enums) and **exported
function signatures** under `web/src`. Pure navigation facts — edges carry a
role (field, parameter, result, extends, implements, union, intersection,
generic argument, alias target) and are resolved by **TypeChecker symbol
identity** (`getSymbolAtLocation` → `getAliasedSymbol` → canonical declaration
symbol matched by object identity), never name/text matching. External types,
unresolved references and dynamic facts are separated, never guessed. No DTO,
architecture, ownership or contract conclusions are drawn.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| frozen compiler | `typescript` `5.6.3` (pin in `web/package-lock.json` at the source base; tool `package.json` pins the same) |
| tsconfig used | `web/tsconfig.app.json` (include `src`) |
| input files | `30` = `25` `web/src` `.ts/.tsx` + `3` tsconfig json + `package.json` + `package-lock.json` |
| input_sha256 | `c29d86c6fd16f1fe897e6a72a7382b5aa072c59f71a7343d02514774c8c2a780` |

`input_sha256` is the sha256 over the concatenation of
`webrel\n<file-sha256>\n` for all 30 inputs (sorted). It was recomputed
independently with shell `git ls-tree`/`git show` + `sha256sum` over the
read-only checkout `/work/zcode-wt/src-E` and matches the artifact exactly
(`30` files listed, payload sha `c29d86c6…`).

## Tool

`zcode_docs/tools/ZSB-E12/` — `analyze.mjs` (ESM Node analyzer),
`package.json` (pins `typescript` `5.6.3`; nothing is installed inside the
repo), `README.md`, `run.sh`, `gate-test.sh`. The compiler and all web deps
are installed by `run.sh` via `npm ci` against the frozen
`web/package-lock.json` into an EXTERNAL temp dir (`/tmp/e12-deps`,
`ZSB_E12_DEPS_DIR` overridable); `run.sh` triple-checks tool pin == frozen
lock == installed version. The analyzer points the Program at a transient
`web/node_modules` symlink inside its throwaway checkout only (after the
gate). Nothing is ever written into the repo or the read-only source
checkout.

```
./run.sh <source-checkout> <source-commit> <out-dir>   # writes <out-dir>/type_graph.json
./gate-test.sh                                          # gate rejection proofs
```

`run.sh` analyzes a throwaway clean clone at the declared commit
(`git clone --shared --no-checkout` + `git checkout --detach`, both in
`/tmp`); the read-only source checkout `/work/zcode-wt/src-E` is only READ
(`git show`, clone objects via alternates). The analyzer's own gate
independently verifies that clone (HEAD == commit, clean porcelain).

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E12/analyze.mjs` | `59aa3f1e0dd1d2c48b326f0dfc7e73ccb59f05b9763821a9e08a996a103f6df8` |
| `tools/ZSB-E12/package.json` | `e93b8ea5f0b085c70aa438878786d1d70d054358ca583fe62fc576b701b8916d` |
| `tools/ZSB-E12/README.md` | `8d9bea17e904acf7c6389f06321f5055b4264d1e4d61026a8b787e5a7cf7dcbb` |
| `tools/ZSB-E12/run.sh` | `87370b9b1f8f1fa73224922af386a4a145b2cb268ca221dd7852bb50620cf8e4` |
| `tools/ZSB-E12/gate-test.sh` | `4dcb7a99c1b270834395e3ae03fb17afda692eecd64585c7293782456314c278` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E12/type_graph.json` | 47763 | `2ae11170ddc752877e57004994a6bed2eb66705662a62fd3e08d936a4b69718f` |

JSON shape: `meta` (task id, source base commit, typescript version,
tsconfig used, resolution/node/role models, exclusions, input counts +
`input_sha256` + per-file hashes, program file count, reconciliation counts,
syntax facts) + `declarations[]` (sorted by `<web-rel>::<name>`; kind
`interface|type_alias|class|enum|function`, file, line, column, exported,
default_export, out_edges, in_edges) + `edges[]` (sorted by
`from_key, to_key, role`; `occurrences[]` `{file,line,column}` sorted) +
separate `external_references[]` (module label, name, role, site),
`unresolved_references[]`, `dynamic_facts[]`,
`unclassified_type_references[]`, `diagnostics[]` (raw). All paths
`web/`-relative; all arrays stably sorted; all object keys recursively
sorted; no timestamps, no absolute/host paths.

## Count reconciliation (issue contract)

| count | value |
|---|---|
| declaration nodes | `60` (function `29`, interface `22`, type_alias `8`, class `1`, enum `0`) |
| edges | `62` (edge occurrences `75`) |
| forward_total | `62` |
| reverse_total | `62` |
| reconciled | `true` (asserted in-tool; re-derived independently from the JSON alone) |
| edges_by_role | field `20`, parameter `18`, generic_argument `14`, result `5`, union `3`, extends `1`, implements `1`, intersection `0`, alias_target `0` |
| external_references | `21` (`@types/react` `5`, `typescript:lib` `16`) |
| unresolved_references | `0` |
| dynamic_facts | `1` (type-position `import('./errors').ApiError`, `src/api/ApiClient.ts:57:66`) |
| unclassified_type_references | `0` |
| diagnostics (raw) | `0` |
| program web/src files | `25` == frozen input src set (asserted both directions in-tool) |

Independent re-derivation from the committed JSON (node script, no tool
reuse): edges `62`, occurrences `75`, forward `62` = reverse `62`, edge
endpoints outside the node set `0`, per-declaration out/in sums `62`/`62`,
external `21`, unresolved `0` — all match `meta.counts`.

The frozen compiler builds the Program with **0 diagnostics** (syntactic +
semantic + global + options + config parse; the Program host pins the
current directory to `web/` so `types: ["vite/client"]` resolves exactly as
`tsc -b` does). Unresolved `0` and zero endpoints outside the node set mean
every local edge resolves to a canonical declaration by symbol identity.

## Symbol-identity resolution proof

Edges were built by matching each reference's canonical symbol
(`getSymbolAtLocation` → `getAliasedSymbol` chain) against the enumerated
declaration symbols by **object identity** in a single Program — no name or
text matching anywhere (barrel re-exports resolve through the alias chain to
the original declaration in `src/api/types.ts` / `src/api/errors.ts` /
`src/api/ApiClient.ts`). Spot-checks against the frozen source (file:line
shown verbatim):

- `src/api/types.ts::NodeDetail` → `NodeSummary` [extends] —
  `web/src/api/types.ts:91` `export interface NodeDetail extends NodeSummary {`
- `src/api/mockApiClient.ts::MockApiClient` → `ApiClient` [implements] —
  `web/src/api/mockApiClient.ts:136` `class MockApiClient implements ApiClient {`
- `src/api/errors.ts::err` → `Result` [result] —
  `web/src/api/errors.ts:53` `): Result<never> => ({`
- `src/hooks/useAsync.ts::useAsync` → `AsyncState` [result] —
  `web/src/hooks/useAsync.ts:28` `): AsyncState<T> {`
- `src/api/ApiClient.ts::ApiClient` → `TaskObserver` [parameter] —
  `web/src/api/ApiClient.ts:49` `watchTask(id: string, observer: TaskObserver): () => void;`
- `src/api/ApiClient.ts::isErr` → `ApiError` [field] —
  `web/src/api/ApiClient.ts:57` `export const isErr = <T>(r: Result<T>): r is { ok: false; error: import('./errors').ApiError } =>`
  (the type-position `import()` is also recorded as a dynamic fact, not guessed)

Two representative **barrel-import** edges source-checked (the target type
reaches the consumer file through `web/src/api/index.ts`, which re-exports
`Task` at line 24 from `./types` and `ApiError` at line 11 from `./errors`):

- `src/components/TaskCard.tsx::TaskCardProps` → `src/api/types.ts::Task`
  [field] — import `web/src/components/TaskCard.tsx:6`
  `import type { Task, TaskState } from '../api';`, edge occurrence
  `web/src/components/TaskCard.tsx:27:9` `task: Task;`
- `src/hooks/useWatchTask.ts::WatchTaskState` → `src/api/types.ts::Task`
  [union] — import `web/src/hooks/useWatchTask.ts:8`
  `import type { ApiError, Task } from '../api';`, edge occurrence
  `web/src/hooks/useWatchTask.ts:13:9` `task: Task | null;`

External/unresolved/dynamic split: `external_references` carries the 21
non-local named refs (`Promise` ×14 result + `Pick` parameter + `Map` field
from `typescript:lib`; `ReactNode` field ×4 + `DependencyList` parameter from
`@types/react`); `unresolved_references` is empty; `dynamic_facts` records
the single type-position `import()`; `unclassified_type_references` is empty
(no reference sits in a position without a contract role; type-parameter
references — 10 — are counted in `meta.syntax_facts` and excluded by the node
model). Function/method bodies, non-exported functions and
`web/vite.config.ts` (tsconfig.node scope) are out of scope by the frozen
node model.

## Determinism / byte-identical proof

Two fresh runs (each with its own throwaway clone and fresh out-dir), plus a
third run invoked from a different working directory:

| run | out-dir | output sha-256 |
|---|---|---|
| A | `/tmp/e12-out-a` | `2ae11170ddc752877e57004994a6bed2eb66705662a62fd3e08d936a4b69718f` |
| B | `/tmp/e12-out-b` | `2ae11170ddc752877e57004994a6bed2eb66705662a62fd3e08d936a4b69718f` |
| C (cwd `/tmp`) | `/tmp/e12-out-c` | `2ae11170ddc752877e57004994a6bed2eb66705662a62fd3e08d936a4b69718f` |

`cmp` A vs B → **identical**; `cmp` A vs C → **identical**. All sorting is
explicit (declarations by key; edges by from/to/role; occurrences, externals,
unresolved, dynamic, diagnostics by fixed field orders) and every object key
is recursively sorted, so no map-insertion or host ordering can leak.

## Provenance gate + mismatch-rejection proof

`analyze.mjs -source <checkout> -source-commit <sha>` verifies, before any
analysis or artifact: (1) `-source` inside a git work tree; (2)
`git rev-parse HEAD` == declared commit (resolved to full sha in the same
object database); (3) `git status --porcelain` empty. It also verifies the
loaded compiler version equals the frozen lock pin. On any failure it exits
`1` and writes **no** artifact. `./gate-test.sh` proved:

| case | checkout | result |
|---|---|---|
| wrong HEAD | clone at `fd5eacae…` declared `772d0bb…` | exit 1, `HEAD … != declared …`, **no artifact** |
| dirty tree | clone at `772d0bb…` + appended marker line | exit 1, `working tree not clean`, **no artifact** |

The committed artifact was produced on a clean checkout whose HEAD exactly
equals the source base `772d0bb…`; the read-only checkout
`/work/zcode-wt/src-E` and the mailbox worktree `/work/zcode-wt/E12` were
never written to during analysis.

## Stop condition honored

The frozen compiler built the Program cleanly (0 diagnostics; program
`web/src` file set == the 25-file frozen input set, asserted both
directions). Local symbol identity is complete: 0 unresolved references, 0
edge endpoints outside the enumerated node set, 0 key/symbol collisions, and
forward/reverse reconciliation holds (62 = 62). No DTO contracts inferred;
nothing guessed (unclassified bucket empty). Had any of these failed, the
tool would have exited 1 and written no artifact.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E12/analyze.mjs
zcode_docs/tools/ZSB-E12/package.json
zcode_docs/tools/ZSB-E12/README.md
zcode_docs/tools/ZSB-E12/run.sh
zcode_docs/tools/ZSB-E12/gate-test.sh
zcode_docs/artifacts/ZSB-E12/type_graph.json
zcode_docs/receipts/ZSB-E12.md
```

`git diff --name-only fd5eacae..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E12/**`, `zcode_docs/receipts/ZSB-E12.md`).
No `main`, `docs/**`, `.github/**`, product code (`cmd/**`, `internal/**`,
`web/**`, `go.mod`, `go.sum`), migrations, other `ZSB-*` directories, or the
source checkout touched; no product dependencies added.

## Verification commands (re-runnable)

```
node -e "require('./zcode_docs/artifacts/ZSB-E12/type_graph.json')"   # parses
jq -e . zcode_docs/artifacts/ZSB-E12/type_graph.json                  # parses
git diff --check                                                      # clean
git diff --name-only fd5eacae..HEAD                                   # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E12/type_graph.json                # 2ae11170…
zcode_docs/tools/ZSB-E12/run.sh /work/zcode-wt/src-E \
  772d0bb93401e62d52b9eaa272c89b810f413de6 /tmp/e12-out-verify         # reproducible
zcode_docs/tools/ZSB-E12/gate-test.sh                                 # both PASS
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows,
Codex/PM/Dependabot branches, another task directory, or Codex
HOME/config/auth/token. No architecture, ownership, schema, migration,
contract, readiness, product-completion, security, compliance, legal,
coverage or priority conclusions. No labels changed, no PR opened/merged.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
