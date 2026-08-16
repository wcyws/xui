# ZSB-J01 tool — Go callable call/test/facet neighborhoods (exact-identity join)

One navigation neighborhood per accepted production callable (issue #566),
built on the exact ZSB-I01 canonical callable identity
`package_path|receiver|name|kind|file:line:column` as the spine. Navigation
only — no reachability, coverage, correctness, ownership or architecture
conclusion. Never a name-only or nearest-node join.

## Frozen inputs (sha256-pinned in `build.py`; any mismatch -> exit 1, no output)

| task | artifact | sha256 |
|---|---|---|
| ZSB-I01 | `zcode_docs/artifacts/ZSB-I01/callable_dossiers.json` | `d26aae3a…88c` |
| ZSB-E01 | `zcode_docs/artifacts/ZSB-E01/caller_to_callee.json` | `85c614f0…cad` |
| ZSB-E01 | `zcode_docs/artifacts/ZSB-E01/callee_to_caller.json` | `c474a68b…b49` |
| ZSB-E01 | `zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json` | `0616b555…5a5` |
| ZSB-E03 | `zcode_docs/artifacts/ZSB-E03/test_references.json` | `efd12c6f…15b` |
| ZSB-G05 | `zcode_docs/artifacts/ZSB-G05/callable_facets.json` | `a9637b0e…05d` |
| ZSB-G05 | `zcode_docs/artifacts/ZSB-G05/non_callable_sites.json` | `7ff658f7…bf2` |

## Bases

- read-only source base `64499dfa7abd49c73d9ecd6303c161071d4614cb`
  (declared by ZSB-I01 and ZSB-G05; used by `source-check.sh`);
- earlier producer base `772d0bb93401e62d52b9eaa272c89b810f413de6`
  (declared by ZSB-E01 and ZSB-E03). `scope-check.sh` RECOMPUTES the
  ancestry and proves the intervening diff is docs-only with byte-identical
  `.go` files, so the producer scans read the same bytes as the source base;
- mailbox/input base `f1bb635d31e3da06173821511014686e59c4bbea`.

## Build-time gates (all hard stops: exit 1, nothing written)

1. presence + pinned sha256 of every input (byte-exact, before parsing);
2. parse with duplicate-object-key detection (duplicate key = stop);
3. every key rebuilt from its record fields and compared: the 422 I01 spine
   keys, the G05 record keys (`pkg::name:kind` / `pkg:receiver:name:method`);
   I01 counts and per-dossier attachment bookkeeping independently recomputed;
4. E01 structural gates: unique identities, no duplicate edges,
   `outgoing_count`/`incoming_count`/`site_count` recomputed, edge kind vs
   callee kind, call-site file vs caller declaration file, synthetic
   package-init form, unresolved categories and item uniqueness;
5. forward/reverse inversion proof: identical edge key sets, identical site
   lists per edge, identical caller/callee identity sets, identical totals;
6. canonical-position conflict scan: any record sharing
   package/receiver/name/kind with an I01 callable but disagreeing on the
   declaration position is a hard stop, never a silent non-join;
7. full accounting: every E01 caller record, edge and site (forward and
   reverse), every unresolved item, every E03 declaration and reference, every
   G05 callable/facet record and non-callable site attached exactly once or
   explicitly preserved in `unmatched.json`.

`--unsafe-skip-hash-pins` exists ONLY so `gate-test.sh` can drive tampered
copies past gate 1 to exercise the deeper gates; every real run pins.

## Join rules

- neighborhood universe = the 422 ZSB-I01 accepted callables, each keyed
  exactly once; its frozen ZSB-I01 dossier is embedded verbatim;
- E01 outgoing edges attach via the exact 7-field caller identity; incoming
  edges via the exact callee identity; unresolved call facts attach via the
  producer-attributed caller identity only;
- E03 attaches via package/receiver/name/kind + declaration
  file:line:column; G05 via canonical fields + declaration position;
- synthetic package-init callers (`kind: init`, no position) and their edges
  and unresolved facts stay separate in `unmatched.json` (visible in callee
  neighborhoods only as producer-recorded reverse records);
- E03 const/type/var declarations and G05 non-callable sites stay separate;
- unresolved calls remain unresolved — no resolution, no inference.

## Scripts

- `run.sh [repo]` — rebuild the three artifacts + JSON well-formedness;
- `scope-check.sh [repo]` — base/scope verification (ancestry, docs-only
  diff, byte-identical `.go` scope, declared source bases, module path);
- `source-check.sh [repo]` — exhaustive frozen-source position checks at
  64499dfa (5789 checks: 422 declarations, 984 call sites, 1033 unresolved
  sites, 3259 test references, 91 positioned facet records);
- `gate-test.sh` — negative gates (8 cases; every one must exit 1 with no
  output written).

## Outputs (`zcode_docs/artifacts/ZSB-J01/`)

- `callable_neighborhoods.json` — 422 neighborhoods keyed by the I01 spine
  key, each with the verbatim I01 dossier, outgoing/incoming edges with
  sites, unresolved call facts, test references and runtime facets;
- `unmatched.json` — everything that does not join, verbatim, with rules;
- `summary.json` — counts, input accounting and meta.

Determinism: sorted keys, identity-sorted arrays, indent 2, trailing newline;
two fresh runs are byte-identical.
