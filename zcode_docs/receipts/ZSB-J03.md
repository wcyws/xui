# ZSB-J03 receipt — Go test topology to production-reference navigation

- **Issue:** wcyws/xui #568 (ZSB-J03)
- **Task ID:** `ZSB-J03`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, nothing pushed, no `gh` mutations)
- **Branch:** `zcode/ZSB-J03-test-reference-nav` (worktree `/work/zsb-j03`)
- **Mailbox base (worktree HEAD / PR target `zcode/docs-mirror`):** `f1bb635d31e3da06173821511014686e59c4bbea`
- **Read-only frozen SOURCE base (analyzed):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** none; dependencies: accepted ZSB-E03, ZSB-E11, ZSB-H06 artifacts (present and hash-frozen at the mailbox base; nothing else consumed)

## Value

One disposable offline navigation bundle connecting every ZSB-E03
production-symbol test reference site to its producer-recorded top-level
test/helper enclosure, preserving ZSB-H06 test/helper lifecycle facts and
ZSB-E11 nested Run/Fuzz topology verbatim. Navigation facts only — no
coverage, adequacy, causality, behavior, quality or completeness claim.

## Frozen inputs (pins verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (verified) |
|---|---|---|
| ZSB-E03 | `zcode_docs/artifacts/ZSB-E03/test_references.json` | `efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b` |
| ZSB-E11 | `zcode_docs/artifacts/ZSB-E11/test_topology.json` | `63f2e7819d46445ea75f584086dc77a56a0adb200e16b749deb759cdea003c59` |
| ZSB-H06 | `zcode_docs/artifacts/ZSB-H06/tests.json` | `3632805073da9f55fb4b69f98f278964209d2940cfa184b3aeb223b7b868df37` |
| ZSB-H06 | `zcode_docs/artifacts/ZSB-H06/helpers.json` | `b5b2b29b6af5317fac76570436333ac14b4198e9f71e6987163db86ae744e798` |

