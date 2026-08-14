# ZSB-F12 receipt — React component props definition-to-JSX assignment index

- **Issue:** wcyws/xui #485 (ZSB-F12) — props definition-to-JSX assignment index
- **Task ID:** `ZSB-F12`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` writes)
- **Branch:** `zcode/ZSB-F12-props-jsx-assignment-index`
- **Worktree:** `/work/zcode-wt/F12`
- **Mailbox base (worktree base):** `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- **Read-only frozen SOURCE base (analyzed):** `147231777d3e84e2519df8f27f4166bd506cc8be`
- **blocked_by:** none

## Value

Index local React component props DEFINITIONS to the JSX prop ASSIGNMENT sites
that consume them, using the frozen TypeScript **TypeChecker** — never text or
name matching:

- **Canonical local component symbols** (function/class/const components
  participating in JSX: used as a JSX tag OR own non-nested return of JSX) —
  every JSX tag resolved via `getSymbolAtLocation` → `getAliasedSymbol` chain
  → canonical declaration, following direct imports **and barrel
  re-exports** (`components/index.ts`, `pages/index.ts`, `api/index.ts`).
- **Resolved props fields (LOCAL components only):** props parameter (or
  class heritage type argument) → `checker.getTypeAtLocation` →
  `type.getProperties()`; each field records name, optionality, resolved type
  text (`checker.typeToString` of the field symbol type) and its declaration
  site (named interface member or inline type-literal member).
- **Assignment sites:** every `JsxAttribute`/`JsxSpreadAttribute` classified
  `literal` / `identifier` / `expression` / `shorthand` / `spread` /
  `dynamic`; local sites carry the canonical `component_key`, the tag binding
  (`same_file`/`direct_import`/`reexport_import`) and which resolved prop
  field the attribute name matches. **Intrinsic and external JSX sites stay in
  separate factual lists** (context only; no prop-field matching — prop
  definition fields come from local components only).
- Pure navigation facts — no architecture/ownership/contract inference, no
  required/default-prop inference.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `147231777d3e84e2519df8f27f4166bd506cc8be` |
