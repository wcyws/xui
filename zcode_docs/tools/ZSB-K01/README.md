# ZSB-K01 tool — Go callable <-> type-signature cross-neighborhood (exact-identity join)

Cross-navigation between the two accepted J neighborhoods on the one
identity both sides share: the exact canonical declaration key
`package_path|receiver|name|kind|file:line:column` (issue #578, batch K).
Navigation only — no transitive closure, no interface-satisfaction or
compatibility inference, no layering/ownership/coverage/architecture
conclusion. Never a name-only, package-only, kind-loose or fuzzy join.

## Frozen inputs (sha256-pinned in `build.py`; any mismatch -> exit 1, no output)

| task | artifact | sha256 |
|---|---|---|
| ZSB-J01 | `zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json` | `8d079394…133` |
| ZSB-J02 | `zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json` | `7ff1c774…847` |
| ZSB-J02 | `zcode_docs/artifacts/ZSB-J02/unmatched.json` | `4e641357…585` |

Inputs are read as git blobs of the mailbox commit `eb03d87a`, never from
a mutable working tree.

## Bases

- mailbox/input base `eb03d87ab816e15115adffad8e271519542c1aab` (this
  task's HEAD; both inputs are committed in it at the pinned hashes);
- read-only source base `64499dfa7abd49c73d9ecd6303c161071d4614cb`
  (declared by BOTH inputs in their own meta; used by
  `source-check.sh`); the J producers' own mailbox base
  `f1bb635d…` is recorded verbatim in the output inputs block.

## Build-time gates (all hard stops: exit 1, nothing written)

1. presence + pinned sha256 of every input blob (before parsing);
2. parse with duplicate-object-key detection; duplicate
   (source, target, role) incoming edge records are a separate stop;
3. provenance: task ids, generators, source bases and producer mailbox
   bases must be declared exactly as frozen;
4. every key rebuilt from its record's own fields and compared: the 422
   J01 callable keys, the 836 J02 spine keys, and every edge
   source/referenced key (parsed and resolved to a spine record);
5. counts drift: every input-declared count block must equal the
   independent rebuild (J01 spine counts; J02 spine/attachment/site-edge/
   non-XUI counts; J02 unmatched ledger counts);
6. status/kind model: e02_join statuses must agree with kinds, list
   presence, node_kind, non-XUI count presence and per-record site counts
   (function-signature outgoing sums recovered from the incoming lists;
   type->type dual-view byte-equality re-proved);
7. cross-file identity agreement: the J02 unmatched ledger key sets must
   equal the spine status sets, with agreeing per-record facts;
8. canonical-position conflict scan: a same-4-field identity
   (package/receiver/name/kind) with a different declaration position
   across the two sides is a hard stop, never a silent non-join;
9. role/site sanity: site_count == len(sites), unique well-formed sites,
   roles in the frozen vocabulary; a referenced key of kind func/method
   (a callable where only a type may appear) is an ambiguous identity;
10. full accounting: joined + unmatched == totals on both sides; every
    callable-sourced edge record carried exactly once per view with an
    inversion proof; type->type edges preserved verbatim exactly once.

## Join rules

- callable side = the 422 ZSB-J01 accepted callables (kinds func/method),
  each keyed exactly once; type/signature side = the 836-key ZSB-J02
  spine (422 function-signature records, 162 named-type records, 252
  non-callable records without an E02 node);
- a J02 record attaches to a J01 callable only when package, receiver,
  name, kind AND declaration position agree exactly — which, given the
  frozen bases, joins all 422 function-signature records to all 422
  callables (verified, never assumed: both non-join directions stay
  explicit and machine-readable in `unmatched.json`);
- cross edges: the only verbatim callable->type evidence in the frozen
  inputs is an `incoming_type_references` entry under a named type whose
  `source_declaration_key` is the callable. Every such entry with an
  exactly-joined source is carried verbatim (role, site_count, sites
  byte-preserved: parameter/result/receiver/element roles with their
  sites) into BOTH output views, which are inversion-proven identical;
- named-type-to-named-type edges are outside the callable cross-join by
  kind: preserved verbatim in `unmatched.json`, never re-attached
  transitively; named types and non-callable declarations are explicit
  non-joins with reasons (`named_type_kind_never_a_callable_kind`,
  `non_callable_declaration_without_e02_node`), never judged.

## Scripts

- `run.sh [repo] [mailbox] [out-dir]` — clean build + sha256 + JSON
  well-formedness + independent verify + frozen-source checks;
- `verify.py --repo --mailbox --artifacts` — independent re-verification
  (25 checks: pin re-verification, key-universe rebuilds, join set
  algebra, three-way edge inversion, verbatim payloads, unmatched and
  counts rebuilds, canonical serialization);
- `source-check.sh [repo] [source-base] [artifacts]` — representative
  frozen-source position checks at 64499dfa (75 files / 2066 recorded
  lines in range + 12 fixed line/column samples);
- `gate-test.sh [repo] [mailbox]` — negative gates (15 cases incl. wrong
  hash, missing input, unknown commit, duplicate/dropped record,
  ambiguous identity, silent drop, role/endpoint/ledger drift; every one
  must exit 1 with no output; fail-closed `set -euo pipefail` harness).

## Outputs (`zcode_docs/artifacts/ZSB-K01/`)

- `callable_to_types.json` — 422 joined callables; each with its J01
  canonical block verbatim, the joined J02 function-signature facts
  (`e02_join`, `non_xui_reference_count`, dossier pointer) verbatim and
  the outgoing type references in the exact J02 outgoing-record shape
  (`referenced_declaration_key`, `role`, `site_count`, `sites`);
- `type_to_callables.json` — 162 named types; each with its J02
  canonical block verbatim and the verbatim incoming records of its
  exactly-joined callable sources;
- `unmatched.json` — callables without a J02 record (0), J02 records
  without a callable counterpart (414, with per-record machine-readable
  reasons) and the 150 preserved type->type edge records;
- `summary.json` — join reconciliation, edge accounting and meta
  (identity model, inputs with sha256, bases, determinism).

Determinism: sorted keys, identity-sorted arrays, indent 2, trailing
newline, UTF-8 unescaped (the ZSB-J01 artifact serialization
convention); two fresh runs are byte-identical.

## Headline numbers

422 J01 callables joined to 422 J02 function-signature records (0
non-joins on the callable side); 414 J02 records without a callable
counterpart (162 named types + 252 non-callable declarations); 452
callable->type edge records / 459 site records carried verbatim into
both views (308 distinct callables, 135 distinct named types; roles
element/parameter/receiver/result); 150 type->type records preserved
out-of-scope; J02 edge totals re-proved (602 incoming records / 609
site records, 150 outgoing site records).
