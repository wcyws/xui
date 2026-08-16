# ZSB-I02 receipt — Go type and construction evidence dossier

- **Issue:** wcyws/xui #553 (ZSB-I02, task ID `ZSB-I02`) — Go type and
  construction evidence dossier. The live issue body was fetched and honored
  (`gh issue view 553 --json`).
- **Task ID:** `ZSB-I02`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no
  PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-I02-type-dossier`
- **Worktree:** `/work/xui-zsb-i02`
- **Mailbox base (worktree start):** `4c1132bbde7e53c1d1a878986e899f23442e7c33`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-H02, ZSB-H05 and ZSB-H10 artifacts (all four
  files present and hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline declaration-keyed navigation dossier: every one of the 836
canonical declaration keys carried by the accepted ZSB-H10 provenance lookup
becomes a dossier with its verbatim provenance, plus the exact-key
attachments the other accepted artifacts record for it — ZSB-H02
composite-literal construction sites (named-type axis and
enclosing-callable axis), ZSB-H05 interface facts (with satisfaction pairs
verbatim) and ZSB-H05 method facts (with receiver-type references). Pure
mechanical join of frozen producer facts (python3 stdlib only, no Go
compilation) — no ownership, contract, provider, consumer, satisfaction,
completeness or architecture conclusion is drawn.

## Frozen inputs (gate-verified as mailbox-commit blobs before any work)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-H02 | `zcode_docs/artifacts/ZSB-H02/construction_sites.json` | `911f2a9283878b64b4cd5295bb509427df92c95c01d53015a67f5584432d5741` |
| ZSB-H05 | `zcode_docs/artifacts/ZSB-H05/interfaces.json` | `1de85218d15bdd62d5910f08f4c3edfb1c3e146830c0ff28ad5f99a43df1f64a` |
| ZSB-H05 | `zcode_docs/artifacts/ZSB-H05/methods.json` | `db95e4ecb52c61bfb74037b76fe028f63a17b5701e2892d2c5eb527c9eba0e41` |
| ZSB-H10 | `zcode_docs/artifacts/ZSB-H10/declarations_provenance.json` | `d6831da059d522972677b872b9484825be1457d8c2b07314d126b4d90109d78d` |

All four were verified with
`git cat-file blob 4c1132bb:<path> | sha256sum` (exact pin match) and parse
as JSON. Producer-declared meta is copied verbatim into every output's
`meta.inputs` (all three producers pin source base `64499df…`; H02/H05/H10
mailbox bases recorded verbatim from their own meta blocks).

## Fixed rules (mechanical; no name/package-only joins)

- Declaration key = ZSB-G01 canonical convention
  `package_path|receiver|name|kind|file:line:column`. Every producer-recorded
  key is rebuilt from its own canonical block and byte-compared before any
  join (mismatch = hard stop). ZSB-H05 interface canonical blocks carry no
  `receiver` field; there the empty receiver segment is read from the
  recorded key itself and proven by byte-equality of the rebuilt key.
- Spine: all 836 ZSB-H10 `declarations` keys are dossiers. No kind subset is
  selected (which kinds "count as types" would be a product-semantic guess);
  per-kind totals are reported instead (struct 117, interface 27, basic 10,
  signature 7, alias 2, method 117, func 305, const 219, var 32).
- One-to-one placement: each ZSB-H02 site record, ZSB-H05 interface record
  and ZSB-H05 method record is carried verbatim exactly once (see below);
  every other appearance is a key reference only. Anonymous/external
  constructions, unjoined satisfaction-pair type sides and link-less methods
  are preserved explicitly in `unmatched.json` with verbatim evidence and a
  `carried_under` pointer; never guessed.
- Cross-input agreement gate: for every shared key, kind/name/package_path/
  receiver/position must agree exactly across inputs, and the H05
  receiver-type and pair type-side facts must equal the ZSB-H10 spine
  canonical — any disagreement = canonical-position conflict = exit 1, no
  output.
- Determinism: sorted JSON keys, stable array sorts by exact identity keys,
  indent 2 + trailing newline; no timestamps, host paths, environment data
  or runtime versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-I02/{join.py, run.sh, verify.py, gate-test.sh,
  source-check.sh, README.md}` (python3 stdlib + bash only; no product
  dependencies)
- Artifacts (all three parse with `python3 -m json.tool`):
  - `zcode_docs/artifacts/ZSB-I02/type_dossiers.json`
    sha256 `4bf941b11ba52aeffd850c431d2a059741e9138aa8bd36da1a7deee612ef9622`
  - `zcode_docs/artifacts/ZSB-I02/unmatched.json`
    sha256 `b10754b84963b5d55aa8e776bc4919c5089222f5dadb66b82f8ede4c17a978dd`
  - `zcode_docs/artifacts/ZSB-I02/summary.json`
    sha256 `f09647e669ddea361055be3800a5db37c7dc945395edc952ed187da61e73d54f`

