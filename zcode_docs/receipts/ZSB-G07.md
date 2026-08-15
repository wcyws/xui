# ZSB-G07 receipt — Web navigation bundle (join)

- **Issue:** wcyws/xui #509 (ZSB-G07) — Web navigation bundle
- **Task ID:** `ZSB-G07`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push)
- **Branch:** `wt/zcode/ZSB-G07-web-navigation-bundle`
- **Worktree:** `/work/zcode-wt/G07`
- **Mailbox base (worktree start / PR target):** `ca797b86661a501ec52a2206d69280186d3ec42c`
- **Declared read-only source base (frozen Issue contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-B21, ZSB-B22, ZSB-B23, ZSB-C03, ZSB-E12,
  ZSB-E13, ZSB-E14, ZSB-E15, ZSB-E16 artifacts (all present and
  hash-frozen at the mailbox base; ZSB-F10/F11/F12 NOT consumed; nothing
  else consumed)

## Value

One offline Web navigation bundle keyed by normalized module identity: 26
module dossiers carrying B21 module facts, B22 import/external/dangling/
imported-by edges, C03 external imports, joined B23+C03 exports (named,
reexport, default) with per-consumer sites, E12 type declarations with
out/in edges, E13 components and JSX sites, E14 hook definitions/calls
with exact call→definition links, E15 router/route/navigation facts, and
E16 CSS consumer facts; plus a styles.css class crossindex, external
package facts and explicit unmatched records. Pure mechanical join of
frozen producer facts (python3 stdlib only; no build, no TypeScript
compiler, no node_modules) — no ownership, contract, provider, consumer,
architecture, quality or completion conclusion is drawn.

## Frozen inputs (all at mailbox base `ca797b8`, gate-verified on disk AND at git HEAD AND at the pinned mailbox blob)

| producer | source base (producer-declared) | artifact | sha256 |
|---|---|---|---|
| ZSB-B21 | `f6f51dc66ed19dd08b32d64231741a7752e895d3` | `zcode_docs/artifacts/ZSB-B21/module_inventory.json` | `aec8cc190d16bb33187fcfa3c75727c64bcfc2f85eb952686a5870460d6f711c` |
| ZSB-B22 | 〃 | `zcode_docs/artifacts/ZSB-B22/import_graph.json` | `09d54830d5d564c30e57bb2a134a85332a1b32e122917bea775498aba6d63e4f` |
| ZSB-B23 | 〃 | `zcode_docs/artifacts/ZSB-B23/exports.json` | `24e8cf1aab04443bb13fb85c0b72c8f221e6b7b9ce2ce9c4ae77a012efe75f34` |
| ZSB-C03 | `7eb22808a8b23309b3a0672a36fb3e179f7bdccf` | `zcode_docs/artifacts/ZSB-C03/consumers.json` | `5ed52a7d5024695534df1952e9ff1634f0d141c92ef1c59d644f8146a8d675cc` |
| ZSB-E12 | `772d0bb93401e62d52b9eaa272c89b810f413de6` | `zcode_docs/artifacts/ZSB-E12/type_graph.json` | `2ae11170ddc752877e57004994a6bed2eb66705662a62fd3e08d936a4b69718f` |
| ZSB-E13 | 〃 | `zcode_docs/artifacts/ZSB-E13/jsx-consumer-graph.json` | `1783fd83f7cae0d6f8424cb64bbfaf255558d403e0449689c23b9c78d5fd8396` |
| ZSB-E14 | 〃 | `zcode_docs/artifacts/ZSB-E14/hook_inventory.json` | `bf2d2a4c4c2e16f085564938d96dfb013bd12bc42fce9bcfe2a772b6ff1ca6b4` |
| ZSB-E15 | 〃 | `zcode_docs/artifacts/ZSB-E15/routes.json` | `235d9cc55a7422c42dfdb9fc0b4d88f24bd71a53955a950bc52e7c1f9a188fda` |
| ZSB-E16 | 〃 | `zcode_docs/artifacts/ZSB-E16/css-class-crossindex.json` | `0f6fa14d587105c2636f1ee97a8cb46dbb06a30de7a831b02c63e5cc50ebd88e` |

## Base/hash compatibility (stop-condition check) — result: COMPATIBLE

- Every producer's declared `input_files` sha256 list re-hashed from the
  git object store **at the producer's own declared source base**:
  C03 (30 files), E12 (30), E13 (30), E14 (30), E15 (29), E16 (26) —
  **all match**; B21's 26 module sha256+byte counts re-hashed at
  `f6f51dc` — **all match**.
- Each aggregate `input_sha256` recomputed with the documented recipe
  (sha256 over sorted `<relpath>\n<file-sha256>\n` records, declared by
  E15 `meta.input_hash_model` and shared by C03/E12/E13/E14/E16):
  `c29d86c6…c3a780` (C03/E12/E13/E14), `56a1ff44…f3f9d5` (E15),
  `44984375…0cf941` (E16) — **all match** the declared values.
- All 26 web/src TS/TSX modules plus `web/src/styles.css` proven
  **byte-identical across every declared producer base**
  (`f6f51dc`, `7eb2280`, `772d0bb`) **and the task source base**
  `64499df` — the differently-labeled producers analyzed byte-identical
  web input, so cross-producer joins and source checks at `64499df` are
  sound. styles.css blob = `3c243d5a8beb33c0c73dff19a5d9c18474d88190`
  at all four bases.
- Scope differences are recorded, never compared: B21 inventories 26
  .ts/.tsx modules (incl. `web/vite.config.ts`); C03/E12–E15 cover the 25
  web/src modules only; E16 covers those 25 plus styles.css.

## Fixed rules (mechanical; no name-only joins)

- Module identity = repo-relative path under `web/`; the only
  normalization is prepending the exact `web/` prefix to the web-relative
  `src/…` convention declared by C03/E12/E13/E14/E15 (E15
  `meta.path_convention`). Symbol identity =
  `<normalized module>::<name>` (the shared canonical-key model of C03
  `canonical_key`, E12 `key`, E13 `component_key`, E14 `key`).
- Join gates (hard; any failure = exit 1, no output):
  - B23 named exports == C03 local exports on **(module, name, line)**;
  - B23 reexport bindings == C03 reexport records on **(module, name,
    from-specifier, type_only)** (producer kind vocabularies differ and
    are preserved side by side);
  - every C03 reexport canonical target is a C03 local export;
  - B22 resolved local bindings canonicalized through the C03 record of
    the direct (module, name) — 91 — union the B22 reexport bindings —
    46 — equals the complete C03 consumer triple set — 137 (disjoint,
    set-equal, equal to the emitted dossier consumer rows);
  - E12 exported declarations (58), E13 exported components (17) and E14
    hook definitions (8) are exact subsets of the joined C03 local
    export keys; E15 route element components (6 distinct) are an exact
    subset of the E13 component keys; C03 external import names (20) are
    an exact subset of the B22 package bindings (22);
  - every module reference of every producer inside the B21 26-module
    universe; duplicate keys inside any joinable set = hard stop.
- Records without an exact identity match go to explicit `unmatched`
  sections verbatim — never joined by name.

## Outputs

- Tool: `zcode_docs/tools/ZSB-G07/{build.py, run.sh, gate-test.sh, README.md}`
  (python3 stdlib only; task-private `mktemp -d` scratch with EXIT trap
  in every proof script; inputs read from pinned mailbox blobs, never
  from a mutable working tree)
- Artifacts (`zcode_docs/artifacts/ZSB-G07/`):
  - `web-navigation-bundle.json`
    sha256 `9eb3971d6d74797b92987c22c6a9a97db47116868dbc102d9699f0798499dde1`
  - `web-navigation-bundle.tsv`
    sha256 `917dd74f48494ff86508b70430de929056313fdc9a24d0aa39fa37862aaf8118`
  - `summary.json`
    sha256 `59e77c90683f80f507b05bb1c687e550bd1ee64a6e07203af3ceea3fec8be6a0`

## Result facts (joined from the frozen inputs)

- module dossiers: **26** (B21 universe; ts 12 / tsx 14)
- B22 edges 73 (resolved local 59 + package 13 + dangling 1); forward
  import rows 59 == reverse imported_by rows 59; binding level:
  91 canonicalized import bindings + 46 reexport bindings == 137 C03
  consumer triples == 137 emitted consumer rows
- exports: 68 local (B23 == C03, set-equal on module+name+line), 46
  reexport records (B23 bindings == C03), 1 default (`web/vite.config.ts`
  `defineConfig`, unmatched to C03 by scope, explicit)
- types (E12): 60 declarations, 62 edges, forward 62 == reverse 62,
  75 occurrences, 58 exported ⊆ joined export keys, 2 not exported
  (explicit)
- components (E13): 19 (17 exported ⊆ joined export keys; `PhaseRow`,
  `StatCard` file-local, explicit), 53 local JSX sites == 53 component
  consumer rows (multiset-equal on file/line/column), 154 intrinsic,
  10 external sites
- hooks (E14): 24 calls + 1 external-package call (`useParams` from
  react-router, explicit); 8 local definitions ⊆ joined export keys;
  18 local calls all resolve to definitions; definition `call_count`
  sums == 18
- routes (E15): 1 route table, 13 route declarations (all 13 JSX element
  components ⊆ E13 component keys, 6 distinct), 6 navigation links
  (3 literal `to`, 3 dynamic, facts explicit)
- CSS (E16): 96 rules, 73 unique classes, 97 definition occurrences,
  81 literal consumer rows == 81 matched tokens, 89 classname attributes,
  90 literal tokens (81 matched / 9 unmatched with 8 unique names,
  explicit), 17 classes without literal consumer (explicit)
- TSV navigation index: 1233 rows across 27 sections, sorted by all
  columns; every section carries producer provenance

## Minimum proof (fresh on the final tree)

- Provenance gate BEFORE output (`zcode_docs/tools/ZSB-G07/gate-test.sh`,
  throwaway clones in `mktemp -d` scratch with EXIT trap; real worktree
  untouched) — **4/4 PASS** (`ALL GATE CASES PASS`):
  1. tampered input on disk (uncommitted) → exit 1, no output;
  2. tampered input committed at HEAD → exit 1, no output;
  3. missing input file → exit 1, no output;
  4. unreachable mailbox commit → exit 1, no output.
- Determinism: `run.sh` executed three times (committed location + two
  fresh `mktemp -d` scratch dirs); all three outputs byte-identical
  (`cmp` + sha256 above). **PASS**. Plain-clone re-proof:
  `git clone --no-local` of the committed branch, `run.sh` into a fresh
  scratch dir → byte-identical to the committed artifacts. **PASS**.
- Artifact parse checks: `python3 -m json.tool` parses
  `web-navigation-bundle.json` and `summary.json`; TSV has the frozen
  7-column header and 1233+1 lines; no host paths (`/work`, `/tmp`,
  `/root`) inside any artifact. **PASS**.
- Per-producer reconciliation: every declared count re-derived from the
  shipped records (B21 counts, B22 edges/imports/reexports/local/package/
  type_only/resolved/dangling/by_form, B23 total/by_category/by_kind,
  C03 exports/consumers/external, E12 declarations/edges/occurrences/
  roles with forward==reverse==62, E13 components/sites/bindings/
  consumer multiset, E14 calls/by-name/deps, E15 routes/nav/router
  resolution, E16 selectors/tokens/attributes + its four internal
  reconciliation flags) — recorded per producer in
  `summary.json#producer_reconciliation`, all `reconciled: true`.
  **PASS**.
- Representative record source-checks at the frozen source base
  `64499df` (git blobs):
  1. route `src/App.tsx:11:3` — `path: '/'` object with JSX element
     `AppShell` declared at `src/AppShell.tsx:26`
     (`export function AppShell() {`). **PASS**
  2. component + export `web/src/App.tsx:32` — `export function App() {`
     (E13 component_key, E12 key, B23 named, C03 local all agree). **PASS**
  3. hook definition `web/src/api/context.tsx:29` —
     `export function useApiClient(): ApiClient {`; call
     `useMemo(…, [client])` at line 25. **PASS**
  4. CSS class `.app` defined `web/src/styles.css:55`, literal consumer
     `className="app"` at `web/src/AppShell.tsx:29` column 23. **PASS**
  5. import edge `web/src/api/ApiClient.ts:16` —
     `import type { Result } from './errors';` (type-only, local,
     resolved target `web/src/api/errors.ts`). **PASS**
- Path allowlist: `git diff --name-only ca797b8..HEAD` contains only
  `zcode_docs/tools/ZSB-G07/**`, `zcode_docs/artifacts/ZSB-G07/**`,
  `zcode_docs/receipts/ZSB-G07.md`. **PASS**.
- `git diff --check` clean; worktree clean after commit. **PASS**.

## Exclusions honored

No changes to main, docs/**, cmd/**, internal/**, migrations/**, web/**,
go.mod, go.sum, .github/**, other zcode_docs task dirs (the nine input
artifact dirs were read only), Codex HOME/config/auth/token. No GitHub
labels, PRs, pushes or comments. No product dependencies added (no
node_modules, no npm install). No ownership/architecture/contract/
provider/consumer-readiness/quality/security/compliance/dead-code/
priority conclusions.
