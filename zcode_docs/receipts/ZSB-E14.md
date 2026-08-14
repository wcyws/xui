# ZSB-E14 receipt — React hook and dependency-array inventory

- **Issue:** <https://github.com/wcyws/xui/issues/451> (Task ID `ZSB-E14`)
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh` writes)
- **Branch:** `zcode/ZSB-E14-react-hook-dependency-array-inventory`
- **Worktree:** `/work/zcode-wt/E14`
- **Mailbox base (worktree HEAD / PR target):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

A focused, symbol-resolved offline map of React hook call sites under
`web/src` for UI behavior navigation: hook kind (React built-in / local
custom / external package), resolved hook identity, enclosing declaration,
assigned binding, and literal dependency-array facts. Pure inventory facts —
no dependency-completeness, rendering, performance, architecture, ownership,
schema or contract inference. Every hook call is resolved by **TypeChecker
symbol identity** (`getSymbolAtLocation` → `getAliasedSymbol` → canonical
declaration), never name matching; the `/^use[A-Z0-9]/` callee check is only
the mechanical candidate filter.

## Frozen inputs (at `772d0bb`)

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| `web/src` `.ts` / `.tsx` files | 11 / 14 (25) |
| `web/tsconfig*.json` / package files | 3 / 2 → **30 inputs total** |
| aggregate `input_sha256` (sorted `webRel\n<file-sha256>\n`) | `c29d86c6fd16f1fe897e6a72a7382b5aa072c59f71a7343d02514774c8c2a780` |
| typescript (frozen `web/package-lock.json`) | `5.6.3` (`@types/react` 18.3.31, react 18.3.1) |
| tsconfig used for the Program | `web/tsconfig.app.json` |

`input_sha256` was independently recomputed with shell
(`git ls-tree`/`git show` | `sha256sum`) and matches the artifact's
`meta.input_sha256` exactly; per-file hashes are in
`hook_inventory.json → meta.input_files`.

## Tool

`zcode_docs/tools/ZSB-E14/` — `analyze.js` (provenance-gated analyzer),
`run.sh` (external frozen-deps install + two-run byte-identical proof),
`analyze-gate-test.sh` (gate mismatch-rejection proof), `package.json`
(pins `typescript` `5.6.3`; the analyzer hard-verifies the loaded version),
`README.md`. All deps live OUTSIDE the repo: `npm ci` of the frozen
`web/package-lock.json` into `/tmp/e14-deps` (`ZSB_E14_DEPS_DIR`); the
Program gets a transient `web/node_modules` symlink inside the throwaway
analyzed clone only. Analysis runs on fresh throwaway clones
(`git clone --shared --no-checkout` + `checkout --detach <commit>`) so the
read-only frozen checkout `/work/zcode-wt/src-E` is never written to or
analyzed (verified still clean at `772d0bb…` after all runs).

```
./run.sh /work/zcode-wt/src-E 772d0bb93401e62d52b9eaa272c89b810f413de6 \
         ../../artifacts/ZSB-E14
./analyze-gate-test.sh /work/zcode-wt/src-E 772d0bb93401e62d52b9eaa272c89b810f413de6
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E14/analyze.js` | `ed6a97804a4af6b67b0272c0657da358d8fafd001bd5e2fb556f23c4c86fc54d` |
| `tools/ZSB-E14/run.sh` | `587d586058e9d58d3307df20a8ac40430161dff4471511e2ad73e0b76e213d8b` |
| `tools/ZSB-E14/analyze-gate-test.sh` | `0898e6b931652c216a82fcdd0cccc20166deddb2274352ae9eb00230826d557f` |
| `tools/ZSB-E14/package.json` | `a7ee1cca696b10d4b7bb336e64599567e8cd30ac01b59b1b93620356e50975e5` |
| `tools/ZSB-E14/README.md` | `0a23903c0281cc27c496af040e79f681687e8aa6aba19c096089cafdc5ce3698` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E14/hook_inventory.json` | 30020 | `bf2d2a4c4c2e16f085564938d96dfb013bd12bc42fce9bcfe2a772b6ff1ca6b4` |
| `artifacts/ZSB-E14/hook_calls.tsv` | 4306 (25 rows + header; no trailing whitespace) | `c2e91376dacdcc0f05a7a2c67e2e40006f2dde412e2d0e3428916b59587f54f9` |