## Result facts (joined from the frozen inputs)

- Dossier spine: **836/836** ZSB-H10 declaration keys (verbatim canonical,
  classifications, navigation, provenance, record_keys, sources per dossier).
- Constructions (reconciles to 329 ZSB-H02 site records, each carried
  exactly once): **291 under their named-type dossier** (96 distinct type
  dossiers), **35 under their enclosing-callable dossier** (anonymous/external
  types with a joined callable), **3 unmatched with no declaration join at
  all** (2 anonymous literals under package init + 1 anonymous struct inside
  a func lit, preserved verbatim). Reference axes: **291 `as_named_type`**
  and **314 `as_enclosing_callable`** site-key references (121 distinct
  callable dossiers); a site joined on both axes is carried once and
  referenced twice, never duplicated.
- Interfaces: **27/27** ZSB-H05 interface records attached verbatim under
  their `record_keys.zsb_g01_declaration` dossier (all 27 ZSB-H10
  interface-kind declarations are covered, set equality verified);
  **126 satisfaction pairs preserved verbatim** inside them; **64 joined
  type sides** add pair-key references over **46 distinct dossiers**;
  **62 type sides without a declaration join** preserved verbatim in
  `unmatched.json` (all 62 carry the producer's test-only declaration
  facts).
- Methods: **117/117** ZSB-H05 method records attached verbatim under their
  own declaration keys (set equality with the 117 ZSB-H10 method
  declarations verified); **117 receiver-type references** over **48
  distinct dossiers**; **83 interface links** inside the method records
  (38 methods linked, **79 methods without any link indexed explicitly** in
  `unmatched.json` with `carried_under` pointers).
- Unmatched index total: **182** items (3 + 38 + 62 + 79) — every item is a
  producer-recorded non-join, listed with verbatim evidence, none guessed.
- Gate results at build time: input drift 0, duplicate keys 0, key
  reconstruction failures 0, canonical-position conflicts 0, guessed joins 0,
  identity disagreements 0.
- ZSB-H10 consumption: its 1 producer-side unmatched cross-reference item
  (the `testingT` interface) points at a declaration already keyed in the
  spine; it stays verbatim in the ZSB-H10 input and is neither re-keyed nor
  double-counted (noted in `summary.json`).

## Independent rebuild and one-to-one accounting (`verify.py`, 23 checks PASS)

