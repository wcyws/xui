# ZSB-H04 receipt — Go constant-use callable navigation

- **Issue:** wcyws/xui #528 (ZSB-H04, batch #524) — Go constant-use callable
  navigation
- **Task ID:** `ZSB-H04`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no
  PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-H04-constant-uses`
- **Worktree:** `/work/zcode-wt/ZSB-H04`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):**
  `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):**
  `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-G02 and ZSB-G01 artifacts (present and
  hash-frozen at the mailbox base; nothing else consumed — no other H task,
  no G08, no live output, no mutable branch state)

## Value

One offline constant-use callable navigation bundle: every constant
declaration and every use position (resolved uses AND unresolved-dynamic
references) mapped to the enclosing callable/type declaration of the
ZSB-G01 canonical universe by exact identity, with a reverse per-callable
index. Pure mechanical join of frozen producer facts (python3 stdlib only,
no Go compilation) — no ownership, contract, provider, consumer,
correctness or architecture conclusion is drawn.

## Frozen inputs (gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-G02 | `zcode_docs/artifacts/ZSB-G02/constants.json` | `f582e07483e34c5a44f15de1fe6c646c2a77303cde7736b2443354f9b3212b5e` |
| ZSB-G02 | `zcode_docs/artifacts/ZSB-G02/unmatched.json` | `c4c18e0731b06f6ea2bdd3a0f195696573367fe0cbd73874bc3f0aa4e57dcff7` |
| ZSB-G01 | `zcode_docs/artifacts/ZSB-G01/declarations.json` | `68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2` |

Cross-base fact re-verified before the join:
`147231777d3e84e2519df8f27f4166bd506cc8be` is an ancestor of `64499df…`
(`git merge-base --is-ancestor` → true) and their diff touches only
`docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMEMBER.md` and
`docs/user/USER_DIALOGUE.md` (3 docs files; **0** production Go / Web
files), so every recorded position resolves identically at `64499df`
(proven for 100% of referenced positions below).

## Fixed rules (mechanical; no name-only joins)

- Constant declaration → ZSB-G01 const declaration on the exact tuple
  `package_path + receiver('') + name + kind='const'` AND exact
  `file`/`line`/`column` agreement; the ZSB-F13 record key of the ZSB-G01
  entry must agree with the ZSB-G02 `f13_declaration_identity` key.
- Enclosing/use-site/unresolved-site function → ZSB-G01 `func`/`method`
  declaration by canonical `package_path + receiver + name + kind` AND
  exact declaration position agreement; the identity-tuple lookup and the
  ZSB-F13 record-key lookup must select the SAME ZSB-G01 entry
  (double-checked, never name-only).
- Typed-constant type identity (ZSB-F14 canonical `package_path.Name`) →
  the ZSB-G01 declaration carrying the same `zsb_f14` record key, with
  package/name and position agreement.
- A ZSB-G02-joined identity without an exact ZSB-G01 counterpart is a hard
  stop (inconsistent frozen inputs ⇒ exit 1, no output). The joined
  package-level constants must be exactly the ZSB-G01 const universe
  (bidirectional set equality; 219 = 219).
- Everything ZSB-G02 left unmatched stays unmatched with the producer
  reason copied verbatim; each ZSB-H04 join-unmatched record points at the
  mirroring producer-unmatched record. Preserved verbatim, never rewritten:
  dynamic reference facts, scope classification and all 213 producer
  unmatched records.
- Determinism: sorted JSON keys, explicit stable array sorts (producer
  arrays in producer order), indent 2 + trailing newline; no timestamps,
  host paths, environment data or runtime versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-H04/{join.py, run.sh, gate-test.sh,
  source-check.sh, README.md}` (python3 stdlib only; no product
  dependencies)
- Artifacts (`zcode_docs/artifacts/ZSB-H04/`):
  - `constant_uses.json` (1543250 bytes) sha256
    `9db18f225ce7f65e9d84e30de6ebfeeb2ce4d94659942f4fd49d721cb4eaa193`
  - `unmatched.json` (113070 bytes) sha256
    `0893304f6f59618fcf887354a3a3f84b4dee14e47143af468ffe9d919882535e`
  - `summary.json` (6415 bytes) sha256
    `6eee7c2decd877b3830a0aad8a4495a78c1312f54864580225471f8a033321ec`

## Result facts (joined from the frozen inputs; issue minimum proof)

- constants: **227** (219 `package_level` + 8 `local`; 110 typed / 117
  untyped; 1 uses `iota` — `internal/xraymodel/ir.unvisited`,
  `uint8(iota)` inside `detectDependencyCycles`)
- constant declarations → ZSB-G01 consts: **219 joined** (bidirectional set
  equality with the 219-record ZSB-G01 const universe, hard-gated) / **8
  unmatched** (function-local, producer reason
  `function_local_constant_outside_f13_package_level_universe`)
- type identities: **102 joined** to ZSB-G01 type declarations / **8
  unmatched** (`predeclared_basic_type` 6, `external_package_type` 2) /
  117 not applicable (untyped constants)
- use sites: **433** = **410 joined** (context `func`) + **23 unmatched**
  (`var_init` 22 + `const_init` 1, reason
  `site_outside_top_level_function`)
- unresolved-dynamic sites: **166** (external 91 + universe 75) = **158
  joined** + **8 unmatched**
- enclosing callables of local constants: **8 joined**, 0 unmatched
- forward check: per-constant `facts.use_count` == emitted uses for all
  227; total 433