JSON shape: `meta` (task_id, source_base_commit, typescript_version,
tsconfig_used, candidate_rule, resolution_model, react_builtin_hook_list,
deps_rule, input_counts, input_sha256, input_files, counts) plus sorted
`hook_calls[]` (module/line/column of the callee, call_name, hook_kind,
resolved identity, argument counts/kinds, enclosing, binding, deps),
`local_hook_definitions[]` (with call_count), `external_package_use_calls[]`,
`unresolved_use_calls[]`, `diagnostics[]`. Paths are `web/`-relative; JSON is
serialized with sorted object keys, indent 2, trailing newline; no timestamps
or host paths (verified: no `/tmp`, `/work`, `/home`, `node_modules/`
substring anywhere in the artifact).

## Count reconciliation (artifact `meta.counts`)

- **use\* call sites: 25** = react_builtin **6** + local_custom **18** +
  external_package **1** (useParams) + unresolved **0**.
- react_builtin by name: `useState` 2, `useEffect` 2, `useMemo` 1,
  `useContext` 1 (`useReducer`/`useLayoutEffect`/`useCallback`/`useRef`: 0 —
  not called in the frozen tree).
- local by name: `useApiClient` 6, `useAsync` 5, `useTasks` 2,
  `useWatchTask` 1, `useDashboardSummary` 1, `useNodes` 1, `useNode` 1,
  `useXrayConfig` 1.
- local hook **definitions** under `web/src`: **8**; all 18 local calls map
  to a definition by canonical key (`local_calls_mapped_to_definitions` = 18).
- dependency-array facts: `array_literal` **7**, `dynamic` **1**,
  `not_present` **16** (over the 24 react_builtin+local calls); elements
  **5**, all `identifier` and all resolved (spread/other: 0).
- TypeScript diagnostics: **0** (raw record, empty).

Independent checker-aware scan (separate parser-only script,
`ts.createSourceFile` per file, own visitor, no Program/TypeChecker, reading
blobs from the git object store): **25 call sites, per-site (file, name,
line) mismatches vs the artifact: 0**.

## Object-identity resolution proof (samples source-checked)

- **Aliased/barrel import:** `web/src/hooks/useApiData.ts:6` and
  `web/src/hooks/useWatchTask.ts:7` import `{ useApiClient } from '../api'`
  (barrel `src/api/index.ts` re-exports it from `./context`). All 6
  `useApiClient()` call sites (e.g. `useApiData.ts:17`, `useWatchTask.ts:17`)
  resolve through the alias chain to the **same canonical declaration**
  `src/api/context.tsx::useApiClient` (defined at line 29) — never the barrel.
- **State site:** `web/src/hooks/useWatchTask.ts:18`
  `const [state, setState] = useState<WatchTaskState>({ … })` — react_builtin,
  binding `array_pattern [state, setState]` (const), deps `not_present`.
- **Effect site (literal):** `web/src/hooks/useWatchTask.ts:24`
  `useEffect(() => { … }, [client, taskId]);` — `array_literal` with elements
  `client` → const at `useWatchTask.ts:17` and `taskId` → parameter at
  `useWatchTask.ts:16`.