`zcode_docs/tools/ZSB-I02/verify.py` re-reads the four input blobs from the
mailbox commit and re-derives every join set with a separate code path (set
algebra over the producer-recorded canonical keys, no reuse of `join.py`
functions): spine key-set equality and byte-exact key rebuild for all 836
keys; verbatim H10/H02/H05 record equality inside the dossiers; each of the
329 site records carried exactly once under the placement rule; 291 + 314
reference multisets; 27 interface and 117 method attachments byte-equal to
the producer records; 117 receiver and 64 pair-side references; all four
unmatched sections rebuilt independently; summary/unmatched counts equal
the rebuild; every reference resolves. **All 23 checks PASS.**

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-I02/source-check.sh` verified from the `64499df` git
blobs (working tree never consulted): all **75 spine declaration files
exist** and all **836 recorded declaration lines are in range**, plus 14
fixed line-content checks covering the representative sample — named
construction (empty + keyed form: `cmd/xnode/bootstrap.go:69` and `:71`
`install.InitNodeConfig{…}`), its named type declaration
(`internal/node/install/bootstrap.go:20`), anonymous construction
(`cmd/xnode/bootstrap.go:142` `[]string{…}`), named-external construction
(`internal/controller/sshtransport/dial.go:131` `ssh.ClientConfig{…}`),
both no-join constructions (`internal/controller/httpapi/common/map.go:15`
anonymous map under package init; `internal/xraymodel/ir/validate.go:308`
anonymous struct inside a func lit), the interface declaration and its
interface-method fact (`internal/controller/app/controller.go:29-30`
`type HTTPServer interface` / `Start(`), a method with interface links and
its receiver type (`internal/contracts/bundle/bundle.go:33` / `:23`), a
method without links and its receiver type (`bundle.go:320` / `:307`), and
an unjoined test-only pair type side
(`internal/controller/app/controller_test.go:347`). **0 failures.**

## Negative tests (provenance gates; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| input drift (tampered copy committed) | throwaway `--no-local` clone detached at `4c1132bb`, one byte of `static_type` modified in `construction_sites.json`, committed | exit 1, `GATE FAIL: input drift for ZSB-H02 …`, no output |
| missing input | `git rm` of `declarations_provenance.json` committed in the clone | exit 1, `GATE FAIL: cannot read …`, no output |
| unknown mailbox commit | `--mailbox 0000…0000` | exit 1, `GATE FAIL: cannot read …`, no output |
| duplicate key | site key `cmd/xnode/bootstrap.go:69:10` textually duplicated inside `construction_sites` of a copy of the frozen bytes | exit-path gate fires: `GATE FAIL: duplicate key 'cmd/xnode/bootstrap.go:69:10'`, no output |
| canonical-position conflict (receiver fact) | H05 method `receiver_type_declaration.position.line` +1 (same key, differing position vs the H10 spine) | gate fires: `GATE FAIL: canonical-position conflict for ZSB-H05 method …`, no output |
| canonical-position conflict (pair type side) | joined satisfaction-pair type-side `position.line` +1 | gate fires: `GATE FAIL: canonical-position conflict for ZSB-H05 pair …`, no output |
| key-reconstruction failure | H10 canonical `kind` changed so the key no longer rebuilds | gate fires: `GATE FAIL: key reconstruction mismatch …`, no output |

Cases 1-3 run `join.py` end-to-end and assert the out-dir stays empty;
cases 4-7 drive the gate code paths directly on tampered copies of the
real frozen bytes (end-to-end, the sha256 pins fire first — exactly what
case 1 proves). All clones/scratch dirs are task-private `mktemp -d` under
`/tmp` with EXIT-trap cleanup; the real worktree is never modified.

## Determinism / byte-identical proof

| run | result |
|---|---|
| fresh isolated run A (`mktemp -d`, from the worktree repo) | sha256s `4bf941b1…` / `b10754b8…` / `f09647e6…` |
| fresh isolated run B (`mktemp -d`, after A) | identical (`cmp` PASS) |
| fresh run from a plain `git clone --no-local` checkout at `4c1132bb` | identical (`cmp` PASS) |
| committed artifacts | identical (`cmp` vs run A PASS) |

## Stop condition honored

All four frozen inputs were present, parsed and hash-identical to the pins
as `4c1132bb` blobs; all 836 spine keys and every H02/H05 reference key
rebuilt byte-exactly; every shared key agreed exactly across inputs (0
canonical-position conflicts); every construction, interface and method
record is attached exactly once or explicitly unmatched (identity sums
close) — so no blocker was hit and every artifact was written. Had any gate
failed, `join.py` exits 1 and writes nothing (proven by the seven negative
tests above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-I02/README.md
zcode_docs/tools/ZSB-I02/gate-test.sh
zcode_docs/tools/ZSB-I02/join.py
zcode_docs/tools/ZSB-I02/run.sh
zcode_docs/tools/ZSB-I02/source-check.sh
zcode_docs/tools/ZSB-I02/verify.py
zcode_docs/artifacts/ZSB-I02/type_dossiers.json
zcode_docs/artifacts/ZSB-I02/unmatched.json
zcode_docs/artifacts/ZSB-I02/summary.json
zcode_docs/receipts/ZSB-I02.md
```

`git diff --name-only 4c1132bb…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code, `.github/**`, another task
directory or any `zcode_docs` path outside the allowlist touched. No
product dependencies added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-I02/type_dossiers.json > /dev/null
python3 -m json.tool zcode_docs/artifacts/ZSB-I02/unmatched.json       > /dev/null
python3 -m json.tool zcode_docs/artifacts/ZSB-I02/summary.json        > /dev/null
sha256sum zcode_docs/artifacts/ZSB-I02/*.json
git diff --check
git diff --name-only 4c1132bbde7e53c1d1a878986e899f23442e7c33..HEAD
zcode_docs/tools/ZSB-I02/run.sh            # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-I02/verify.py --repo . --mailbox 4c1132bbde7e53c1d1a878986e899f23442e7c33 --artifacts zcode_docs/artifacts/ZSB-I02
zcode_docs/tools/ZSB-I02/gate-test.sh      # 7 negative provenance cases, all PASS
zcode_docs/tools/ZSB-I02/source-check.sh   # 75 files + 836 line ranges + 14 line checks at 64499df, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, another
task directory or Codex HOME/config/auth. No architecture, ownership,
schema, migration, contract, provider/consumer readiness,
product-completion, security, compliance, legal, coverage, dead-code,
quality, priority or currentness conclusion — the dossier states navigation
facts only. No labels changed, no PR opened/merged, nothing pushed.