- reverse index: **212 distinct ZSB-G01 callables** (171 func + 41 method)
  holding **410** constant use sites + **158** dynamic reference sites +
  **8** local constant declarations; reverse sums equal the forward joined
  totals (hard-gated)
- producer unmatched records preserved verbatim: **213** (8 + 23 + 8 + 0 +
  8 + 166 across the six producer sections)
- ZSB-H04 join unmatched: 47 records (8 const declarations, 23 use sites,
  8 dynamic sites, 8 type identities, 0 enclosing callables) — every one
  mirrors a producer-unmatched record; **0 new unmatched beyond the
  producer's own** (hard-gated)
- guessed joins: none

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-H04/source-check.sh` verifies the identifier at every
recorded position (1-based byte column, non-identifier boundaries on both
sides): **1140 positions, 67 files, 0 failures** — 227 constant
declarations + 433 use sites + 166 dynamic sites + 212 reverse callable
declarations + 102 joined type declarations. Representatives (source lines
fetched from the `64499df` blobs):

| class | record | use site | enclosing ZSB-G01 callable | source line at `64499df` |
|---|---|---|---|---|
| typed | `…contracts/bundle::KindTrafficPolicy` (`bundle.Kind`, `"traffic-policy"`) | bundle.go:209:17 | `…bundle\|Bundle\|TrafficPolicy\|method` | `if c := b.find(KindTrafficPolicy); c != nil {` |
| untyped | `…contracts/bundle::SchemaVersionV1` (`untyped string`) | bundle_target.go:110:38 | `…deploy\|BundleTargetValidator\|ValidateBundleTarget\|method` | `if manifest.SchemaVersion != bundle.SchemaVersionV1 {` |
| iota | `…xraymodel/ir::unvisited` (`uint8`, value 0) | validate.go:304:9 | `…ir\|\|detectDependencyCycles\|func` | `case unvisited:` |
| dynamic | `flag.ContinueOnError` (external) | bootstrap.go:18:39 | `…cmd/xnode\|\|cmdDetect\|func` | `fs := flag.NewFlagSet("detect", flag.ContinueOnError)` |

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| tampered input on disk (uncommitted) | throwaway clone detached at `bb32a11`, one constant name byte-modified in `ZSB-G02/constants.json` | exit 1, `GATE FAIL: working-tree input … hashes to dcdb4ee1…, pinned f582e074…`, no output written |
| tampered input committed | tamper committed; join invoked with `--mailbox <tampered-commit>` from a clean tree at `bb32a11` | exit 1, `GATE FAIL: hash mismatch for …/constants.json: got dcdb4ee1…, pinned f582e074…` (pinned-blob path), no output |
| missing input | input `git rm`'d from the clone at `bb32a11` | exit 1, `GATE FAIL: working tree at mailbox commit is missing input …`, no output |
| unknown mailbox commit | `--mailbox 0000…0000` | exit 1, `GATE FAIL: mailbox commit … not found`, no output |

All clones/scratch dirs are task-private `mktemp -d` under `/tmp` with
EXIT-trap cleanup; the real worktree is never modified.

## Determinism / byte-identical proof

| run | `constant_uses.json` / `unmatched.json` / `summary.json` sha-256 |
|---|---|
| fresh isolated run A (`mktemp -d`) | `9db18f22…a193` / `0893304f…535e` / `6eee7c2d…21ec` |
| fresh isolated run B (`mktemp -d`, after run A) | identical (`cmp` PASS on all three) |
| committed artifacts | identical (`cmp` vs fresh run PASS on all three) |

## Stop condition honored

All three frozen inputs were present, parsed, and hash-identical to the
pins on disk and as `bb32a11` blobs; every ZSB-G02-joined identity found
its exact ZSB-G01 counterpart (0 lookups failed, 0 lookup disagreements);
the 219/219 const-universe set equality held; forward/reverse counts
reconciled — so no blocker was hit and every artifact was written. Had any
gate failed, `join.py` exits 1 and writes nothing (proven by the four
negative tests above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-H04/README.md
zcode_docs/tools/ZSB-H04/gate-test.sh
zcode_docs/tools/ZSB-H04/join.py
zcode_docs/tools/ZSB-H04/run.sh
zcode_docs/tools/ZSB-H04/source-check.sh
zcode_docs/artifacts/ZSB-H04/constant_uses.json
zcode_docs/artifacts/ZSB-H04/summary.json
zcode_docs/artifacts/ZSB-H04/unmatched.json
zcode_docs/receipts/ZSB-H04.md
```

`git diff --name-only bb32a11…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`, repo-root `go.mod`/`go.sum`), `.github/**`,
another task directory, or Codex HOME touched. No product dependencies
added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-H04/constant_uses.json > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H04/unmatched.json     > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H04/summary.json       > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-H04/*.json
git diff --check
git diff --name-only bb32a11bc4c29a29c67a3d7b8e388519db60f804..HEAD
zcode_docs/tools/ZSB-H04/run.sh            # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-H04/gate-test.sh      # 4 negative provenance cases, all PASS
zcode_docs/tools/ZSB-H04/source-check.sh   # 1140/1140 positions verified at 64499df, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority or currentness conclusion — the bundle states
navigation facts only. No labels changed, no PR opened/merged, nothing
pushed.

## Provenance note

The live Issue #528 body was fetched read-only via
`gh issue view 528 --repo wcyws/xui --json number,title,body,labels,state`
(no mutations) after transient network failures; the executed task matches
the frozen body (same inputs, hashes, allowlist, minimum proof and stop
conditions).
