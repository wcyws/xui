# ZSB-J04 receipt — Web route and symbol evidence neighborhood

- **Issue:** wcyws/xui #570 (ZSB-J04) — Web route and symbol evidence
  neighborhood
- **Task ID:** `ZSB-J04`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no
  PR opened/merged, no push, no `gh` mutations, no subagents)
- **Branch:** `zcode/ZSB-J04-web-route-nav`
- **Worktree:** `/work/zsb-j04`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `f1bb635d31e3da06173821511014686e59c4bbea`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-I03 and ZSB-E15 artifacts (both present and
  hash-frozen at the mailbox base; nothing else consumed)

## Value

One disposable offline route/navigation neighborhood join
(`route_symbol_neighborhoods.json` + `navigation_sites.json` +
`unmatched.json` + `summary.json`) in which every ZSB-E15 route table,
route declaration, Link/NavLink navigation site, navigate call/binding,
dynamic/unresolved fact, router import/statement/usage/export record
appears verbatim in exactly one canonical slot, joined to the exact
ZSB-I03 identities: the producer route_key position, the route-table call
position, the JSX '<'-anchor position of every navigation element, the
exact component symbol key with full declaration-line agreement, the
consumer component symbol, the H09 attribute sites of each element, and
the module chapters. Pure mechanical join of frozen producer facts
(python3 stdlib only, no JS/TS toolchain, no build). Static navigation
only: no route validity, reachability, UX, authorization, completeness or
behavior judgment; no URL resolution — route paths and `to` values are
never matched to each other; the router is never executed; literal,
dynamic, missing, nested and unresolved facts are kept as separate
classes.

## Frozen inputs (gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-I03 | `zcode_docs/artifacts/ZSB-I03/web_symbol_dossier.json` | `cb5cd17e235a1a5547fec22411950beb730794ea142523bff4a8a3e54eaabee5` |
| ZSB-E15 | `zcode_docs/artifacts/ZSB-E15/routes.json` | `235d9cc55a7422c42dfdb9fc0b4d88f24bd71a53955a950bc52e7c1f9a188fda` |

ZSB-I03 declares source base `64499dfa…`; ZSB-E15 declares the earlier
producer base `772d0bb93401e62d52b9eaa272c89b810f413de6`. The issue's
ancestry claim was RECOMPUTED, not trusted: `git merge-base --is-ancestor
772d0bb9 64499dfa` succeeds, the intervening diff touches
`docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMINDER.md`,
`docs/user/USER_DIALOGUE.md` only, and the whole `web/` subtree oid is
`5e37a458f881896d314b111fe129726354a564ed` at BOTH commits
(byte-scope compatibility). `build.py` re-proves all three facts on every
run and records them in `summary.json` / artifact meta.

## Fixed rules (mechanical; no fuzzy joins)

- Path normalization = the already-frozen convention ONLY: E15
  web-relative `src/<...>` -> I03 repo-relative `web/src/<...>` by the
  exact `web/` prefix rule; no other rewriting; every module field is
  hard-gated to the `src/` convention.
- Route identity = the E15 `route_key` `<module>:<line>:<column>` by
  exact string equality with the I03 position key (the I03 anchor
  convention for those positions is the producer route_key itself); the
  H07 echo of the declaration embedded verbatim in I03 must agree
  field-by-field with the E15 record; H08's echoed identity must agree on
  path + linked component key.
- Route table = the I03 call position `<module>:<line>:<column>:<api>`
  where the I03 record's own (file, line, column, name) all equal the E15
  (module, line, column, api); the I03-embedded
  `g07_joins.e15_route_table.table_key` must equal the E15 `table_key`.
- Navigation site = the I03 JSX position `<module>:<line>:<column>:<api>`
  where the I03 record's (file, line, column, tag) all equal the E15
  (module, line, column, api) — the E15 nav column anchors the JSX '<'.
- Router usage site = (a) the I03 key at the exact recorded coordinates
  with a record carrying the identical (file, line, column, name), or
  (b) for JSX opening tags the `<...column-1...>` key whose
  I03-embedded E13 tag-identifier record (`g07_site_record`) equals the
  usage site's (file, line, column, tag) — the I03-declared "identifier
  sits exactly one column later" relation. Closing-tag references have no
  counterpart and are preserved verbatim in `unmatched.json`.
- Component symbol = `<component_module>::<component>` must exist in I03;
  the E15 `component_line` must equal EVERY I03 declaring-section line
  (component / exports_local / type / hook_definition; re-export sections
  restate the identity at the re-export site and are never line-compared
  — frozen I03 rule); the I03 H07 `joined_component.symbol_key` and the
  H07/H08 echoed `linked_component_key` must equal `web/`+symbol_key.
- Element JSX site = the component's f10 reference site inside the route
  object window bounded ONLY by producer-recorded lines (next route
  declaration line / first child line); zero or multiple candidates are
  stop conditions, never a fuzzy pick.
- Attribute evidence = I03 H09 sites whose verbatim `f12_site`
  (file, element_line, element_column, tag) agree under the same declared
  '<'-anchor relation; dynamic `to` expressions must be byte-equal to the
  E15 `to_expression`.
- Every E15 record is carried VERBATIM in exactly one canonical slot;
  navigation is by exact key / record-id reference only. Facts without a
  counterpart (react-router-dom export inventory — module-external by
  definition; closing-tag usage sites) keep every producer field and live
  in `unmatched.json`.

## Reconciliation results (summary.json, all gates PASS)

- E15 exactly-once census: 204 records (13 route declarations + 1 route
  table + 6 navigation sites + 3 dynamic facts + 0 navigate calls /
  bindings / unresolved / other-router-imports / diagnostics + 9 router
  imports + 6 import statements + 16 usage sites + 150 router exports) ==
  carried slots, 0 dropped, 0 duplicated.
