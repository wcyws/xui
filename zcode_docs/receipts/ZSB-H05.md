# ZSB-H05 receipt — Go interface method signature navigation (exact-identity join)

- **Issue:** wcyws/xui #529 (ZSB-H05) — Go interface method signature navigation
- **Task ID:** `ZSB-H05`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-H05-interface-methods`
- **Worktree:** `/work/zcode-wt/ZSB-H05`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-G03, ZSB-F06 and ZSB-G01 artifacts (all present
  and hash-frozen at the mailbox base; nothing else consumed — no other H
  task, no G08, no live output, no mutable branch state)

## Value

One offline interface-method navigation bundle joining interface
declarations, method identities, concrete implementation declarations and
signatures exactly: 27 ZSB-G03 interface records joined to ZSB-G01
interface declarations on exact identity (package + name + exact
file/line/column), 126 ZSB-G03 satisfaction pairs with their concrete type
sides resolved to ZSB-G01 declarations only on exact (package, name)
identity, 117 ZSB-F06 method identities joined to ZSB-G01 on the full
seven-field canonical identity with complete signature facts and
mechanical interface links. Pure mechanical join of frozen producer facts
(python3 stdlib only, no Go compilation) — no substitutability,
satisfaction, completeness, coverage or architecture conclusion is drawn.

## Frozen inputs (all gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-G03 | `zcode_docs/artifacts/ZSB-G03/interfaces.json` | `69e727096d2175051c730a7a4a2df3c4a004f94af0edd0b6ee4bdd77b96fd33c` |
| ZSB-G03 | `zcode_docs/artifacts/ZSB-G03/test_only.json` | `4989cd61fba2a1b323d8436cbe56e326441de28335c8f6ea7add50c4b9f55ee6` |
| ZSB-F06 | `zcode_docs/artifacts/ZSB-F06/callables.json` | `d9654ca40e3ab62e4edc3c75bd5e590b071b54668b21016c56520a2a236c8987` |
| ZSB-G01 | `zcode_docs/artifacts/ZSB-G01/declarations.json` | `68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2` |

Cross-base fact (verified live before the join, recorded verbatim in every
artifact `meta.cross_base_verification`):

```
git merge-base --is-ancestor 147231777d3e84e2519df8f27f4166bd506cc8be 64499dfa…  # exit 0
git diff --name-only 147231777d3e84e2519df8f27f4166bd506cc8be 64499dfa…
  docs/core/STATUS.md
  docs/user/SUPERVISOR_REMINDER.md
  docs/user/USER_DIALOGUE.md
