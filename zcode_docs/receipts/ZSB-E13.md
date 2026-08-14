# ZSB-E13 receipt — React component JSX consumer graph

- **Issue:** wcyws/xui #450 (ZSB-E13) — React component JSX consumer graph
- **Task ID:** `ZSB-E13`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh` writes)
- **Branch:** `zcode/ZSB-E13-react-component-jsx-consumer-graph`
- **Worktree:** `/work/zcode-wt/E13`
- **Mailbox base (worktree HEAD):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

Map local React component declarations to JSX usage sites using TypeScript
**symbol identity** (`getSymbolAtLocation` → `getAliasedSymbol` chain →
canonical declaration) — never text/name matching. Tag symbols are resolved
through imports **and barrel re-exports** (`components/index.ts`,
`pages/index.ts`) to canonical declarations; intrinsic, external and
unresolved/dynamic tags are separated, never guessed. Pure navigation facts —
no component-architecture inference.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| inputs | git-tracked `web/src/**.ts/.tsx` (25: 11 `.ts` + 14 `.tsx`), `web/tsconfig{,.app,.node}.json`, `web/package.json`, `web/package-lock.json` — 30 files total |
| input_sha256 (aggregate) | `c29d86c6fd16f1fe897e6a72a7382b5aa072c59f71a7343d02514774c8c2a780` |
| frozen typescript | `5.6.3` (pinned by `web/package-lock.json`; installed externally via `npm ci`) |

`input_sha256` is the sha256 over sorted `webRel\n<file-sha256>\n` records read
from the git object store (`git show <commit>:<path>`). It was **independently
recomputed with shell `git show` + `sha256sum` + python hashlib** and matches
the artifact's `meta.input_sha256` exactly (all 30 per-file records).

## Tool

`zcode_docs/tools/ZSB-E13/` — `analyze.js` (CommonJS Node analyzer),
`package.json` (pins `typescript` 5.6.3; deps are NOT installed into the repo),
`run.sh`, `analyze-mismatch-test.sh`, `README.md`. The TS `Program` is built
from the source's frozen `web/tsconfig.app.json` (`include: src`,
`jsx: react-jsx`); the compiler and all `web` deps live in an **external**
`/tmp/e13-deps` (`npm ci` on the frozen lock); a transient `node_modules`
symlink is placed only inside the throwaway clone, after the gate.

```
./run.sh <source-checkout> <source-commit> <out-dir>   # single run
./run.sh proof <source> 772d0bb9…                      # two-run byte-identical proof + artifact
./analyze-mismatch-test.sh <source>                    # gate rejection proof
```

Rework (review fix on this branch): tool and artifact paths are derived from
the script's own location (`BASH_SOURCE`), so both scripts run from any
checkout of this repository at any HEAD; the proof mode takes an explicit
`<source> <commit> [<artifact-out>]` instead of asserting the hosting
worktree's HEAD equals the historical mailbox base; the nonexistent
`./run.sh install` doc line was removed. The analyzer, artifact schema and
the frozen source gate are unchanged.

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E13/analyze.js` | `a2c129bf255ed9c645fc6cddc3924335dcb0fd52230a076f78cea9d7571cf1b9` |
| `tools/ZSB-E13/package.json` | `e34805755eb99d96162202600ccd2f9828223e0fb9e6d60258caabfb115df8d3` |
| `tools/ZSB-E13/run.sh` | `a498377acea1779657647155424af23ee68e74cb81167f993fd6465505fb3856` |
| `tools/ZSB-E13/analyze-mismatch-test.sh` | `4982c860165a2b8ffd0ad6bd847b15c215207e57c22e8f855e15f6730a5bc7b0` |
| `tools/ZSB-E13/README.md` | `0a88d273643eb6e07243112e5ed9c335792d29d7d40be19c4cc2144183a84218` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E13/jsx-consumer-graph.json` | 124882 | `1783fd83f7cae0d6f8424cb64bbfaf255558d403e0449689c23b9c78d5fd8396` |

JSON shape: `meta` (task id, source base commit, typescript 5.6.3, tsconfig,
jsx option, input counts + per-file hashes + aggregate sha256, summary counts,
resolution/component/tag-classification models, exclusions) + `components[]`
(sorted by `component_key` = `<web-rel>::<name>`, each with
module/name/kind/exported/line/column/`returns_jsx`/`used_as_jsx_tag`/
`jsx_tag_use_count`/sorted `consumers[]`) + separate `local_sites[]` (full
checker alias chain per edge), `intrinsic_sites[]`, `external_sites[]`,
`unresolved_sites[]`, `dynamic_sites[]`, `diagnostics[]`. All paths
`web/`-relative; external declarations labeled by package; no timestamps, host
paths or environment-derived ordering; explicit sorting everywhere.

## Count reconciliation

| count | value |
|---|---|
| tsx files in program | 14 (all 25 `web/src` ts+tsx inputs present; program set == input set, verified) |
| component declarations | 19 (17 exported + 2 file-local `PhaseRow`, `StatCard`; all 19 return JSX; 18 used as JSX tags) |
| components without JSX consumers | 1 (`src/components/Errors.tsx::ErrorList` — exported, returns JSX, never used as a tag; recorded as fact) |
| JSX element sites | **217** = intrinsic 154 + local 53 + external 10 + unresolved 0 + dynamic 0 |
| distinct intrinsic tags | 28 (`div`, `span`, `table`, `time`, …) |
| distinct external tags | 6 (`Link`, `NavLink`, `Outlet`, `RouterProvider`, `StrictMode`, `ApiClientContext.Provider`) |
| local binding kinds | direct_import 4, reexport_import (barrel) 41, same_file 8 (Σ=53 = consumer edges) |
| JSX fragments (no tag, not sites) | 1 |
| diagnostics | 0 (clean Program: 0 syntactic/semantic/global errors in `web/src`) |

## Object-identity resolution proof

Every tag was resolved by checker identity. The full alias chain is recorded
per local edge; representative edges independently source-checked (file:line
verbatim):

- **barrel edge** `DashboardPage → PageHeader`: site
  `src/pages/DashboardPage.tsx:26` `<PageHeader` (imported line 9
  `from '../components'` → barrel `src/components/index.ts:9`
  `export { EmptyState, PageHeader, Pill, Spinner } from './Common'` →)
  canonical declaration `src/components/Common.tsx:18`
  `export function PageHeader({`; `binding=reexport_import`,
  `import_resolved_module=src/components/index.ts`.
- **direct edge** `main → App`: site `src/main.tsx:13` `<App />` → canonical
  `src/App.tsx:32` `export function App() {`; `binding=direct_import`
  (`'./App'`). Direct edge `App → AppShell`: `src/App.tsx:13` →
  `src/AppShell.tsx:26`, `binding=direct_import` (`'./AppShell'`).
- **same-file edge** `DashboardPage → StatCard`: site
  `src/pages/DashboardPage.tsx:37` `<StatCard label="Nodes online" …>` inside
  component `DashboardPage`; declaration `src/pages/DashboardPage.tsx:11`
  (file-local, not exported); `binding=same_file`.
- **file-local component edge** `TaskPhases → PhaseRow`: site
  `src/components/TaskPhases.tsx:52` `<PhaseRow key={phase.id} …>` inside
  `TaskPhases`; declaration line 16.
- **external member tag** `ApiProvider → ApiClientContext.Provider`: site
  `src/api/context.tsx:26` — property symbol resolves to `@types/react`
  (recorded external, not guessed as local).

Beyond samples, an **independent full check** re-read the source at every one
of the 217 recorded site positions and confirmed the recorded `<Tag` occurs at
exactly that file:line (53 local + 154 intrinsic + 10 external — all OK), and
a grep tally of capitalized tags per file matches the artifact once the 10
external tags and two non-JSX text false-positives (`createContext<ApiClient |
null>` generic argument; `<ApiProvider>` inside a doc comment) are excluded.

## Provenance gate + mismatch-rejection proof

The gate verifies (1) `-source` is inside a git work tree; (2) HEAD equals
`-source-commit` exactly; (3) `git status --porcelain` empty — all **before**
any analysis; on failure exit 1 and **no artifact**. Verified
(`analyze-mismatch-test.sh`):

| case | setup | result |
|---|---|---|
| wrong HEAD | clone at mailbox base `fd5eaca…`, declared `772d0bb…` | exit 1, `HEAD mismatch`, no artifact |
| dirty tree | clone at `772d0bb…` + appended line in `web/src/main.tsx` | exit 1, `working tree not clean`, no artifact |
| not a git dir | `-source /tmp/e13-notgit` | exit 1, no artifact |

The committed artifact was produced on fresh clean clones whose HEAD equals
the source base; the read-only checkout `/work/zcode-wt/src-E` was never
written to (it was only cloned from, read-only).

## Determinism / byte-identical proof

Two independent fresh clones of `772d0bb9…`, each analyzed into a fresh
out-dir:

| run | clone | output sha-256 |
|---|---|---|
| A | `/tmp/e13-runA` (HEAD `772d0bb…`) | `1783fd83f7cae0d6f8424cb64bbfaf255558d403e0449689c23b9c78d5fd8396` |
| B | `/tmp/e13-runB` (HEAD `772d0bb…`) | `1783fd83f7cae0d6f8424cb64bbfaf255558d403e0449689c23b9c78d5fd8396` |

`cmp` → **byte-identical**; an earlier independent smoke run on a third clone
produced the same sha256. No timestamps/host paths/env ordering; all arrays
explicitly sorted.

## Stop condition honored

The Program built with **0 diagnostics** (no syntactic, semantic or global
errors) and its `web/src` file set equals the 25-file frozen input set exactly
— no resolution errors blocking exact local symbol matching, so no blocker was
recorded. The analyzer would exit 1 with a BLOCKER message and write nothing
on TS2307/TS2306/“Cannot find module” in `web/src` or on any input-file
mismatch. No component-architecture conclusions are drawn; components and
consumer edges are recorded as facts.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E13/analyze.js
zcode_docs/tools/ZSB-E13/package.json
zcode_docs/tools/ZSB-E13/run.sh
zcode_docs/tools/ZSB-E13/analyze-mismatch-test.sh
zcode_docs/tools/ZSB-E13/README.md
zcode_docs/artifacts/ZSB-E13/jsx-consumer-graph.json
zcode_docs/receipts/ZSB-E13.md
```

`git diff --name-only fd5eacae…HEAD` ⊆ allowlist; `git diff --check` clean;
artifact parses (`node`/`jq -e .`). No `main`, `docs/**`, `cmd/**`,
`internal/**`, `web/**`, root `go.mod`/`go.sum`, `.github/**`, other `ZSB-*`
directories or Codex/PM/Dependabot branches touched; no product dependencies
added (analyzer deps live under `zcode_docs/tools/ZSB-E13/` + external
`/tmp/e13-deps` from the frozen lock).

## Verification commands (re-runnable from any checkout of this branch)

```
node -e "require('./zcode_docs/artifacts/ZSB-E13/jsx-consumer-graph.json')"  # parses
git diff --check                                                          # clean
git diff --name-only fd5eacae..HEAD                                       # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E13/jsx-consumer-graph.json            # 1783fd83…
zcode_docs/tools/ZSB-E13/run.sh proof <source-containing-772d0bb> 772d0bb93401e62d52b9eaa272c89b810f413de6  # two-run proof (rewrites identical artifact)
zcode_docs/tools/ZSB-E13/analyze-mismatch-test.sh <source-containing-772d0bb-and-fd5eaca>                  # gate rejections
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches or another task directory. No architecture, ownership, schema,
migration, contract, readiness, product-completion, security, compliance,
legal, coverage or priority conclusions. No labels changed, no PR
opened/merged, no `gh` writes.
