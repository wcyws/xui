# ZSB-J02 tools — Go type dependency evidence neighborhood

Deterministic python3-stdlib join (issue #567, frozen contract) attaching the
accepted exact Go named-type dependency graph (ZSB-E02) to the ZSB-I02
declaration dossier spine.

## Inputs (pinned sha256, read as git blobs of the mailbox commit)

| task | artifact | sha256 |
| ---- | -------- | ------ |
| ZSB-I02 | `zcode_docs/artifacts/ZSB-I02/type_dossiers.json` | `4bf941b1…ef9622` |
| ZSB-E02 | `zcode_docs/artifacts/ZSB-E02/nodes.json` | `c4686ad0…c51720` |
| ZSB-E02 | `zcode_docs/artifacts/ZSB-E02/type_to_referenced.json` | `3b3ba95f…3116a3` |
| ZSB-E02 | `zcode_docs/artifacts/ZSB-E02/referenced_to_type.json` | `e1c4f7a0…b401e0` |
| ZSB-E02 | `zcode_docs/artifacts/ZSB-E02/non_xui_type_references.json` | `5076cfa3…e9fe09` |

Mailbox/input base `f1bb635d31e3da06173821511014686e59c4bbea`; read-only
source base `64499dfa7abd49c73d9ecd6303c161071d4614cb`; E02 producer source
base `772d0bb93401e62d52b9eaa272c89b810f413de6` (recomputed at build time to
be an ancestor of the source base with a docs-only intervening diff).

## Join model

* The spine is the ZSB-I02 dossier key universe (ZSB-G01 canonical
  `package_path|receiver|name|kind|file:line:column`, rebuilt from each
  dossier's own canonical block). Every E02 node key is rebuilt from its own
  identity block with the same convention and joins by exact key equality
  plus exact identity-field agreement only.
* Only E02 named-type nodes (kind in the producer-recorded named-type kind
  set: alias, basic, interface, signature, struct, map, slice, array,
  pointer, chan) are attached as neighborhoods with their outgoing/incoming
  type-reference facts. Roles and sites are copied verbatim and never
  rewritten.
* Function-signature nodes (kind func/method) join the spine but are never
  attached as neighborhoods; each stays explicit in `unmatched.json` and its
  outgoing references are carried verbatim exactly once as source endpoints
  under the referenced named types' incoming lists.
* Non-XUI type references are facts, never edges; each item is carried
  verbatim exactly once in `non_xui_references.json` grouped under its
  joined source declaration key.
* Spine declarations with no E02 node (const/var dossiers, the test-file
  interface) and any E02 node with no spine declaration stay explicit as
  absent counterparts. Nothing is guessed, dropped, closed transitively, or
  interpreted for interface satisfaction.

## Files

* `build.py` — the gated deterministic join; writes the four artifacts.
* `run.sh` — end-to-end reproducer (`run.sh [<repo> [<mailbox> [<out-dir>]]]`).
* `verify.py` — independent key/count rebuild, inversion proof and
  one-to-one accounting against the built artifacts.
* `source-check.sh` — representative frozen-source verification at the
  read-only source base (positions in range + fixed line/column samples).
* `gate-test.sh` — negative gate tests (every stop condition fires with
  exit 1 and no output; fail-closed setup — any failed
  clone/checkout/tamper/commit step aborts the harness nonzero — and each
  case asserts its intended case-specific GATE FAIL diagnostic).

## Gates (exit 1, no output on failure)

input sha256 drift; scope compatibility (ancestor + docs-only intervening
diff, recomputed); producer count fields; duplicate keys (object namespaces,
node-list identities, non-XUI facts); spine key reconstruction; identity
agreement (canonical-position conflict); missing edge endpoints; role
vocabulary; site_count == len(sites); forward/reverse edge inversion
identity; nodes.json outgoing accounting; full spine/node/edge/non-XUI
accounting.

## Determinism

Outputs depend only on the frozen input bytes: all object keys sorted,
arrays sorted by exact identity keys, indent 2, trailing newline, no
timestamps/host paths/environment data. Two fresh runs into two fresh
directories are byte-identical (proof recorded in
`zcode_docs/receipts/ZSB-J02.md`).
