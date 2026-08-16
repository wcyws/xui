# ZSB-I03 receipt — Web symbol evidence dossier (exact identity navigation)

- **Issue:** wcyws/xui #554 (ZSB-I03) — Web symbol evidence dossier
- **Task ID:** `ZSB-I03`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-I03-web-symbol-dossier`
- **Worktree:** `/work/xui-zsb-i03`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `4c1132bbde7e53c1d1a878986e899f23442e7c33`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-H07, ZSB-H08, ZSB-H09 and ZSB-G07 artifacts
  (all four present and hash-frozen at the mailbox base; nothing else
  consumed)

## Value

One disposable offline navigation dossier
(`web_symbol_dossier.json` + `unmatched.json` + `summary.json`) in which
every static call (ZSB-H07), async/timer (ZSB-H08) and props-flow (ZSB-H09)
record appears verbatim in exactly one canonical slot keyed by the
producer's own exact identity — repo-relative module path plus the exact
symbol key `<web-relative module>::<name>` or the exact position key
`<module>:<line>:<column>` (with the producer-declared suffixed H08 fact-key
and H07 `(module, name, line, column)` call-site forms) — anchored to the
accepted ZSB-G07 navigation identities. Pure mechanical join of frozen
producer facts (python3 stdlib only, no JS/TS toolchain, no build). Static
navigation evidence only; no component quality, behavior, runtime
reachability, coverage or currentness conclusion is drawn. Distinct anchor
positions (F10 JSX `<` anchor vs E13 tag-identifier anchor vs F12 attribute
anchor vs F11 node-start/`await` anchors) are never merged or collapsed;
unmatched/ambiguous facts are preserved explicitly.

## Frozen inputs (gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-H07 | `zcode_docs/artifacts/ZSB-H07/web_calls.json` | `45130008b3cd1b0c727b5b918a307d002a6b01e0c9601d4fab5d90c8d75717c9` |
| ZSB-H08 | `zcode_docs/artifacts/ZSB-H08/web_async.json` | `35f2a6b3e5721d0293c40ac8a9163799df7d082970a9e375d923e9f9ced6c31e` |
| ZSB-H09 | `zcode_docs/artifacts/ZSB-H09/web_props.json` | `2ae56e7de52b0e30c730b63bda42226ba24202355e1b90991abd3ba449bb3535` |
| ZSB-G07 (anchor) | `zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json` | `9eb3971d6d74797b92987c22c6a9a97db47116868dbc102d9699f0798499dde1` |

All four inputs declare the same read-only source base `64499dfa…`
(producer identity agreement gate). Producer-declared mailbox bases
(ZSB-H07/H08/H09 `bb32a11b…`, ZSB-G07 `ca797b86…`) are recorded verbatim in
the dossier `meta.inputs`; the inputs are consumed from the pinned
ZSB-I03 mailbox blobs at `4c1132bb…`, never from a mutable working tree.

## Fixed rules (mechanical; no fuzzy joins)

- Symbol identity = the producer's exact `<web-relative module>::<name>`
  key strings (H07 declarations/caller/callee/JSX-local/route-joined keys;
  H08 attachment keys; H09 component and join keys); normalized variant
  `web/<key>` hard-gated everywhere a producer records one. F10 anonymous
  symbols keep the producer's exact `anonymous#N` key disambiguation.
- H07 call sites use the producer's declared identity
  `(module, name, line, column)` — two records may share an anchor
  column (`new Date().toISOString()` → `Date` + `toISOString`;
  `createRoot(…).render(…)` → `createRoot` + `render`) and stay distinct
  entries.
- H08 facts use the producer's verbatim fact keys (`…:method`, `…:new`,
  `…:setTimeout`, bare `…:line:column`); H09 sites use `site_key`
  (`file:line:column`, attribute anchor) with the E13 `element_key`
  (tag-identifier anchor) preserved inside each record — distinct anchor
  conventions are distinct keys, never collapsed.
- G07 anchor: symbol chapters carry the verbatim G07 section records with
  the identical exact key plus the E15 route keys linking `web/`+key;
  declaration-line agreement is enforced against the G07 declaring sections
  (`exports_local`/`type`/`component`/`hook_definition`); re-export records
  restate the identity at the re-export site and are anchored without a
  line comparison. H08 module attachments must hash-identify with the G07
  `module_facts` sha256; H07 route elements and the H08 echoed route
  identities must equal the G07 route declarations exactly.
- Every input record appears VERBATIM in exactly one canonical slot;
  cross-bundle navigation is by record-id reference only. Unjoined records
  keep every producer fact AND are listed in `unmatched.json`; nothing
  dropped, nothing guessed.

## Reconciliation results (summary.json, all gates PASS)