| mailbox base (recorded in artifacts) | `3ec596f13d83687e4157691b767dabb9d5fd3dee` (sibling merge line of the source base; verified resolvable in the clone's object DB) |
| inputs | git-tracked `web/src/**.ts/.tsx` (25: 11 `.ts` + 14 `.tsx`), `web/tsconfig{,.app,.node}.json`, `web/package.json`, `web/package-lock.json` — 30 files total |
| input_sha256 (aggregate) | `c29d86c6fd16f1fe897e6a72a7382b5aa072c59f71a7343d02514774c8c2a780` |
| frozen typescript | `5.6.3` (pinned by `web/package-lock.json` at the source base; `npm ci` into external `/tmp/f12-deps`; never committed; analyzer re-verifies the pin at startup) |

`input_sha256` is the sha256 over sorted `webRel\n<file-sha256>\n` records read
from the git object store. It was **independently recomputed with shell `git
show` + `sha256sum`** by `./run.sh verify` on the final tree and matches the
artifact value exactly (30 per-file records).

## Tool

`zcode_docs/tools/ZSB-F12/` — `analyze.mjs` (provenance-gated checker analyzer
+ independent second pass), `run.sh` (single-run / two-run proof / final-tree
verify), `gate-test.sh` (gate rejection proof), `README.md`. The TS `Program`
is built from the frozen `web/tsconfig.app.json` (`jsx: react-jsx`); the
compiler and web deps live in an **external** `/tmp/f12-deps`; a transient
`node_modules` symlink is placed only inside the throwaway clone, after the
gate. All repo-relative paths derive from `BASH_SOURCE`, so the scripts run
from any checkout at any HEAD.

```
./run.sh <source-checkout> <source-commit> <out-dir>          # single run
./run.sh proof <source> 1472317…                              # two-run byte-identity proof + artifacts
./run.sh verify <source> 1472317… <props_index.json> <summary.json>   # final-tree verification
./gate-test.sh <source>                                       # gate rejection proof
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-F12/analyze.mjs` | `2c226447c494b09acc7f54e5aa3fa37bc8be5dd30da89de75822768429f2d4cd` |
| `tools/ZSB-F12/run.sh` | `22d96cdaa14220d21277e6cb4adbf6d1e115fc17eb1407364f57b551b80ea3c9` |
| `tools/ZSB-F12/gate-test.sh` | `a7528f9bd11f5304b1a9897a6bc2534856932c76e49691da87cf649a0303aac6` |
| `tools/ZSB-F12/README.md` | `da4cb11c304ba57e30cad4948e22ee1cba1d0d6ecd1fae41e72d9395ba0d9983` |

## Artifacts

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-F12/props_index.json` | 176858 | `f2e46f985591a434048d3c37eecf90508e9b954085abf9393883ec9d579308d2` |
| `artifacts/ZSB-F12/summary.json` | 2781 | `a03f4c320fdc685b928071fc8f5c906915e61b1700745002702857884402c42e` |

JSON shape: `meta` (task id, source base + mailbox base commits, typescript
5.6.3, tsconfig, jsx option, path convention, input counts + per-file hashes +
aggregate sha256, counts, resolution/component/props/classification models,
exclusions, generated notes) + `components[]` (sorted by `component_key`,
each with kind/exported/line/column, JSX-use counts and the full resolved
`props` record incl. per-field `declared_at`) + `local_assignment_sites[]` +
separate `intrinsic_sites[]` / `external_sites[]` / `unresolved_tag_sites[]` /
`dynamic_tag_sites[]` + raw `diagnostics[]` + `reconciliation` (checks +
second-pass counts). Deterministic sorting everywhere; no timestamps, host
paths or env ordering.

## Counts (frozen base `1472317…`)

| measure | value |
|---|---|
| local components | 19 (all `function`; 17 exported, 2 file-local; 19 return JSX, 18 used as JSX tag) |
| components without props parameter | 6 (`App`, `AppShell`, `DashboardPage`, `NodesPage`, `NotFoundPage`, `XrayPage` — recorded as `no_props_parameter`, fields 0) |
| prop fields (local components only) | 25 (14 required + 11 optional) |
| JSX element sites | 217 → intrinsic 154, local 53, external 10, unresolved 0, dynamic 0 (+1 fragment, not a site) |
| assignment sites | 192 total: literal 136, identifier 8, expression 46, shorthand 2, spread 0, dynamic 0 |
| by bucket | local 76 (43 literal / 6 identifier / 27 expression), intrinsic 102, external 14 |
| prop-field matching | 74 local sites match a resolved field; 2 without (React `key` on `<TaskCard>`/`<PhaseRow>`) |
| local tag bindings | direct_import 4, reexport_import 41 (barrels), same_file 8 |
| compiler diagnostics (raw) | 0 |

## Minimum proof (run fresh on the final tree — all PASS)

| proof | command | result |
|---|---|---|
| two-run byte-identity | `./run.sh proof /work/zcode-wt/F12 1472317…` | PASS — two independent fresh clones produced byte-identical `props_index.json` (`f2e46f98…`) and `summary.json` (`a03f4c32…`) via `cmp`; a third earlier trial run also matched |
| reconcile counts (independent second pass) | inside every analyzer run | PASS — 11/11 checks equal: components 19=19, elements 217=217 (154/53/10), assignments 192=192, literal 136=136, identifier+dynamic 8=8, expression 46=46, shorthand 2=2, spread 0=0 (second pass = fresh `ts.createSourceFile` re-parse of git blobs, no checker, name-based) |
| every prop field/site attributed | artifact content | PASS — each field belongs to a component record; each of the 192 sites carries `component_key` or an explicit intrinsic/external/unresolved/dynamic bucket (+`prop_field_match`) |
| representative source-checks | `./run.sh verify …` | PASS — direct: `src/components/TaskCard.tsx:47` `<TaskPhases> task={task}`; barrel-aliased: `src/App.tsx:20` `<PlaceholderPage> title="Clients"` and `src/pages/DashboardPage.tsx:56` `<TaskCard> task={task}` (both `reexport_import`); literal: `src/App.tsx:20` `title="Clients"`; identifier: `src/App.tsx:33` `<RouterProvider> router={router}`; expression: `src/components/TaskCard.tsx:40` `tone={STATE_TONE[task.state]}`; shorthand: `src/components/Common.tsx:8` `aria-hidden`; spread: 0 sites (asserted: 0 in artifact == 0 text-scan matches of `{…` in `web/src/**/*.tsx`); all lines match the source text at `1472317…` |
| diagnostics recorded raw | artifact `diagnostics[]` | PASS — 0 diagnostics (syntactic + semantic + global recorded) |
| provenance gate | `./gate-test.sh /work/zcode-wt/F12` | PASS — dirty tree / wrong declared commit / unknown mailbox base each rejected with exit 1 and **no artifact written** |
| artifact parse/hash | `./run.sh verify …` | PASS — both JSONs parse; task ids, source base, mailbox base and the summary↔props_index cross-hash all check |
| allowlist | `git status --porcelain` + `git diff --name-only` | PASS — only `zcode_docs/tools/ZSB-F12/`, `zcode_docs/artifacts/ZSB-F12/`, `zcode_docs/receipts/ZSB-F12.md` (no `web/`, no product deps, no `node_modules` committed; scratch lives in `/tmp/f12-deps`) |
| whitespace | `git diff --check` | PASS — clean (no trailing whitespace/trailing-tab rows; artifacts are JSON) |

## Notes / remains

- Spread and dynamic assignment classifications exist in the schema but are
  **empty for this frozen base** (0 each) — stated explicitly in
  `meta.notes`, never guessed.
- `ApiClientContext.Provider` (member-expression tag) resolves externally to
  `@types/react` and its `value={value}` site is in `external_sites`.
- Blockers: none. Stop conditions never fired on the frozen base.
