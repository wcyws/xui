# ZSB-I01 receipt — Go callable evidence dossier (exact canonical-identity join)

- **Issue:** wcyws/xui #552 (ZSB-I01) — Go callable evidence dossier
- **Task ID:** `ZSB-I01`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-I01-callable-dossier`
- **Worktree:** `/work/xui-zsb-i01`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `4c1132bbde7e53c1d1a878986e899f23442e7c33`
- **Read-only source base (frozen contract, spot checks only):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-H01, ZSB-H03, ZSB-H04 and ZSB-H10 artifacts
  (all four present and hash-frozen at the mailbox base; nothing else consumed)

## Value

One exact-identity navigation dossier per accepted production callable: the
422 ZSB-H01 callables, each bringing together its frozen signature, its
attached ZSB-H03 mechanical error observations, its ZSB-H04 constant-use /
dynamic-reference facts and its ZSB-H10 declaration repository provenance.
Keyed ONLY by the exact canonical callable identity
`package_path|receiver|name|kind|file:line:column` already present in the
inputs. Navigation only — no API, correctness, coverage, ownership or
architecture conclusion; no quality or completeness claim. Producer facts are
preserved verbatim or by explicit exact-key reference; every non-join is kept
in `unmatched.json`; never a name-only or nearest-location join.

## Frozen inputs (hash gate-verified on disk before any processing)

| producer | artifact | sha256 (issue #552 pin, verified) |
|---|---|---|
| ZSB-H01 | `zcode_docs/artifacts/ZSB-H01/callable_signatures.json` | `6f15e3b79e633611ad2fababfc0d107a9363c137b30ba6438c94eababd0feb61` |
| ZSB-H03 | `zcode_docs/artifacts/ZSB-H03/error_sites.json` | `69b5c3c49f85864bdf22ffa09ed715961ed6ac9561d5ca01df15a82de835ad25` |
| ZSB-H04 | `zcode_docs/artifacts/ZSB-H04/constant_uses.json` | `9db18f225ce7f65e9d84e30de6ebfeeb2ce4d94659942f4fd49d721cb4eaa193` |
| ZSB-H10 | `zcode_docs/artifacts/ZSB-H10/declarations_provenance.json` | `d6831da059d522972677b872b9484825be1457d8c2b07314d126b4d90109d78d` |

## Fixed rules (mechanical; no name-only joins)

- Dossier universe = the **422 ZSB-H01 accepted callables** (func 305,
  method 117), each keyed exactly once by its exact canonical identity.
- ZSB-H03: a site attaches ONLY via its `enclosing_callable.canonical_key`
  (67 sites -> 35 callables); the producer enclosing identity must agree
  field-by-field with the ZSB-H01 canonical at that key.
- ZSB-H04: a callable record attaches via its canonical key (212/212);
  a local constant declaration attaches via its producer-recorded enclosing
  `g01_canonical_key` (8/8); an unresolved dynamic site attaches via its
  producer-recorded callable join (158/166); package-level constant
  declarations (219) cannot be enclosed by a callable by construction and are
  preserved verbatim in `unmatched.json`.
- ZSB-H10: provenance attaches via the canonical declaration key; the 422
  callable-kind keys are gate-proven IDENTICAL as a set to the ZSB-H01
  universe; the 414 non-callable declarations go to `unmatched.json` verbatim.
- Duplicate canonical key (parse-time detection), canonical-field/key rebuild
  mismatch, cross-input identity disagreement, declared-count disagreement and
  any unaccounted input record are hard stops: exit 1, no output written.
- Determinism: sorted JSON keys, stable array sorts, indent 2 + trailing
  newline; no timestamps, host paths, environment data or runtime versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-I01/{join.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts:
  - `zcode_docs/artifacts/ZSB-I01/callable_dossiers.json`
    sha256 `d26aae3a1c60c3bf871e0749208eac5307287c3fea443c0e225eb0879ff2088c`
  - `zcode_docs/artifacts/ZSB-I01/unmatched.json`
    sha256 `52a84ead6102082a36f9c78f068767e779cb0d760936513c6108b8f766fb0722`
  - `zcode_docs/artifacts/ZSB-I01/summary.json`
    sha256 `bf27132a298385c89fd2c28621aa535b7c6116358ade8b46ad7fa5991380ec53`

## Result facts (joined from the frozen inputs; all recomputed by the tool)

- dossiers keyed: **422** (func 305, method 117); every ZSB-H01 callable
  represented exactly once (gate-proven key-set equality).
- attachments (exact canonical identity only, zero name-only joins):
  - ZSB-H01 signature facts: **422/422**
  - ZSB-H03 error-observation sites: **67/67** attached (35 callables carry
    >= 1 site); 0 sites without an exact counterpart
  - ZSB-H04: callable records **212/212** attached; local constant
    declarations **8/8** attached (6 callables); unresolved dynamic sites
    **158/166** attached (52 callables)
  - ZSB-H10 provenance: **422/422** callable identities attached
- independent rebuild of every input key and declared counts block: all equal
  (ZSB-H01 counts, ZSB-H03 counts incl. 338 observations = 67 + 271,
  ZSB-H04 counts incl. 433 use sites = 410 joined + 23 unmatched and the
  producer `zsb_h04_join_unmatched` block 47 = 8+0+8+8+23, ZSB-H10 counts
  836 = 809 + 27 by file join and by PR resolution).
- unmatched (all preserved verbatim or by explicit exact-key reference):
  - ZSB-H03: 271 test-scope observations + 6 synthetic `<package-init>`
    classification entries; 0 unattached production sites
  - ZSB-H04: 219 package-level constant declarations (non-join by
    construction), 8 unresolved dynamic sites
    (`site_outside_top_level_function`), plus explicit references to the
    producer's nested non-joins (23 use sites, 8 constant declarations,
    8 type identities, 8 unresolved sites)
  - ZSB-H10: 414 non-callable declarations (out of the callable universe by
    construction), 1 unmatched G01 type cross-reference, G01 classification
    counts preserved verbatim (6 init callers, 13 anonymous structs,
    422 signature nodes)

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-I01/source-check.sh` verifies every recorded position
against the `64499df` git blobs — **1737 position checks, 0 failures**:

