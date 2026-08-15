# ZSB-G07 — Web navigation bundle (join)

Pure deterministic join of nine accepted frozen Web-side artifacts into one
offline navigation bundle keyed by normalized module identity. **No build,
no TypeScript compiler, no source re-analysis, no name-only matching, no
correctness/completion/architecture conclusion** — a join with full
provenance only.

## Inputs (frozen, read from the pinned mailbox blobs)

| artifact | role |
|---|---|
| `zcode_docs/artifacts/ZSB-B21/module_inventory.json` | the 26 tracked web/** TS/TSX modules + per-file sha256 |
| `zcode_docs/artifacts/ZSB-B22/import_graph.json` | import / export-from statements, bindings, local resolution |
| `zcode_docs/artifacts/ZSB-B23/exports.json` | export declarations (named / reexport / default) |
| `zcode_docs/artifacts/ZSB-C03/consumers.json` | TS-checked exports with canonical (barrel-resolved) keys + consumers |
| `zcode_docs/artifacts/ZSB-E12/type_graph.json` | named type declarations + exact type edges |
| `zcode_docs/artifacts/ZSB-E13/jsx-consumer-graph.json` | components, JSX tag sites, canonical component keys |
| `zcode_docs/artifacts/ZSB-E14/hook_inventory.json` | use* calls, local hook definitions, resolved links |
| `zcode_docs/artifacts/ZSB-E15/routes.json` | route tables, route declarations, navigation links |
| `zcode_docs/artifacts/ZSB-E16/css-class-crossindex.json` | CSS class selectors vs literal className consumers |

SHA-256 pins for all nine inputs, the mailbox base commit
`ca797b86661a501ec52a2206d69280186d3ec42c` and the task source base
`64499dfa7abd49c73d9ecd6303c161071d4614cb` are frozen in `build.py`.
ZSB-F10/F11/F12 output is not consumed.

## Usage

```
./run.sh [<repo-root>] [<out-dir>]
```

Works from any plain clone or worktree whose object store contains the
mailbox commit and the producers' declared source bases (`git clone
--no-local` is fine). Input bytes are accepted only when the frozen
sha256 is simultaneously present in the working-tree file, the git HEAD
blob and the pinned mailbox commit blob; the join itself always uses the
pinned mailbox bytes, so re-runs stay byte-identical even after this
task's commit lands on top of the mailbox base.

## Provenance gate (no output on any failure; see gate-test.sh)

1. repo is a git work tree; mailbox commit exists and equals the frozen
   pin; if HEAD is the mailbox commit the tree must be clean;
2. every frozen input exists on disk, at git HEAD and at the pinned
   mailbox blob, parses as JSON and hashes to its frozen sha256;
3. producer source-base compatibility is **recomputed, not trusted**:
   every producer's declared input-file sha256 list is re-hashed from the
   git object store at the producer's declared source base
   (B21/B22/B23 `f6f51dc`, C03 `7eb2280`, E12–E16 `772d0bb`), each
   aggregate `input_sha256` is recomputed with the documented recipe
   (sha256 over sorted `<relpath>\n<file-sha256>\n` records), B21's 26
   module hashes are re-hashed at its base, and all 26 modules plus
   `web/src/styles.css` are proven byte-identical across every declared
   producer base and the task source base `64499df`;
4. per-producer internal reconciliation: every count a producer declares
   equals the records it ships (B21 counts, B22 edges/imports/reexports/
   local/package/type_only/resolved/dangling/by_form, B23 total/by_category/
   by_kind, C03 export/consumer/external counts, E12 declaration/edge/
   occurrence/role totals with forward==reverse==62, E13 component/site
   counts with the (file,line,column) consumer multiset equal to local
   sites, E14 call/definition/dep counts, E15 route/table/nav/router
   counts with parent-route and router-export resolution checks, E16
   selector/definition/consumer/token counts with its internal
   reconciliation flags);
5. cross-producer joins on exact normalized identities only:
   - D1: B23 named exports == C03 local exports on (module, name, line) — 68;
   - D2: B23 reexport bindings == C03 reexport records on (module, name,
     from-specifier, type_only) — 46 (producer kind vocabularies differ
     and are preserved separately);
   - D3: every C03 reexport canonical target is a C03 local export;
   - D4: B22 resolved local bindings canonicalized through the C03 record
     of their direct (module, name) — 91 — union the B22 reexport
     bindings — 46 — equals the full C03 consumer triple set — 137
     (disjoint, set-equal, and equal to the dossier consumer row count);
   - D5/D6/D7: E12 exported declarations (58), E13 exported components
     (17) and E14 hook definitions (8) are exact subsets of the joined
     C03 local export keys;
   - D8: E15 route element components (6 distinct) are an exact subset of
     the E13 component keys;
   - D9: C03 external import names (20) are an exact subset of the B22
     package bindings (22);
   - universe containment: every module reference of every producer is
     inside the B21 26-module universe.
   Anything without an exact identity match stays in `unmatched` —
   never joined by name.

## Identity model

- Module: repo-relative path under `web/`. Producers use two documented
  conventions — repo-relative `web/src/...` (B21/B22/B23/E16) and
  web-relative `src/...` (C03/E12/E13/E14/E15; declared in E15
  `meta.path_convention`). Normalization only prepends the exact `web/`
  prefix when absent; path segments are never edited or guessed.
- Symbol: `<normalized module>::<name>` — the canonical key model shared
  by C03 `canonical_key`, E12 `key`, E13 `component_key`, E14 `key`.

## Output (`artifacts/ZSB-G07/`)

- `web-navigation-bundle.json` — `meta` (inputs with sha256 + producer
  bases, identity model, recomputed source-base compatibility evidence),
  `modules` (one dossier per B21 module: B21 facts, B22 imports/external/
  dangling/imported_by, C03 external imports, joined B23+C03 exports with
  per-consumer sites, E12 types with out/in edges, E13 components + JSX
  sites, E14 hook definitions/calls with definition links, E15 router/
  route/nav facts, E16 css consumer facts), `css_file` (styles.css rules
  + class crossindex), `external_packages`, `unmatched`.
- `web-navigation-bundle.tsv` — flat navigation index (header +
  one row per fact: section, module, identity, kind, counterparty, line,
  producers), sorted by all columns.
- `summary.json` — same `meta`, `counts`, per-producer `reconciliation`,
  `cross_links` (bidirectional countability evidence for every join) and
  `unmatched_counts`.

Deterministic: all JSON keys sorted, every list sorted by explicit
canonical rules, indent 2, trailing newline; TSV cells tab/newline
escaped; no timestamps, host paths or environment ordering. Two runs in
fresh scratch directories produce byte-identical files.

## Proofs

- `./gate-test.sh` — negative gate proof: tampered input (uncommitted and
  committed), missing input and unreachable mailbox commit each fail with
  exit 1 and write no artifact.
- Determinism: `run.sh` into two fresh `mktemp -d` directories; compare
  sha256 of all three outputs (receipt records the results).
- Source spot-checks at the frozen source base `64499df` are recorded in
  `zcode_docs/receipts/ZSB-G07.md`.

## Runtime

Python 3 stdlib only (`json`, `hashlib`, `subprocess`, `argparse`,
`pathlib`); git is used read-only to read frozen blobs. No node_modules,
no npm install, no network.