- Record census (input == dossier slots, exactly once): H07 557
  (122 declarations + 93 local direct + 66 intrinsic + 11 external + 8
  dynamic + 2 indirect + 217 JSX + 13 route elements + 25 modules), H08 51
  (32 facts + 2 hooks-crossed + 4 modules + 13 echoed route identities),
  H09 211 (19 components + 76 assignment + 14 external + 102 intrinsic
  sites); total 819 = 819 distinct record ids, 0 duplicated slots
  (re-proved independently from the HEAD blobs, see below).
- Identity index: 26 module chapters (G07 universe; `web/vite.config.ts`
  carries no H07/H08/H09 records), 162 symbol chapters (72 with a G07
  anchor, 90 without), 633 position chapters.
- Unmatched preserved: 90 H07 declarations without a G07 symbol identity,
  3 H07 external calls without an E14/E15 site join (`createContext`,
  `createRoot`, `render`), 75 H07 local direct sites without a hook-call
  join, 2 H08 facts with module-only attachment (equals the
  producer-declared count), 7 H08 awaited callees without a G07 identity,
  2 H09 components without a C03 local export (`PhaseRow`, `StatCard`).

## Verification evidence (commands run in the worktree)

```sh
git -C /work/xui-zsb-i03 rev-parse HEAD   # 4c1132bbde7e53c1d1a878986e899f23442e7c33 (base)
git cat-file blob HEAD:<input> | sha256sum   # x4: all four pins re-verified
cd /work/xui-zsb-i03/zcode_docs/tools/ZSB-I03
./run.sh                       # regenerates committed artifacts (hashes below)
./gate-test.sh                 # 6/6 PASS: tampered-on-disk, committed-tampered,
                               # missing input, unknown mailbox, duplicate exact
                               # key, identity disagreement -> exit 1, no output
./source-check.sh              # SOURCE-CHECK PASS at 64499dfa: 1128 verifications,
                               # 0 failures — 122 H07 declarations (20 exact-column,
                               # 37 name-on-line, 40 anonymous + 25 module line-range),
                               # 180 call sites (104 exact-column, 76 property/chain
                               # window), 217 JSX tag offsets, 13 routes, 32 H08
                               # facts (8 async, 7 await, 1 new, 1 timer, 14 type
                               # verbatim, 1 callable name), 192 H09 attribute sites
                               # + 192 element tags; module blobs fetched via
                               # git show 64499dfa:web/<path>
A=$(mktemp -d); B=$(mktemp -d)
./run.sh /work/xui-zsb-i03 4c1132bbde7e53c1d1a878986e899f23442e7c33 "$A" >/dev/null
./run.sh /work/xui-zsb-i03 4c1132bbde7e53c1d1a878986e899f23442e7c33 "$B" >/dev/null
cmp "$A/web_symbol_dossier.json" "$B/web_symbol_dossier.json"  # byte-identical
cmp "$A/unmatched.json"          "$B/unmatched.json"            # byte-identical
cmp "$A/summary.json"            "$B/summary.json"              # byte-identical
# ... and each cmp'd equal to the committed artifact bytes (run1==run2==committed)
```

Independent exactly-once proof (run against the committed HEAD blobs):
expected record ids rebuilt straight from the four inputs (819 distinct)
== dossier canonical slots (819), multiset-equal, 0 duplicated slots.

## Committed outputs (allowlist paths only)

| path | sha256 |
|---|---|
| `zcode_docs/artifacts/ZSB-I03/web_symbol_dossier.json` | `cb5cd17e235a1a5547fec22411950beb730794ea142523bff4a8a3e54eaabee5` |
| `zcode_docs/artifacts/ZSB-I03/unmatched.json` | `1c1a09d45e7723c2ce65f4f4f283a1855f3b16eaa404cb40ec269e545703bcdb` |
| `zcode_docs/artifacts/ZSB-I03/summary.json` | `493d6dfe6d5b7062c9deb6ce5b4ed4313cca36d3e4949a8bcbc341202e9cac76` |

Tools: `zcode_docs/tools/ZSB-I03/{README.md,join.py,run.sh,gate-test.sh,source-check.sh}`.

Representative source-check rows (from `./source-check.sh`, source base
`64499dfa`): component `web/src/App.tsx:32:1` `export function App() {`;
hook `web/src/hooks/useAsync.ts:24:1` `export function useAsync<T>(`;
async/timer surface `web/src/api/mockApiClient.ts:39` `const delay =
(ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));`
and `…:145` `async getDashboardSummary(): Promise<Result<DashboardSummary>> {`;
props-flow site `web/src/App.tsx:22` `{ path: 'export', element:
<PlaceholderPage title="Export" wave="Wave 4" /> },`; route element
`web/src/App.tsx:11` (route table object, path `export` →
`web/src/pages/PlaceholderPage.tsx::PlaceholderPage`).

No product code, `main`, `docs/**`, `.github/**`, other task directories or
Codex assets were touched. Nothing was pushed; no PR was opened.
