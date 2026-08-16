# ZSB-K01 receipt — Go callable and type-signature cross-neighborhood

Task ZSB-K01 (batch K, batch control #577); issue #578. Branch
`zcode/ZSB-K01-callable-type-cross-neighborhood`; worktree
`/work/zcode-wt/K01`. Exact-identity cross-join of the accepted ZSB-J01
callable neighborhoods with the accepted ZSB-J02 type/signature
neighborhoods. Navigation lookup only — no transitive closure, no
interface-satisfaction or compatibility inference, no layering,
ownership, coverage or architecture judgment; roles and sites preserved
verbatim from the J02 records; never a name-only or fuzzy join.

## Bases

| role | commit |
| ---- | ------ |
| mailbox/input base (inputs read as git blobs; the task's parent head) | `eb03d87ab816e15115adffad8e271519542c1aab` |
| read-only product source base (source checks) | `64499dfa7abd49c73d9ecd6303c161071d4614cb` |
| J producers' mailbox base (declared by both inputs, recorded verbatim) | `f1bb635d31e3da06173821511014686e59c4bbea` |

Task HEAD at start: `eb03d87ab816e15115adffad8e271519542c1aab` (verified
with `git rev-parse HEAD` on the branch above; clean status). The single
task commit sits directly on it (a receipt cannot embed its own commit
hash; the exact final head is reported in the task reply).

Both inputs declare the frozen source base `64499dfa…` in their own
meta, so every recorded declaration and site position is checkable there
(`source-check.sh`).

## Inputs (sha256 pinned in build.py, verified at load and re-verified by verify.py)

| artifact | sha256 |
| -------- | ------ |
| `zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json` | `8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133` |
| `zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json` | `7ff1c7744eb362d4ce8293197a79267b5c5beeba7c9a9da1a266d792fddfd847` |
| `zcode_docs/artifacts/ZSB-J02/unmatched.json` | `4e641357eb351242163e6facb2554b1780d61755703445d76af9c285ace35585` |

All three verified byte-exact as git blobs of `eb03d87a` before any use.

## Output contract (frozen, deterministic)

`zcode_docs/artifacts/ZSB-K01/` — `callable_to_types.json` (422 joined
callables, outgoing type references in the exact J02 outgoing-record
shape), `type_to_callables.json` (162 named types with the verbatim
incoming records of their exactly-joined callable sources),
`unmatched.json` (0 callables without a J02 record; 414 J02 records
without a callable counterpart with machine-readable per-record reasons;
150 preserved type-to-type edge records), `summary.json` (join
reconciliation, edge accounting, meta with input hashes). Serialization:
sorted keys, identity-sorted arrays, indent 2, trailing newline, UTF-8
unescaped (the ZSB-J01 artifact convention); two fresh runs are
byte-identical.

## Join model

- identity: `package_path|receiver|name|kind|file:line:column` rebuilt
  from each record's own canonical fields on both sides; a J02 record
  attaches to a J01 callable only when package, receiver, name, kind AND
  declaration position agree exactly;
- the J02 unmatched ledger must agree exactly with the J02 spine
  statuses (cross-file identity gate) before anything joins;
- cross edges: the only verbatim callable->type evidence in the frozen
  inputs is an `incoming_type_references` entry under a named type whose
  `source_declaration_key` is the callable; each such entry with an
  exactly-joined source is carried verbatim (role, site_count, sites)
  into BOTH views, inversion-proven identical;
- named-type-to-named-type edges are out of the callable cross-join by
  kind: preserved verbatim in unmatched.json, never re-attached
  transitively; named types and non-callable declarations are explicit
  non-joins, never judged.

## Gates run and results

| gate | result |
| ---- | ------ |
| input sha256 pins (3 inputs, hash+parse first, blob-read from eb03d87a) | PASS (load-time; re-verified by verify.py) |
| duplicate keys (object namespaces; duplicate (source,target,role) edge records) | PASS (0) |
| provenance (task ids, generators, source bases, producer mailbox bases) | PASS |
| J01 spine key reconstruction (422 keys) + declared counts rebuild | PASS (func 305 / method 117) |
| J02 spine key reconstruction (836 keys) + statuses/kinds/lists/node_kind model | PASS (162/422/252) |
| J02 per-record site-count reconciliation (incl. recovered function-signature outgoing sums) | PASS (0 mismatches) |
| J02 dual-view byte-equality of type->type edges (re-proved inversion) | PASS (150/150) |
| J02 declared counts rebuild (609 incoming / 150 outgoing site records, 1110 non-XUI) | PASS |
| J02 unmatched ledger cross-file identity agreement (422 + 252 keys, per-record facts) | PASS |
| missing endpoints / role vocabulary / site_count sanity / func-method target kind | PASS (0 violations) |
| canonical-position conflict scan (4-field identity, different position = hard stop) | PASS (0 conflicts) |
| accounting: joined + unmatched == totals on both sides (422/836) | PASS |
| accounting: 452 records / 459 site records carried exactly once per view + inversion | PASS |
| negative gate tests (`gate-test.sh`, 15 cases: wrong hash, missing input, unknown commit, duplicate key, duplicated record, dropped record, ambiguous identity/position conflict, silent drop, role drift, site_count drift, declared-counts drift, ledger drift, missing endpoint, ambiguous target kind, J01 key reconstruction) | PASS (all exit 1, intended gate fired per case, empty out-dir; fail-closed `set -euo pipefail`) |
| representative source checks at `64499dfa` (`source-check.sh`: 75 files, 2066 recorded lines in range + 12 fixed line/column samples incl. joined func/method declarations, one carried site per role, named-type targets, unmatched named type and var, preserved type->type site) | PASS |
| independent verification (`verify.py`, 25 checks incl. three-way edge inversion and canonical-serialization byte check) | PASS |
| two isolated builds byte-identical and equal to the committed artifacts | PASS (4/4 files `cmp`-identical) |
| allowlist (`git status --porcelain` == tools/ZSB-K01, artifacts/ZSB-K01, receipts/ZSB-K01.md only) | PASS |
| `git diff --check` | PASS (no whitespace errors) |

## Outputs (committed artifact hashes)

| artifact | sha256 |
| -------- | ------ |
| `zcode_docs/artifacts/ZSB-K01/callable_to_types.json` | `d897ce259726e380488d0c2609a59ac7a4a2ca161eaa2489f376c97a43475f08` |
| `zcode_docs/artifacts/ZSB-K01/type_to_callables.json` | `30c53563fa0aade45cdb272652551c1983103cc84875882f0987d9d14e8ebbf7` |
| `zcode_docs/artifacts/ZSB-K01/unmatched.json` | `93cbdadfe041aa2a486b4a069618db912270cad27ee477a689e67c0f5e5d506a` |
| `zcode_docs/artifacts/ZSB-K01/summary.json` | `a1ac4eafca4cf1c5b341fbabec3c1365eca23f852858b0280ae311d84a56c829` |

## Headline numbers

422 ZSB-J01 callables, 836 ZSB-J02 spine records; 422 joined by exact
rebuilt-key equality (all 422 J02 function-signature records are exactly
the 422 callables — verified by the join, never assumed); 0 callables
without a J02 record; 414 J02 records without a callable counterpart
(162 named types `named_type_kind_never_a_callable_kind` + 252
non-callable declarations `non_callable_declaration_without_e02_node` +
0 function-signature strays); 452 callable->type edge records / 459 site
records carried verbatim into both views (308 distinct callables, 135
distinct named types; roles element 115, parameter 150, receiver 117,
result 70 records); 150 type->type records (150 site records) preserved
out-of-scope verbatim; J02 edge totals re-proved (602 incoming records /
609 site records; 150 outgoing site records; 1110 non-XUI facts).

## Reproduce

```
zcode_docs/tools/ZSB-K01/run.sh /work/zcode-wt/K01 eb03d87ab816e15115adffad8e271519542c1aab <out-dir>
zcode_docs/tools/ZSB-K01/verify.py --repo /work/zcode-wt/K01 --mailbox eb03d87ab... --artifacts <out-dir>
zcode_docs/tools/ZSB-K01/source-check.sh /work/zcode-wt/K01 64499dfa... <out-dir>
zcode_docs/tools/ZSB-K01/gate-test.sh /work/zcode-wt/K01 eb03d87ab...
# determinism: run.sh into two fresh mktemp dirs, then cmp all four files
```

python3 stdlib only; no network; no writes outside the out-dir; inputs
are read as git blobs of the pinned mailbox commit eb03d87a, never from
a mutable working tree; tamper fixtures live only in mktemp dirs.

## Remains

None for this task. Notes for consumers: callable-side facts beyond
identity (J01 call edges, test references, facets) are NOT duplicated
here — `callable_to_types.json` records carry a
`j01_neighborhood_facts` pointer into the frozen J01 artifact;
non-XUI type references remain counts plus the J02 dossier pointer (the
J02 non_xui_references.json artifact is not a K01 input and was not
read). Type-to-type edges are navigation-relevant J02 facts preserved
verbatim in unmatched.json, out of the callable join by kind.
