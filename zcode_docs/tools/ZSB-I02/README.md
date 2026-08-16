# ZSB-I02 — Go type and construction evidence dossier (join)

Task ID `ZSB-I02` (issue wcyws/xui #553). One exact declaration-keyed
navigation dossier for accepted Go types, attaching composite-literal
construction sites (ZSB-H02), interface/method facts where applicable
(ZSB-H05) and repository provenance (ZSB-H10). Lookup data only — no
implementation, ownership or compatibility judgment; no interface
satisfaction or type ownership is ever inferred.

## Inputs (frozen pins, read as mailbox-commit git blobs)

| producer | artifact | sha256 |
|---|---|---|
| ZSB-H02 | `zcode_docs/artifacts/ZSB-H02/construction_sites.json` | `911f2a9283878b64b4cd5295bb509427df92c95c01d53015a67f5584432d5741` |
| ZSB-H05 | `zcode_docs/artifacts/ZSB-H05/interfaces.json` | `1de85218d15bdd62d5910f08f4c3edfb1c3e146830c0ff28ad5f99a43df1f64a` |
| ZSB-H05 | `zcode_docs/artifacts/ZSB-H05/methods.json` | `db95e4ecb52c61bfb74037b76fe028f63a17b5701e2892d2c5eb527c9eba0e41` |
| ZSB-H10 | `zcode_docs/artifacts/ZSB-H10/declarations_provenance.json` | `d6831da059d522972677b872b9484825be1457d8c2b07314d126b4d90109d78d` |

Mailbox base `4c1132bbde7e53c1d1a878986e899f23442e7c33`; read-only source
base for source-checks `64499dfa7abd49c73d9ecd6303c161071d4614cb`
(identical to every consumed producer's declared source base).

## Join model (exact keys only)

* Declaration key = the ZSB-G01 canonical convention
  `package_path|receiver|name|kind|file:line:column`. Every producer-recorded
  key is rebuilt from its own canonical block and byte-compared before any
  join; a mismatch is a hard stop. (ZSB-H05 interface canonical blocks record
  no `receiver` field; there the empty receiver segment is read from the
  recorded key and proven by byte-equality of the rebuilt key.)
* Spine: every ZSB-H10 `declarations` key is a dossier (836 keys). No kind
  subset is selected — which kinds "count as types" would be a product
  semantic guess, so none is made; per-kind totals are reported instead.
* Constructions (329 ZSB-H02 sites): each site record is carried verbatim
  exactly once — under its named-type dossier when ZSB-H02 joined a named
  type (291), else under its enclosing-callable dossier when ZSB-H02 joined
  a callable (35), else verbatim in `unmatched.json` (3). The other axis
  appears as a site-key reference only: 291 `as_named_type` and 314
  `as_enclosing_callable` references over 96 + 121 distinct dossiers.
* Interfaces (27 ZSB-H05 records): each is carried verbatim exactly once
  under the dossier keyed by its `record_keys.zsb_g01_declaration`
  (satisfaction pairs stay verbatim inside, never re-interpreted). Joined
  pair type sides add 64 pair-key references over 46 dossiers; the 62 type
  sides without a declaration join are preserved verbatim in `unmatched.json`.
* Methods (117 ZSB-H05 records): each is carried verbatim exactly once under
  the dossier keyed by its own method key; receiver-type dossiers receive
  method-key references only (117 references over 48 dossiers). The 79
  methods no satisfaction pair links are indexed explicitly in
  `unmatched.json` (their records keep `interface_links: []`).
* Cross-input agreement: for every shared key the kind, name, package_path,
  receiver and position must agree exactly across inputs, and the H05
  receiver/pair-side facts must equal the ZSB-H10 spine canonical — any
  disagreement is a canonical-position conflict (hard stop).

## Gates (exit 1, no output)

1. input drift — sha256 pin mismatch of any input blob at the mailbox commit;
2. duplicate key — any input object namespace parses with a
   duplicate-key-rejecting hook;
3. key reconstruction — recorded key != key rebuilt from its canonical block;
4. canonical-position conflict — same key, differing canonical facts across
   inputs (including H05 receiver-type and pair type-side facts);
5. accounting — every construction/interface/method record attached exactly
   once or explicitly unmatched (identity sums must close);
6. reference integrity — every site/method/pair reference resolves.

## Files

* `join.py` — the provenance-gated join (python3 stdlib only).
* `run.sh` — reproducer: `./run.sh [<repo>] [<mailbox>] [<out-dir>]`.
* `verify.py` — independent key/count rebuild + one-to-one accounting
  verifier (separate code path from `join.py`; 23 checks).
* `gate-test.sh` — negative tests proving gates 1-4 fire with exit 1 and no
  output (tampered-copy clones and in-process tampered bytes).
* `source-check.sh` — representative frozen-source verification at
  `64499dfa` (75 spine files, 836 line ranges, 14 fixed line-content checks
  covering named/anonymous/external constructions, no-join constructions,
  interface + method facts and an unjoined test-only pair type side).

## Outputs (deterministic; sorted keys, indent 2, trailing newline)

* `zcode_docs/artifacts/ZSB-I02/type_dossiers.json`
* `zcode_docs/artifacts/ZSB-I02/unmatched.json`
* `zcode_docs/artifacts/ZSB-I02/summary.json`

Run twice into fresh `mktemp` dirs and `cmp` the results to reproduce the
byte-identical determinism proof (see `zcode_docs/receipts/ZSB-I02.md`).
