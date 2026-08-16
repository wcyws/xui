# ZSB-I03 — Web symbol evidence dossier (exact identity navigation join)

One disposable offline navigation dossier over the three accepted Web
evidence bundles, anchored to the accepted Web navigation bundle:

| producer | artifact (frozen pin verified before any processing) |
|---|---|
| ZSB-H07 | `zcode_docs/artifacts/ZSB-H07/web_calls.json` |
| ZSB-H08 | `zcode_docs/artifacts/ZSB-H08/web_async.json` |
| ZSB-H09 | `zcode_docs/artifacts/ZSB-H09/web_props.json` |
| ZSB-G07 (anchor) | `zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json` |

Static navigation evidence only. No component quality, behavior, runtime
reachability, coverage or currentness conclusion is drawn.

## Identity model (exact only)

* **module** — repo-relative path under `web/` (normalized form
  `web/<web-relative module>`); every `normalized_module` / `normalized_key`
  field is hard-gated to the exact `web/` prefix rule.
* **symbol** — the producer's exact key string `<web-relative module>::<name>`
  (H07 `declarations[].key`, caller/callee `f10_key`, JSX local
  `target_key`, `joined_component.symbol_key`; H08 attachment keys
  `export.canonical_key` / `hook_definition|component|type.key`,
  `hooks_crossed` definition key; H09 component keys and join
  `component_key` fields). Joined by exact string equality only.
* **position** — the producer's exact position key string
  `<module>:<line>:<column>` plus the producer-declared suffixed H08
  fact-key forms (`...:method`, `...:new`, `...:setTimeout`, ...).
  Distinct anchor conventions (F10 JSX `<` anchor vs E13 tag-identifier
  anchor vs F12 attribute anchor vs F11 node-start / `await` keyword
  anchors) yield DISTINCT keys and are never merged or collapsed.
* **G07 anchor** — symbol chapters carry the verbatim G07 section records
  (`exports_local` / `exports_reexport` / `type` / `component` /
  `hook_definition`) with the identical exact key plus the E15 route keys
  linking `web/` + key. Declaration-line agreement is enforced against the
  G07 *declaring* sections; re-export records restate the identity at the
  re-export site in the index module and are anchored without a line
  comparison.

No fuzzy symbol, basename or nearest-node matching anywhere. Records with
no counterpart keep every producer fact and are listed in `unmatched.json`.

## Outputs

* `web_symbol_dossier.json` — `modules` (per repo-relative path: G07 anchor,
  module-scope records, symbol/position key inventory), `symbols` (exact
  symbol key: G07 anchor, canonical records, site record-id references),
  `positions` (exact position key: anchor convention, canonical records).
  Every H07/H08/H09 input record appears **verbatim in exactly one
  canonical slot** keyed by the producer's own exact identity;
  cross-bundle navigation is by record-id reference only.
* `unmatched.json` — unmatched/ambiguous facts preserved explicitly.
* `summary.json` — input pins, record census, exactly-once proof, anchor
  statistics, gate results.

## Gates (any failure exits 1 with NO output written)

1. **provenance** — repo is a git work tree; the pinned mailbox commit
   `4c1132bbde7e53c1d1a878986e899f23442e7c33` resolves; if the checkout
   sits exactly at it, the on-disk inputs must hash to the pins; inputs are
   extracted from the pinned mailbox blobs and must hash to the frozen
   pins (input drift).
2. **structural integrity** — declared task/source-base ids
   (`64499dfa…` for all four inputs); required sections; producer-internal
   count reconciliation (H08 fact counts, H09 bucket/join counts and the
   producer-declared identity agreement/disagreement tables); uniqueness of
   the exact key inside every record family (duplicate exact key); site-key
   self-consistency (`site_key == file:line:column`,
   `element_key == file:element_line:element_column`, route keys, H07 JSX
   joined-site column relation `G07 col == F10 col + 1`).
3. **cross-producer identity agreement** — declaration-line agreement for
   every symbol key shared by H07/H08/H09 and the G07 declaring sections;
   H08 module attachments / module records must hash-identify with the G07
   `module_facts` sha256; H07 route elements and the H08 echoed route
   identities must equal the G07 route declarations exactly.
4. **exactly-once census** — the dossier slots are re-counted against a
   fresh census of the frozen inputs (silent drop / duplicate).

Fault injection (negative gate proof only, always fails closed):
`--fault duplicate-key`, `--fault identity-disagreement`.

## Usage

```sh
./run.sh            # regenerate the committed artifacts (hashes printed)
./gate-test.sh      # 6/6 negative cases: exit 1, no output
./source-check.sh   # verify every dossier record at 64499dfa (git blobs)
```

Determinism: output depends only on the frozen input bytes; sorted JSON
keys, stable sorts, indent 2, trailing newline; two fresh runs are
byte-identical (see `zcode_docs/receipts/ZSB-I03.md`).