- 422/422 ZSB-H01 callable declarations + 422/422 ZSB-H10 callable
  declarations: declared identifier at the recorded byte line:column with
  non-identifier boundaries on both sides;
- 67/67 ZSB-H03 error-call sites: `<identifier>.<FuncName>(` at the exact
  position (the one aliased import `stderrors "errors"` in
  `internal/controller/sshtransport/dial.go` resolves mechanically);
- 227/227 ZSB-H04 constant declarations, 433/433 constant use sites and
  166/166 unresolved dynamic sites: expected identifier at the exact position.

## Negative gates (`gate-test.sh`, 5/5 PASS; each exit 1 with NO output)

| case | construction | result |
|---|---|---|
| missing input | one input removed from a scratch mirror | exit 1, `GATE FAIL: missing input …`, no output |
| hash drift | one byte appended (still valid JSON) | exit 1, `GATE FAIL: hash mismatch … got 3caa002c…, pinned 9db18f22…`, no output |
| key drift (field/key rebuild) | one H01 `canonical.position.line` changed without the key | exit 1, `GATE FAIL: ZSB-H01 canonical key rebuild mismatch at …cmdBootstrap…`, no output |
| identity disagreement | one H01 key renamed consistently (rebuild passes) so H10 disagrees | exit 1, `GATE FAIL: ZSB-H10 callable-kind key set disagrees with the ZSB-H01 universe (H10-only: 1, H01-only: 1)`, no output |
| duplicate canonical key | first H01 key emitted twice in valid JSON | exit 1, `GATE FAIL: duplicate object key(s) …`, no output |

Cases 3-5 drive tampered scratch copies past the hash pin via the documented
test-only `--unsafe-skip-hash-pins` flag so the deeper gates are exercised;
every real run pins. All scratch dirs are task-private `mktemp -d` with
EXIT-trap cleanup; the real worktree is never modified.

## Determinism / byte-identical proof

| run | `callable_dossiers.json` / `unmatched.json` / `summary.json` sha256 |
|---|---|
| fresh isolated run A (clean `mktemp -d` output dir) | `d26aae3a…088c` / `52a84ead…b0722` / `bf27132a…0ec53` |
| fresh isolated run B (clean `mktemp -d`, after A) | identical (`cmp` PASS) |
| committed artifacts | identical (`cmp` vs run A PASS) |

## Stop condition honored

All four frozen inputs were present, parsed, duplicate-free and
hash-identical to the issue #552 pins; every key rebuilt exactly; every
declared counts block matched the independent rebuild; the 422-key H01
universe and the 422 H10 callable identities are set-equal; zero joins needed
a name fallback; every input record is attached exactly once or explicitly
unmatched — no blocker was hit and every artifact was written. Had any gate
failed, `join.py` exits 1 and writes nothing (proven by the five negative
tests above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-I01/README.md
zcode_docs/tools/ZSB-I01/gate-test.sh
zcode_docs/tools/ZSB-I01/join.py
zcode_docs/tools/ZSB-I01/run.sh
zcode_docs/tools/ZSB-I01/source-check.sh
zcode_docs/artifacts/ZSB-I01/callable_dossiers.json
zcode_docs/artifacts/ZSB-I01/unmatched.json
zcode_docs/artifacts/ZSB-I01/summary.json
zcode_docs/receipts/ZSB-I01.md
```

`git diff --name-only 4c1132bb…HEAD` ⊆ allowlist; `git diff --check` clean;
worktree clean after the single commit. No `main`, `docs/**`, product code,
`.github/**`, another task directory, or Codex HOME touched. No product
dependencies added. Nothing pushed, no PR opened, no labels changed.

## Verification commands (re-runnable from this checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-I01/callable_dossiers.json > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-I01/unmatched.json         > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-I01/summary.json           > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-I01/*.json
git diff --check
git diff --name-only 4c1132bbde7e53c1d1a878986e899f23442e7c33..HEAD
zcode_docs/tools/ZSB-I01/run.sh            # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-I01/gate-test.sh      # 5 negative gates, all PASS
zcode_docs/tools/ZSB-I01/source-check.sh   # 1737 position checks at 64499df, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth. No
architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority, currentness, or API quality/compatibility
conclusion — the dossier states navigation facts only. No labels changed, no
PR opened/merged, nothing pushed.