- Joins: 13/13 route positions, 13/13 element JSX positions, 1/1 route
  table call site, 13/13 component symbols across 6 distinct components
  with full declaring-line agreement, 6/6 navigation JSX positions, 6/6
  consumer components, 6/6 `to` attribute sites, 3/3 dynamic facts,
  10/16 usage sites joined (6 closing-tag references unmatched),
  9/9 imports + 6/6 statements joined to I03 module chapters.
- I03 index consumed: 26 modules, 162 symbols, 633 positions, 819 record
  ids (census rebuilt independently from the record fields).
- Producer count reconciliation: every declared `meta.counts` value of
  ZSB-E15 recomputed and equal (incl. literal/dynamic/missing to-classes
  3/3/0, path classes literal 12 / dynamic 0, splat 1, params total 1).

## Verification evidence (commands run in the worktree)

```sh
git -C /work/zsb-j04 rev-parse HEAD   # f1bb635d31e3da06173821511014686e59c4bbea (base)
git -C /work/zsb-j04 merge-base --is-ancestor 772d0bb9 64499dfa   # rc=0 (ancestor)
git -C /work/zsb-j04 diff --name-only 772d0bb9 64499dfa          # 3 docs/ paths only
git -C /work/zsb-j04 rev-parse 772d0bb9:web 64499dfa:web         # both 5e37a458f881896d314b111fe129726354a564ed
git cat-file blob HEAD:<input> | sha256sum   # x2: both pins re-verified
cd /work/zsb-j04/zcode_docs/tools/ZSB-J04
./run.sh                        # regenerates committed artifacts (hashes below)
./gate-test.sh                  # 10/10 PASS: tampered-on-disk, committed-tampered,
                                # missing input, unknown mailbox, duplicate exact
                                # key, path drift, position disagreement (no
                                # nearest-node fallback), component disagreement,
                                # dynamic collapse, accounting -> exit 1, no output
./source-check.sh               # SOURCE-CHECK PASS at 64499dfa: 113 record
                                # verifications, 0 failures — 13 route windows +
                                # 13 element JSX tags at exact offsets + 13x3
                                # component declaring lines + 1 route table callee
                                # + 6 nav '<' anchors + 12 attribute sites at exact
                                # columns + 3 dynamic expressions verbatim + 3
                                # literal tos + 10 joined usage identifiers + 6
                                # closing-tag identifiers + 6 import statements;
                                # blobs fetched via git show 64499dfa:web/<path>
A=$(mktemp -d); B=$(mktemp -d)
./run.sh /work/zsb-j04 f1bb635d31e3da06173821511014686e59c4bbea "$A" >/dev/null
./run.sh /work/zsb-j04 f1bb635d31e3da06173821511014686e59c4bbea "$B" >/dev/null
cmp "$A/route_symbol_neighborhoods.json" "$B/route_symbol_neighborhoods.json"  # byte-identical
cmp "$A/navigation_sites.json"           "$B/navigation_sites.json"            # byte-identical
cmp "$A/unmatched.json"                  "$B/unmatched.json"                   # byte-identical
cmp "$A/summary.json"                    "$B/summary.json"                     # byte-identical
# ... and each cmp'd equal to the committed artifact bytes (run1==run2==committed)
```

Independent exactly-once proof (run against the committed HEAD blobs and
committed outputs): the 13 E15 route keys / 1 table key / 6 nav keys equal
the output dict keys exactly; every joined component symbol, route
position, element JSX position, call position, nav JSX position, attribute
position and usage position exists in the I03 indexes; every carried
declaration/site/dynamic/export record is byte-equal to its E15 producer
record; total carried == 204 == total E15 records.

## Committed outputs (allowlist paths only)

| path | sha256 |
|---|---|
| `zcode_docs/artifacts/ZSB-J04/route_symbol_neighborhoods.json` | `bb7d9c096d6e18f64a989d22e55acf7695e399adc27657f8521ad57fcb809137` |
| `zcode_docs/artifacts/ZSB-J04/navigation_sites.json` | `232e609558f8aa90c693c8cebfb0147614e910be318e06ba09565c5028335af0` |
| `zcode_docs/artifacts/ZSB-J04/unmatched.json` | `9ebb61d1860af44c2e4b7895615937ba7efa34402ffced5602d2568903fd8be1` |
| `zcode_docs/artifacts/ZSB-J04/summary.json` | `d470a6cf6c3f71134961dbc56ac9e0e5322d62c1c706f6f7f52debc952879889` |

Tools: `zcode_docs/tools/ZSB-J04/{README.md,build.py,run.sh,gate-test.sh,source-check.sh}`.

Representative source-check rows (from `./source-check.sh`, source base
`64499dfa`): route table `web/src/App.tsx:10:16`
`createBrowserRouter(`; root route `web/src/App.tsx:11` with element
`<AppShell />` at `web/src/App.tsx:13:14` joined to
`web/src/AppShell.tsx::AppShell` (declaring lines 26/26/26); param route
`web/src/App.tsx:17` `path: 'nodes/:nodeId/xray'` -> `XrayPage`; splat
route `web/src/App.tsx:27` `path: '*'` -> `NotFoundPage`; dynamic nav
`web/src/pages/NodesPage.tsx:49:19`
``<Link to={`/nodes/${node.id}/xray`}>`` (expression preserved verbatim,
never resolved); literal nav `web/src/pages/NotFoundPage.tsx:13:9`
`<Link to="/">` with `to` attribute site `web/src/pages/NotFoundPage.tsx:13:15`.

No product code, `main`, `docs/**`, `.github/**`, other task directories
or Codex assets were touched. Nothing was pushed; no PR was opened.