```

No production Go or frozen Web file differs between the bases, so every
producer-recorded position resolves identically at `64499df` (proven for
100% of recorded positions below).

## Fixed rules (mechanical; no name-only joins, no fallbacks)

- Interface join = exact identity: `package_path` + `name` AND exact
  file/line/column agreement with the ZSB-G01 interface declaration;
  position disagreement at equal package+name = hard stop (exit 1, no
  output).
- Method join = full seven-field canonical identity
  (`package_path|receiver|name|kind|file:line:column`); a miss is an
  explicit unmatched record, never a fallback.
- Satisfaction pair type side resolves to a ZSB-G01 declaration only on
  exact (`package_path`, `name`) identity among empty-receiver
  declarations; 0 candidates = explicit unmatched; >1 candidate = hard
  stop.
- Interface-side method identities are preserved ONLY where the frozen
  inputs carry them (test-only-context pairs, ZSB-F14 implemented_by items
  inside ZSB-G03/test_only.json, verbatim `required`/`provided` lists);
  they are NEVER inferred for production-context pairs — all 63 are listed
  explicitly in `unmatched.json`.
- Interface links restate ZSB-G03 pairs mechanically (pair type side ==
  method receiver identity); no substitutability claim.
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2 +
  trailing newline; no timestamps, host paths, environment data or runtime
  versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-H05/{join.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts (`zcode_docs/artifacts/ZSB-H05/`):
  - `interfaces.json` sha256 `1de85218d15bdd62d5910f08f4c3edfb1c3e146830c0ff28ad5f99a43df1f64a`
  - `methods.json` sha256 `db95e4ecb52c61bfb74037b76fe028f63a17b5701e2892d2c5eb527c9eba0e41`
  - `unmatched.json` sha256 `dc2c92a0245be3aa6a9e23102257eb847441b65cf87e662d48f3099c9d8ca719`
  - `summary.json` sha256 `6a2ffe6b8eeb88b2e7cca431aa0cca6562508b7bd262047b91bf7c6c844f70de`

## Result facts (joined from the frozen inputs)

- interfaces keyed: **27** (26 production + 1 test-only
  `internal/node/install.testingT`), all joined to a ZSB-G01 interface
  declaration on exact identity, **0 position disagreements**
- satisfaction pairs: **126** = 63 production-context + 63 test-only-context
  (reconciled with ZSB-G03 `counts.pairs_total` = 126; the test-only
  `testingT` pair arrives from `test_only.json` under the recomputed
  statistic model)
- pair type sides: **64** resolved to a ZSB-G01 declaration on exact
  identity (31 interface, 29 struct, 4 basic kind); **62** unresolved —
  every one a test-only-context type declared in a `*_test.go` file (all
  62 recorded with their verbatim ZSB-G03 declaration position, e.g.
  `internal/controller/app/controller_test.go:347 type buildControllerServer struct`)
- methods keyed: **117** (receiver form: 73 pointer, 44 value; 7 with
  generic receiver type params, e.g. `Result[T]`), 117/117 joined to
  ZSB-G01 on the full canonical identity; 48/48 receiver types resolved to
  a ZSB-G01 type declaration (46 struct, 2 basic)
- interface links: **38** methods carry **83** (method, pair) links;
  **79** methods have no link and are listed explicitly
- interface-side method identities: preserved verbatim for **63/63**
  test-only-context pairs (`required` + `provided` lists, ZSB-F14
  renderings); **63** production-context pairs listed explicitly as having
  no interface-side method identity list in any frozen input (counts only)
- reconciliation (recorded in `summary.json`, recomputed by the tool):
  ZSB-G03 27/27 interface records, 126/126 pairs; ZSB-F06 422/422 callable
  records (117 keyed methods + 305 funcs accounted out of method scope,
  0 without a ZSB-G01 declaration); ZSB-G01 836 declarations with 27 + 117
  + 64 joined/referenced (no completeness claim about the rest)
- duplicate keys: **0**; guessed joins: **0**

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-H05/source-check.sh` verifies the cross-base fact
live, fetches each referenced file once from the `64499df` git blobs and
checks **630 identifier positions + 117 method receiver-form lines + 62
test-only type declaration lines across 93 files: 0 failures**. Every
method's pointer/value (and generic) receiver form is checked against the
source line shape (`func (r *T) M` / `func (r T) M` / `func (r T[X]) M`).
Representative entries (printed by the tool):

