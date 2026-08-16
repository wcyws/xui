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

## Repair (2026-08-16; Codex Supervisor fixed-head review finding)

Finding (verbatim, review 2026-08-16T03:52Z): "six unmatched E15
router-symbol usage sites are emitted as full records in both
`navigation_sites.json` and `unmatched.json`, while `summary.json` claims
`exactly_once_census: true`. The census counts only the canonical
navigation representation and ignores the duplicate unmatched copies."

Repair chosen: Codex option 1 — ONE canonical full record plus lightweight
references, applied as a single focused commit on top of
`71b1f1799ad9d4133d12262a9992913c933dff85`:

- The 6 router usage sites without an I03 position keep their single full
  record in the canonical slot `navigation_sites.json`
  (`router_symbol_usage[name=<name>].sites`); the
  `unmatched.json` section `e15_router_symbol_usage_sites_without_i03_position`
  now lists ONLY closed-shape references (`canonical_artifact`,
  `canonical_slot`, `canonical_site_key`, `join_status`) that resolve 1:1
  to those canonical records; the shared reason text moved to
  `unmatched.json` `meta.usage_site_reference_note` (stated once).
- New hard gate 5b `run_usage_single_census_gate` in `build.py` (fails
  closed, exit 1, no output): exactly one full record per usage site,
  canonical set == E15 input set (nothing dropped/extra), every unmatched
  entry a closed-shape non-duplicate reference resolving to a canonical
  record whose `join_status` is
  `no_i03_position_at_recorded_coordinates`, and reference set ==
  canonical-unmatched set. `summary.json` gates gain
  `usage_site_single_census_references: true`; `exactly_once_census: true`
  is now truthful (the census counts full records; the only other emitted
  representation is the reference index).
- `source-check.sh` resolves the references instead of re-reading
  duplicated site records (new stat `unmatched_usage_references_resolve`).
- No contract change elsewhere: same inputs (pins re-verified below), same
  identity semantics, same counts (16 usage sites = 10 joined + 6
  referenced; 204 records carried == input census); literal / dynamic /
  missing / nested / unresolved fact classes untouched; no URL resolution,
  no router execution. All four artifact hashes changed only because each
  artifact's embedded `meta.identity_model` wording now describes the
  reference shape (plus the new summary gate key and the reference-only
  `unmatched.json`).

Fresh proof on the repaired head: `gate-test.sh` 10/10 PASS; gate-5b
negative proof 5/5 fired (duplicate full record re-added, dangling
reference, dropped reference, reference to a joined record, dropped
canonical record) + positive 6/6 references resolve 1:1;
`source-check.sh` PASS (114 record verifications, 0 failures, at source
base `64499dfa`); independent census proof on the committed outputs (16
canonical full records == E15 input set with 0 duplicates, 0 usage-site
restatements in the other three outputs, 6 references 1:1 closed-shape,
all 10 joined usage position keys exist in I03, 13 route-key and 6 nav-key
bijections, carried census == input census == 204); two isolated rebuilds
byte-identical and equal to the committed bytes.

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
  counterpart: they keep their single canonical record in
  `navigation_sites.json`; `unmatched.json` carries closed-shape
  references to it, never a second record (gate 5b).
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
  counterpart keep every producer field: the react-router-dom export
  inventory (module-external by definition) lives canonically in
  `unmatched.json`; closing-tag usage sites live canonically in
  `navigation_sites.json` and are referenced (never duplicated) from
  `unmatched.json`.

## Reconciliation results (summary.json, all gates PASS; re-freshed at the repair head)

- E15 exactly-once census: 204 records (13 route declarations + 1 route
  table + 6 navigation sites + 3 dynamic facts + 0 navigate calls /
  bindings / unresolved / other-router-imports / diagnostics + 9 router
  imports + 6 import statements + 16 usage sites + 150 router exports) ==
  carried slots, 0 dropped, 0 duplicated (each usage site emitted as
  exactly one full record + at most one reference; gate
  `usage_site_single_census_references`).
- Joins: 13/13 route positions, 13/13 element JSX positions, 1/1 route
  table call site, 13/13 component symbols across 6 distinct components
  with full declaring-line agreement, 6/6 navigation JSX positions, 6/6
  consumer components, 6/6 `to` attribute sites, 3/3 dynamic facts,
  10/16 usage sites joined (6 closing-tag references carried once,
  canonically in `navigation_sites.json`, and referenced from
  `unmatched.json`), 9/9 imports + 6/6 statements joined to I03 module
  chapters.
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

