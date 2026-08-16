# ZSB-K07 receipt — Web route and navigation repository-path history (issue #584)

- Task ID: `ZSB-K07` (batch control #577, batch K)
- Issue: #584
- Branch: `zcode/ZSB-K07-web-route-path-history` (worktree `/work/zcode-wt/K07`)
- Mailbox/input base: `eb03d87ab816e15115adffad8e271519542c1aab` (verified = worktree HEAD before the task commit; inputs are read from this commit's git blobs, never from a mutable working tree)
- Read-only source base (context only, never modified): `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- Output contract: deterministic `route_path_history.json`,
  `navigation_path_history.json`, `unmatched.json`, `summary.json` in
  `zcode_docs/artifacts/ZSB-K07/`. The ONLY path normalization is the
  frozen ZSB-J04 convention (`src/<...>` -> `web/src/<...>` by the exact
  `web/` prefix rule, no other rewriting); after that single rule the join
  is exact byte-equal membership of the normalized module path in the
  ZSB-J05 repository-relative `paths` key universe — route/symbol records
  (neighborhood own module + component-symbol module; a neighborhood joins
  only when both join) on one side, navigation records (sites, dynamic
  facts, router import bindings/statements, router symbol usage sites) on
  the other. Near-miss keys never join (no fuzzy, basename, suffix or
  nearest-key fallback). Anything not exactly joined keeps its original
  ZSB-J04 shape plus an explicit reason in `unmatched.json`; the two
  ZSB-J04 unmatched families (module-external react-router-dom export
  inventory; reference-only entries for router usage sites without an I03
  position) are carried verbatim — never resolved, collapsed or
  re-classified. No URL resolution, no router execution, no reachability,
  UX or change-risk judgment.

## Inputs (sha256 verified against issue #584 before any use)

| input | sha256 | status |
| --- | --- | --- |
| `zcode_docs/artifacts/ZSB-J04/route_symbol_neighborhoods.json` | `514caa8ed7f97e2ff59306cd8b91c95d56639b5baf93370fd023bf0efabc47d7` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-J04/navigation_sites.json` | `446cdc014055da32f63635362e317f23f0986866d9a999f958f2a5d625c3ef8f` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-J04/unmatched.json` | `fa9db301e68d99f6c41ddad982e8de16b37a0d534fba43c6794be6c4d8723ef9` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-J05/path_history_lineage.json` | `be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a` | verified, pinned in build.py |

## Gates run (every one passed; any failure exits 1 with no output)

Build-time (`zcode_docs/tools/ZSB-K07/build.py`):

1. provenance: `--repo` is a git work tree; `--mailbox` resolves to the
   pinned `eb03d87a…`; with HEAD == mailbox the on-disk inputs hash to
   their pins; the four inputs are extracted from the pinned mailbox blobs
   and hash to the frozen pins;
2. strict parse of all four inputs with duplicate-object-key detection in
   the raw JSON bytes;
3. independent key-universe rebuild from each record's own fields: 13 J04
   route neighborhood keys + 1 route table key (`<module>:<line>:<column>`
   rebuild, declaration agreement, nesting parent/child/depth inversion,
   route-table membership inversion), J04 navigation keys (6 sites, 3
   dynamic facts with nav_key rebuild + site closure, 9 router import
   identities, 6 import statement identities, 16 usage site identities
   with site_count agreement and same-module import-binding presence,
   `i03_module_key` == `normalized_module`), J04 unmatched (150 unique
   export names; the 6 reference-only entries keep the frozen closed shape
   and resolve 1:1 to exactly the usage sites with J04's
   `no_i03_position_at_recorded_coordinates` status), J05 universe (585
   sorted unique keys == `counts.union_paths`; per-producer presence
   recount 348/236/336 == `counts.union_by_producer_view`; all declared
   checks `pass`);
4. normalization agreement: `web/` + web-relative module ==
   `normalized_module` on every module-path field (own module, component
   module, `i03_module_key` echoes);
5. exact byte-equal joins only; the carried J05 lineage records are
   verbatim and appear exactly once per artifact;
6. exactly-once census: route side 13 + 0 == 13 neighborhoods, 1 + 0 == 1
   route table, 13 + 0 == 13 component-module joins, 27 + 0 == 27 module
   path attaches; navigation side 6 + 0 sites, 3 + 0 dynamic facts, 9 + 0
   router imports, 6 + 0 import statements, 16 + 0 usage sites, 40 + 0
   attaches (empty sections carried as empty: navigate_calls,
   navigate_bindings, other_router_module_imports, unresolved_facts,
   diagnostics); 150 export records + 6 reference-only entries carried
   verbatim with reasons; fact-class preservation re-censused from the
   carried union (routes_path 12 literal + 1 none, 1 index, 1 splat, 1
   with params, 12 nested, 13 jsx elements; navigation_to 3 literal + 3
   dynamic; usage-site J04 statuses 10 joined + 6 no-I03) == input census.

Negative gates (`gate-test.sh`, 10 cases, all PASS): tampered input on
disk (wrong hash) — exit 1, no output; tampered input committed and passed
as `--mailbox` — exit 1; missing input file — exit 1; unknown mailbox
commit — exit 1; duplicate object key in the raw JSON bytes (`--fault
duplicate-key`) — exit 1; key drift, route_key no longer rebuilds
(`--fault key-drift`) — exit 1; normalization drift outside the frozen
`web/` rule (`--fault normalization-drift`) — exit 1; duplicated record, a
router import binding re-inserted (`--fault duplicate-record`) — exit 1;
dropped record, a dynamic fact removed leaving a dangling
`dynamic_fact_keys` reference (`--fault dropped-record`) — exit 1;
un-normalized near-miss path must NOT join (`--fault near-miss` renames
the J05 key `web/src/App.tsx` to `web/src/App.tsz`): the build succeeds
with 0 joined App.tsx records, 14 route-side + 5 navigation-side unmatched
entries with explicit reasons, and the near-miss key never appears joined
(any fuzzy fallback would fail this gate).

Frozen-source checks (`source-check.sh` at `64499dfa`, via
`git cat-file blob`): 7 joined repository paths exist as blobs, 54
positioned line checks (every carried record's line is within its module
blob, columns positive), 79 token checks (route table line contains
`createBrowserRouter`; Link/NavLink site lines contain `<Link`/`<NavLink`;
import statement lines contain `react-router-dom`; import binding lines
contain the local name; usage-site lines contain the symbol name; literal
route paths and component names appear in their modules) — 0 failures.

Independent verification (`verify.py`, separate code path, 28 checks, all
PASS): input pin hashes re-verified over the mailbox blobs; J05 key
universe rebuilt; the whole join re-derived by set algebra over
`web/` + module recomputed from each record's own fields; joined/unmatched
sets, verbatim carry (after removing only the added K07 fields), the
verbatim `path_history_records`, the verbatim `j04_unmatched_carried`
families, the summary counts/census/gates and the accounting identities
all equal the independent rebuild.

Determinism: two isolated fresh builds byte-identical to each other (cmp)
and byte-equal to the committed artifacts (cmp per file) — proved both by
`verify.py` and explicitly by `run.sh`.

## Committed artifacts

| file | bytes | sha256 |
| --- | --- | --- |
| `zcode_docs/artifacts/ZSB-K07/route_path_history.json` | 142632 | `7b45e1aafa4d948abb858c03dfd5e35d0764a647ffe10a5c5e8b6202c174a472` |
| `zcode_docs/artifacts/ZSB-K07/navigation_path_history.json` | 100198 | `bfb8760172304eef49f8570ca420b970fca7dd5d3bd0b96000d85e3ba5c544e5` |
| `zcode_docs/artifacts/ZSB-K07/unmatched.json` | 112006 | `da6297cb791fcac772cf3414a25950144e7f020b4ea91007add9b4422de37867` |
| `zcode_docs/artifacts/ZSB-K07/summary.json` | 7453 | `351d9e4666ca723f23205a0af8e6365be75b632c0425a7466fb071d25400d303` |

Join result: 7 distinct repository paths joined on the route/symbol side
(`web/src/App.tsx`, `web/src/AppShell.tsx`, `web/src/pages/{Dashboard,
Nodes,NotFound,Placeholder,Xray}Page.tsx`), 6 on the navigation side (the
same set minus `web/src/pages/PlaceholderPage.tsx`, which carries only
route elements, no navigation facts), out of the 585 J05 repository paths
(26 `web/src/*`); 0 join failures, 0 silent drops.

Tools: `zcode_docs/tools/ZSB-K07/{build.py,run.sh,gate-test.sh,verify.py,
source-check.sh,README.md}` (Python 3 stdlib only; no timestamps, host
paths or environment data; serialization matches the accepted J artifacts:
indent 2, sorted keys, ensure_ascii, trailing newline).

## Stop conditions

None triggered: no base/hash mismatch, no duplicate key, no key-universe
drift, no normalization disagreement, no unaccounted record, no
ambiguous join. Remains: nothing for this task; navigation only — no
reachability, validity, UX, ownership or change-risk conclusion is made.