- **Effect site (dynamic):** `web/src/hooks/useAsync.ts:36`
  `useEffect(() => { … }, deps);` — recorded `dynamic`
  (`Identifier: deps`, the hook's forwarded `DependencyList` parameter); no
  completeness judgment made.
- **Memo site:** `web/src/api/context.tsx:25`
  `const value = useMemo(() => client, [client]);` — element `client`
  resolves to the destructured binding element at `context.tsx:24`
  (`{ children, client = mockApiClient }: ApiProviderProps`).
- **Local hook with generic + literal deps:** `web/src/hooks/useApiData.ts:28`
  `useAsync<NodeDetail | null>(…, [id])` — resolves to
  `src/hooks/useAsync.ts::useAsync` (line 24); element `id` → parameter at
  `useApiData.ts:26`.
- **External use\* fact:** `web/src/pages/XrayPage.tsx:21`
  `useParams<{ nodeId: string }>()` resolves by identity to package
  `react-router` (re-exported by `react-router-dom`) — kept in the separate
  `external_package_use_calls` bucket, neither React built-in nor local.

## Provenance gate + mismatch-rejection proof

`analyze.js -source <checkout> -source-commit <sha>` verifies BEFORE any
analysis or artifact write: (1) inside a git work tree; (2)
`git rev-parse HEAD` == declared commit (exact); (3)
`git status --porcelain` empty. On failure: exit 1, **no artifact**.
`analyze-gate-test.sh` results (all exit 1, nothing written):

| case | detail | result |
|---|---|---|
| wrong HEAD | checkout at `7eb22808…` (parent) vs declared `772d0bb…` | `HEAD … != declared …` — PASS |
| dirty tree | `// DIRTY_MARKER` appended to `web/src/main.tsx` | `working tree not clean` — PASS |
| not a work tree | plain `/tmp` dir | `not a git work tree` — PASS |

The committed artifact was produced on throwaway clones whose HEAD equals the
source base exactly; `/work/zcode-wt/src-E` was verified clean at
`772d0bb…` before generation and re-verified untouched after all runs.

## Determinism / byte-identical proof

Two independent fresh clones of `772d0bb`, each analyzed with the external
frozen `typescript@5.6.3` install:

| run | json sha-256 | tsv sha-256 |
|---|---|---|
| 1 | `bf2d2a4c4c2e16f085564938d96dfb013bd12bc42fce9bcfe2a772b6ff1ca6b4` | `c2e91376dacdcc0f05a7a2c67e2e40006f2dde412e2d0e3428916b59587f54f9` |
| 2 | `bf2d2a4c4c2e16f085564938d96dfb013bd12bc42fce9bcfe2a772b6ff1ca6b4` | `c2e91376dacdcc0f05a7a2c67e2e40006f2dde412e2d0e3428916b59587f54f9` |

`cmp` on both files → **byte-identical**; artifact committed from run 1.

## Stop condition honored

Program built from the frozen tsconfig with the frozen compiler:
**0 blocking diagnostics**; every `use*` candidate resolved by symbol
identity (`unresolved_use_calls` = 0). Had any candidate failed to resolve or
any error diagnostic appeared, the tool exits 1 and writes no artifact (no
name-based guessing, no degradation, no scope expansion). No dependency
completeness, rendering or performance judgment is encoded anywhere in the
tool or artifact.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E14/analyze.js
zcode_docs/tools/ZSB-E14/run.sh
zcode_docs/tools/ZSB-E14/analyze-gate-test.sh
zcode_docs/tools/ZSB-E14/package.json
zcode_docs/tools/ZSB-E14/README.md
zcode_docs/artifacts/ZSB-E14/hook_inventory.json
zcode_docs/artifacts/ZSB-E14/hook_calls.tsv
zcode_docs/receipts/ZSB-E14.md
```

`git diff --name-only fd5eacae…HEAD` ⊆ allowlist
(`zcode_docs/tools/ZSB-E14/**`, `zcode_docs/artifacts/ZSB-E14/**`,
`zcode_docs/receipts/ZSB-E14.md`); `git diff --check` clean. No `main`,
`docs/**`, `cmd/**`, `internal/**`, `web/**`, root `go.mod`/`go.sum`,
`.github/**`, other `ZSB-*` directory, Codex/PM/Dependabot branch or the
source checkout touched. Worker committed and pushed the branch; no PR
opened, no labels changed (delivery head recorded by the Batch Controller).

## Verification commands (re-runnable)

```
node -e "require('./zcode_docs/artifacts/ZSB-E14/hook_inventory.json')"   # parses
git diff --check                                                          # clean
git diff --name-only fd5eacae..HEAD                                       # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E14/hook_inventory.json                # bf2d2a4c…
./zcode_docs/tools/ZSB-E14/run.sh /work/zcode-wt/src-E \
   772d0bb93401e62d52b9eaa272c89b810f413de6 /tmp/e14-verify                # MATCH
./zcode_docs/tools/ZSB-E14/analyze-gate-test.sh \
   /work/zcode-wt/src-E 772d0bb93401e62d52b9eaa272c89b810f413de6          # 3x PASS
```

blocker: none · remains: none
