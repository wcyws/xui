# ZSB-J04 — Web route and symbol evidence neighborhood (issue #570)

Deterministic python3-stdlib join of the two accepted Web artifacts

* `zcode_docs/artifacts/ZSB-I03/web_symbol_dossier.json`
* `zcode_docs/artifacts/ZSB-E15/routes.json`

into `zcode_docs/artifacts/ZSB-J04/{route_symbol_neighborhoods,navigation_sites,unmatched,summary}.json`,
connecting the frozen route declarations / route tables / Link+NavLink
navigation sites (and every other E15 route/navigation fact) with the exact
I03 module / symbol / position identities. Static navigation evidence only;
no route validity, reachability, UX, authorization, completeness or behavior
judgment; no URL resolution; the router is never executed.

Single census: every E15 record is carried as exactly one full record.
Router usage sites without an I03 position keep their canonical record in
`navigation_sites.json`; `unmatched.json` lists them as closed-shape
references only (gate 5b in `build.py` enforces the 1:1 resolution).

## Files

* `build.py` — the gated deterministic build (see its module docstring for
  the full identity model, hard gates and fault injections).
* `run.sh` — reproducer: `./run.sh [<repo>] [<mailbox>] [<out-dir>]`.
* `gate-test.sh` — negative gate proof (10 cases, all must exit 1 with no
  output).
* `source-check.sh` — verifies every carried E15 route/navigation fact
  against the frozen source base `64499dfa` git blobs.

## Bases (frozen)

* mailbox / input base: `f1bb635d31e3da06173821511014686e59c4bbea`
* read-only source base: `64499dfa7abd49c73d9ecd6303c161071d4614cb`
* earlier producer base (declared by ZSB-E15): `772d0bb93401e62d52b9eaa272c89b810f413de6`
  — ancestry, docs-only intervening diff and web/ byte-scope compatibility
  are RECOMPUTED by `build.py` on every run, never trusted.

## Input pins (sha256)

| producer | artifact | sha256 |
|---|---|---|
| ZSB-I03 | `zcode_docs/artifacts/ZSB-I03/web_symbol_dossier.json` | `cb5cd17e235a1a5547fec22411950beb730794ea142523bff4a8a3e54eaabee5` |
| ZSB-E15 | `zcode_docs/artifacts/ZSB-E15/routes.json` | `235d9cc55a7422c42dfdb9fc0b4d88f24bd71a53955a950bc52e7c1f9a188fda` |
