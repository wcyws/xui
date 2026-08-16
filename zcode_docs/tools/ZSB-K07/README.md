# ZSB-K07 — Web route and navigation repository-path history (issue #584)

Deterministic python3-stdlib join of the accepted ZSB-J04 web artifacts

* `zcode_docs/artifacts/ZSB-J04/route_symbol_neighborhoods.json`
* `zcode_docs/artifacts/ZSB-J04/navigation_sites.json`
* `zcode_docs/artifacts/ZSB-J04/unmatched.json`

with the accepted ZSB-J05 repository path-history lineage

* `zcode_docs/artifacts/ZSB-J05/path_history_lineage.json`

into `zcode_docs/artifacts/ZSB-K07/{route_path_history,
navigation_path_history,unmatched,summary}.json`, attaching every frozen
web route/symbol and navigation fact to the exact repository-relative
path-history lineage record of its own module.

The ONLY path normalization is the already-frozen ZSB-J04 convention
(recorded verbatim by J04): a web-relative `src/<...>` module path maps to
the repository-relative form `web/src/<...>` by the exact `web/` prefix
rule — no other rewriting. After that single rule, joins are exact
byte-equal key membership in the ZSB-J05 `paths` universe. A near-miss key
(one byte different) never joins: no fuzzy, basename, suffix or
nearest-key fallback anywhere. Anything not exactly joined keeps its
original ZSB-J04 shape plus an explicit reason in `unmatched.json`; the
two ZSB-J04 unmatched families (module-external react-router-dom export
inventory; reference-only entries for router usage sites without an I03
position) are carried VERBATIM — never resolved, collapsed or
re-classified. Static navigation evidence only: no URL resolution, the
router is never executed, no reachability, UX or change-risk judgment.

## Files

* `build.py` — the gated deterministic build (see its module docstring for
  the full identity model, hard gates and fault injections).
* `run.sh` — reproducer: clean build into `artifacts/` + negative gates +
  independent verification + two-isolated-build determinism proof.
  `./run.sh [<repo>] [<mailbox>] [<out-dir>]`.
* `gate-test.sh` — negative gate proof (10 cases; 9 must exit 1 with no
  output, 1 proves the un-normalized near-miss path does NOT join).
* `verify.py` — independent re-check of the committed artifacts (input
  hashes, key-universe rebuild, join/accounting rebuild, verbatim carry,
  determinism).
* `source-check.sh` — verifies every joined repository path exists at the
  frozen source base `64499dfa` (plus positioned line and token checks).

## Bases (frozen)

* mailbox / input base: `eb03d87ab816e15115adffad8e271519542c1aab`
  (verified = worktree HEAD; inputs are read from this commit's git blobs)
* read-only source base: `64499dfa7abd49c73d9ecd6303c161071d4614cb`

## Input pins (sha256)

| producer | artifact | sha256 |
|---|---|---|
| ZSB-J04 | `zcode_docs/artifacts/ZSB-J04/route_symbol_neighborhoods.json` | `514caa8ed7f97e2ff59306cd8b91c95d56639b5baf93370fd023bf0efabc47d7` |
| ZSB-J04 | `zcode_docs/artifacts/ZSB-J04/navigation_sites.json` | `446cdc014055da32f63635362e317f23f0986866d9a999f958f2a5d625c3ef8f` |
| ZSB-J04 | `zcode_docs/artifacts/ZSB-J04/unmatched.json` | `fa9db301e68d99f6c41ddad982e8de16b37a0d534fba43c6794be6c4d8723ef9` |
| ZSB-J05 | `zcode_docs/artifacts/ZSB-J05/path_history_lineage.json` | `be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a` |

## Output contract

* `route_path_history.json` — every route neighborhood / route table whose
  module paths all join, carried verbatim with
  `module_path_history_join` (+ `component_path_history_join` for
  neighborhoods), plus the verbatim J05 lineage records under
  `path_history_records`.
* `navigation_path_history.json` — every navigation record (all sections,
  empty ones included) whose module path joins, same shape.
* `unmatched.json` — `route_symbol_without_j05_path_history`,
  `navigation_without_j05_path_history` (original J04 shape + explicit
  reason) and `j04_unmatched_carried` (the two J04 families verbatim).
* `summary.json` — input pins, input census, join counts (route/symbol and
  navigation joined vs unmatched), J05 path-universe stats, fact-class
  preservation, gate results.

Serialization matches the accepted J artifacts exactly: `indent 2`,
sorted keys, `ensure_ascii`, trailing newline; dict sections sorted by
key, list sections in the frozen input order; output is byte-stable
across runs.

## Hard gates (any failure exits 1 with no output)

1. provenance: pinned mailbox commit + pinned input sha256 (git blobs, not
   the working tree; disk copies hash-checked when HEAD == mailbox);
2. strict parse: duplicate-object-key detection in the raw JSON bytes;
3. independent key rebuild per input: J04 route keys
   (`<module>:<line>:<column>`), nesting/route-table inversion, J04
   navigation keys, dynamic-fact ↔ site closure, usage-site uniqueness +
   same-module import-binding presence, J04 unmatched reference 1:1
   resolution, J05 key universe (count + sortedness + producer presence
   recount);
4. normalization agreement on every module-path field;
5. exact byte-equal joins only (near-miss never joins);
6. exactly-once census, verbatim carry, fact-class preservation
   (literal/dynamic/missing/nested/unresolved/reference-only classes
   re-censused from the carried union and compared to the input census).

Fault injections: `--fault duplicate-key | key-drift |
normalization-drift | duplicate-record | dropped-record | near-miss`
(all but `near-miss` must exit 1; `near-miss` proves non-join).