| category | identity (abridged) | position | source line at `64499df` |
|---|---|---|---|
| embedded interface (explicit=1 expanded=2 embedded=1) | `controller/credentials.CredentialUpdaterRepository` | `internal/controller/credentials/update.go:31` | `type CredentialUpdaterRepository interface {` |
| pointer receiver method | `contracts/bundle\|ApplyResult\|AddStage` | `internal/contracts/bundle/bundle.go:320:23` | `func (r *ApplyResult) AddStage(s StageResult) *ApplyResult {` |
| value receiver method | `contracts/bundle\|Slot\|String` | `internal/contracts/bundle/bundle.go:33:15` | `func (s Slot) String() string { return string(s) }` |
| generic value receiver method | `contracts/result\|Result\|Err` | `internal/contracts/result/result.go:70:20` | `func (r Result[T]) Err() error {` |
| interface-valued pair type side | `app\|HTTPServer\|app\|HTTPServer\|value` | `internal/controller/app/controller.go:29:6` | `type HTTPServer interface {` |
| test-only interface | `node/install.testingT` (test_only=true) | `internal/node/install/fakes_test.go:145:6` | `type testingT interface {` |
| test-only fake type side | `app\|HTTPServer\|app\|buildControllerServer\|pointer` | `internal/controller/app/controller_test.go:347` | `type buildControllerServer struct {` |

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| tampered input on disk (uncommitted) | throwaway clone detached at `bb32a11`, interface name byte-modified in `interfaces.json` | exit 1, `GATE FAIL: working-tree input … hashes to f88b7338…, pinned 69e72709…`, no output written |
| tampered input committed | tamper committed; join invoked with `--mailbox <tampered-commit>` from a clean tree at `bb32a11` | exit 1, `GATE FAIL: hash mismatch for …/interfaces.json: got f88b7338…, pinned 69e72709…` (pinned-blob path), no output |
| missing input | input `git rm`'d from the clone at `bb32a11` | exit 1, `GATE FAIL: working tree at mailbox commit is missing input …`, no output |
| unknown mailbox commit | `--mailbox 0000…0000` | exit 1, `GATE FAIL: mailbox commit … not found`, no output |

All clones/scratch dirs are task-private `mktemp -d` under `/tmp` with
EXIT-trap cleanup; the real worktree is never modified.

## Determinism / byte-identical proof

| run | result |
|---|---|
| fresh isolated run A (`mktemp -d`) | 4 artifacts, sha256s as listed above |
| fresh isolated run B (`mktemp -d`, after run A) | identical (`cmp` PASS, all 4) |
| fresh run from a plain `git clone --no-local` checkout at `bb32a11` (`--repo` = the clone) | identical (`cmp` PASS, all 4) |
| committed artifacts | identical (`cmp` vs run A PASS, all 4) |

## Stop condition honored

All four frozen inputs were present, parsed, and hash-identical to the pins
on disk and as `bb32a11` blobs; the pair universe (126) reconciles with
ZSB-G03 `counts.pairs_total`; every join used exact stable identities with
0 position disagreements, 0 ambiguous candidates and 0 duplicate keys — so
no blocker was hit and every artifact was written. Had any gate failed,
`join.py` exits 1 and writes nothing (proven by the four negative tests).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-H05/README.md
zcode_docs/tools/ZSB-H05/gate-test.sh
zcode_docs/tools/ZSB-H05/join.py
zcode_docs/tools/ZSB-H05/run.sh
zcode_docs/tools/ZSB-H05/source-check.sh
zcode_docs/artifacts/ZSB-H05/interfaces.json
zcode_docs/artifacts/ZSB-H05/methods.json
zcode_docs/artifacts/ZSB-H05/unmatched.json
zcode_docs/artifacts/ZSB-H05/summary.json
zcode_docs/receipts/ZSB-H05.md
```

`git diff --name-only bb32a11…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`, repo-root `go.mod`/`go.sum`), `.github/**`,
another task directory, or Codex HOME/config/auth touched. No product
dependencies added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-H05/interfaces.json  > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H05/methods.json     > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H05/unmatched.json   > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H05/summary.json     > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-H05/*.json
git diff --check
git diff --name-only bb32a11bc4c29a29c67a3d7b8e388519db60f804..HEAD
zcode_docs/tools/ZSB-H05/run.sh          # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-H05/gate-test.sh    # 4 negative provenance cases, all PASS
zcode_docs/tools/ZSB-H05/source-check.sh <repo-with-64499df> \
    64499dfa7abd49c73d9ecd6303c161071d4614cb zcode_docs/artifacts/ZSB-H05
    # cross-base fact + 630 positions + 117 receiver-form lines + 62
    # test-only declarations, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority or currentness conclusion — and explicitly no
substitutability or completeness claim — the bundle states navigation
facts only. No labels changed, no PR opened/merged, nothing pushed.