Cross-base facts (Issue #568, **recomputed by the tool, not trusted**): the
earlier producer base `772d0bb93401e62d52b9eaa272c89b810f413de6` (E03/E11)
is an ancestor of the frozen source base `64499df…`; the intervening diff
touches only 3 `docs/*.md` files (`docs/core/STATUS.md`,
`docs/user/SUPERVISOR_REMINDER.md`, `docs/user/USER_DIALOGUE.md`); the
70-file `*_test.go` scope is byte-identical at both bases; the scoped hash
(recipe `relpath\n<file-sha256>\n`) equals `5e0adc44…` at both bases and in
the E03 and E11 meta; all 70 E11 per-file input hashes equal the `64499df`
blobs. H06 tests/helpers declare source base `64499df…` directly.

## Join rule (exact identity only; never name-only, never proximity)

A ZSB-E03 reference joins an enclosure iff: (a) exact repo path within the
frozen 70-file scope; (b) test package identity re-derived from the frozen
source package clause (module+dir [+ `_test`]) agreeing with the reference
and the enclosure record; (c) enclosing function name/kind agreeing with
the unique top-level declaration whose **byte-exact extent** (comments,
strings, raw strings, rune literals masked; extents never overlap) contains
the recorded reference position; (d) declared-name token position equal to
the enclosure record's recorded position. Same-name methods in one file
(e.g. two `Get` funcs on different receivers) are disambiguated ONLY by
this source identity. References are NEVER attributed to subtests: E03
records only the top-level enclosure and no producer records a
per-reference subtest chain; nested Run/Fuzz facts remain verbatim
navigation children of their top-level entrypoint enclosure.

## Outputs (allowlist only; python3 stdlib; deterministic)

- Tool: `zcode_docs/tools/ZSB-J03/{build.py, run.sh, gate-test.sh, README.md}`
  (`build.py` sha256 `4db56978fbea78edc2d7599d9a6da29021621b52bd94163c75498b46c73936c6`)

| artifact | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-J03/test_reference_neighborhoods.json` | 4586747 | `7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858` |
| `artifacts/ZSB-J03/helper_reference_neighborhoods.json` | 980268 | `32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80` |
| `artifacts/ZSB-J03/unmatched.json` | 280525 | `8a0df89c2ec2f2846c75cb127769a1f6dfb62815988fdbef9df0bcce5df78bea` |
| `artifacts/ZSB-J03/summary.json` | 6179 | `bcdf12b407c642884cfc144ff53a115c847682fe55b345a1c05c3fed83eb8583` |

## Result facts (all gate-enforced)

- **Exact partition of all 3259 E03 references:** 2848 joined to entrypoint
  enclosures + 257 joined to ZSB-H06 helper enclosures + 154 unmatched =
  3259 (nothing dropped, nothing double-counted; every reference identity
  `(file,line,column)` unique).
- **Unmatched (explicit, evidence per record):** 30
  `package_top_level_enclosure` (position inside no top-level function
  extent, verified byte-exact at `64499df`) + 124
  `helper_enclosure_not_producer_recorded` (unique source-proven helper
  identity incl. same-name-method disambiguation; E11 publishes helper
  counts only (351), H06 enumerates 145 lifecycle-bearing helpers).
- **Entrypoints:** 418 neighborhoods (408 test + 10 example; 258 internal /
  160 external test packages); 415 with ≥1 production reference, 3 with 0;
  E11 ≡ H06 ≡ independent source rebuild on identity, positions, kinds,
  package identity, signature fields and per-entrypoint run-site counts.
- **Run/Fuzz children:** all 132 E11 sites attached exactly once to their
  lexical entrypoint enclosure (== producer attribution singleton),
  verbatim producer facts (nesting paths, dynamic names, range loops); the
  1 non-testing `Run` call (`cmd/xnode/cli_test.go:249`) is position-checked
  and accounted, never a child; 0 unresolved facts.
- **Helpers:** all 145 H06 helper records accounted once (77 with
  references, 68 with 0); H06 lifecycle/helper facts preserved verbatim.
- **Independent source rebuild:** 70 files parsed (39 internal / 31
  external package clauses), 769 top-level functions = 418 entrypoints +
  351 helpers — equal to the E11 meta and H06 `helper_model` anchors.
- **Exhaustive position checks at `64499df` (0 failures):** 3259 reference
  identifier positions + 3259 extent attributions, 418 entrypoint
  declared-name positions, 145 helper declared-name positions, 132 run-site
  selector positions (`…\.Run|Fuzz(`), 1 non-testing call position;
  package-identity agreement for every file and every reference
  (test_package, test_kind, package_under_test derivations).

## Negative gates (`gate-test.sh`, 14/14 PASS: exit 1, no output, message match)

not-git; wrong mailbox (`blob missing at`); tampered input digest; dirty
worktree at mailbox HEAD; E03 meta count drift (silent drop); duplicate
E03 reference identity; reference path outside the frozen scope; package
derivation conflict; enclosure identity disagreement (name tamper);
subtest-name join attempt (`enclosing_function` set to a `t.Run` literal —
rejected, never joined by proximity); unattributable position (non-PTL
reference moved to a package-top-level site); E11 entrypoint position drift
(H06/E11 disagreement); H06 helper position drift; E11 run-site position
drift. All throwaway clones are task-private `mktemp -d` with EXIT-trap
cleanup; the real worktree is never modified.

## Determinism / byte-identical proof

Two fresh isolated runs (`mktemp -d`) plus the committed artifacts:
`cmp` identical for all four files across all three copies; sha256s as in
the table above (stable sorted keys, explicit array sorts, indent 2 +
trailing newline; no timestamps, host paths, environment data).

## Stop conditions honored

No hash/scope drift, no duplicate or ambiguous enclosure identity, no
package derivation conflict, no topology disagreement, no silent drop, no
subtest-ownership inference — no blocker hit; every artifact written. Had
any gate failed, `build.py` exits 1 and writes nothing (proven by the 14
negative cases).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-J03/README.md
zcode_docs/tools/ZSB-J03/build.py
zcode_docs/tools/ZSB-J03/gate-test.sh
zcode_docs/tools/ZSB-J03/run.sh
zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json
zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json
zcode_docs/artifacts/ZSB-J03/unmatched.json
zcode_docs/artifacts/ZSB-J03/summary.json
zcode_docs/receipts/ZSB-J03.md
```

`git diff --name-only f1bb635d…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, `.github/**`, product code, other task
directories, other worktrees, or Codex HOME touched. No product
dependencies added.

## Verification commands (re-runnable)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-J03/*.json > /dev/null  # parse
zcode_docs/tools/ZSB-J03/run.sh          # regenerates committed artifacts (same sha256s)
zcode_docs/tools/ZSB-J03/gate-test.sh    # 14 negative cases, all PASS
sha256sum zcode_docs/artifacts/ZSB-J03/*.json
git diff --check
git diff --name-only f1bb635d31e3da06173821511014686e59c4bbea..HEAD
```