Independent exactly-once proof (re-run against the repaired committed
outputs): the 13 E15 route keys / 1 table key / 6 nav keys equal the
output dict keys exactly; every joined component symbol, route position,
element JSX position, call position, nav JSX position, attribute position
and usage position exists in the I03 indexes; every carried
declaration/site/dynamic/export record is byte-equal to its E15 producer
record; total carried == 204 == total E15 records; the 16 usage sites
appear as exactly 16 full records (all in `navigation_sites.json`
`router_symbol_usage`) with zero usage-site record restatements in the
other three outputs, and the 6 `unmatched.json` entries are closed-shape
references resolving 1:1 to the canonical unmatched records.

## Repair verification evidence (fresh, in `/work/zcode-wt/ZSB-J04`)

```sh
git -C /work/zcode-wt/ZSB-J04 rev-parse HEAD          # repair parent: 71b1f1799ad9d4133d12262a9992913c933dff85
git -C /work/zcode-wt/ZSB-J04 merge-base --is-ancestor 772d0bb9 64499dfa   # rc=0 (ancestor, re-proved by build.py each run)
sha256sum zcode_docs/artifacts/ZSB-I03/web_symbol_dossier.json \
          zcode_docs/artifacts/ZSB-E15/routes.json    # both pins re-verified unchanged
cd /work/zcode-wt/ZSB-J04/zcode_docs/tools/ZSB-J04
./run.sh                                            # regenerates committed artifacts (hashes below)
./gate-test.sh                                      # 10/10 PASS (exit 1, no output each)
./source-check.sh                                   # SOURCE-CHECK PASS at 64499dfa: 114 record
                                                    # verifications, 0 failures (incl.
                                                    # unmatched_usage_references_resolve)
# gate-5b negative proof (library-level, real payload docs): duplicate full
# record re-added / dangling reference / dropped reference / reference to a
# joined record / dropped canonical record -> GateError each; positive: 6
# references resolve 1:1
A=$(mktemp -d); B=$(mktemp -d)
./run.sh /work/zcode-wt/ZSB-J04 f1bb635d31e3da06173821511014686e59c4bbea "$A" >/dev/null
./run.sh /work/zcode-wt/ZSB-J04 f1bb635d31e3da06173821511014686e59c4bbea "$B" >/dev/null
cmp "$A/unmatched.json" "$B/unmatched.json"  # x4 byte-identical; also equal to
                                            # the committed artifact bytes
git diff --name-only                          # allowlist paths only
git diff --check                              # clean
```

## Committed outputs (allowlist paths only; hashes at the repair head)

| path | sha256 |
|---|---|
| `zcode_docs/artifacts/ZSB-J04/route_symbol_neighborhoods.json` | `514caa8ed7f97e2ff59306cd8b91c95d56639b5baf93370fd023bf0efabc47d7` |
| `zcode_docs/artifacts/ZSB-J04/navigation_sites.json` | `446cdc014055da32f63635362e317f23f0986866d9a999f958f2a5d625c3ef8f` |
| `zcode_docs/artifacts/ZSB-J04/unmatched.json` | `fa9db301e68d99f6c41ddad982e8de16b37a0d534fba43c6794be6c4d8723ef9` |
| `zcode_docs/artifacts/ZSB-J04/summary.json` | `fd12179d99a99406ff4ba70141f8f0b40abf2e31717231d6488c703e18199cff` |

Pre-repair hashes (head `71b1f17`, superseded): route_symbol_neighborhoods
`bb7d9c09…`, navigation_sites `232e6095…`, unmatched `9ebb61d1…`, summary
`d470a6cf…`.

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
or Codex assets were touched. Nothing was pushed; no PR was opened. The
repair is the single commit on top of `71b1f17` carrying only the seven
changed allowlisted files (`zcode_docs/tools/ZSB-J04/{README.md,build.py,source-check.sh}`
+ the four regenerated `zcode_docs/artifacts/ZSB-J04/*.json`) and this
receipt; input artifacts ZSB-I03 / ZSB-E15 are byte-unchanged.
