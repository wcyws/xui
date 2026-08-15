# ZSB-H03 receipt — Go error-observation callable navigation (exact-identity join)

- **Issue:** wcyws/xui #527 (ZSB-H03) — Go error-observation callable navigation
- **Task ID:** `ZSB-H03`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-H03-error-sites`
- **Worktree:** `/work/zcode-wt/ZSB-H03` (base `bb32a11bc4c29a29c67a3d7b8e388519db60f804`)
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-F08 and ZSB-G01 artifacts (both present and
  hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline error-site lookup that attaches every mechanical Go error
observation (`errors.Is` / `errors.As` / `errors.Join` / `errors.Unwrap` /
`fmt.Errorf` wrapping and non-wrapping sites) to its exact enclosing callable
declaration. Pure mechanical join of frozen producer facts (python3 stdlib
only, no Go compilation) — no error-contract, correctness, handling-quality,
coverage, ownership or architecture conclusion is drawn.

## Frozen inputs (gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-F08 | `zcode_docs/artifacts/ZSB-F08/error_observations.json` | `4e65f779bdf6efe3f99755187fc016ef6443c6b99a1457a9491badedffc0952a` |
| ZSB-G01 | `zcode_docs/artifacts/ZSB-G01/declarations.json` | `68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2` |

Producer-declared provenance (recorded verbatim in every output's
`meta.inputs`): ZSB-F08 generator `zcode_docs/tools/ZSB-F08`, source base
`147231777d3e84e2519df8f27f4166bd506cc8be`, mailbox base `3ec596f13d…`;
ZSB-G01 generator `zcode_docs/tools/ZSB-G01`, source base
`64499dfa7abd49c73d9ecd6303c161071d4614cb`, mailbox base `ca797b866…`.

### Cross-base fact (issue #527, re-verified by the gate before any join)

```
git -C <repo> merge-base --is-ancestor 147231777d3e84e2519df8f27f4166bd506cc8be \
      64499dfa7abd49c73d9ecd6303c161071d4614cb   # exit 0 (ancestor: YES)
git -C <repo> diff --name-only 147231777d3e84e2519df8f27f4166bd506cc8be \
      64499dfa7abd49c73d9ecd6303c161071d4614cb
# docs/core/STATUS.md
# docs/user/SUPERVISOR_REMINDER.md
# docs/user/USER_DIALOGUE.md     -> 0 *.go files, 0 web/** paths
```

Both facts are enforced inside `join.py`'s gate (`verify_cross_base`); a
violation exits 1 with no output. The verified diff is recorded verbatim in
every artifact's `meta.cross_base_verification.diff_files_between_bases`, so
the cross-base join uses stable identities only.

## Fixed rules (mechanical; no name-only joins)

- Site key = `file|line|column|operation` (Go token position of the
  call-expression start). Unique over all 338 observations; every observation
  keeps exactly one record.
- Join-target universe = ZSB-G01 **callable** declarations only (`func` /
  `method`, 422 of 836). Non-callable declarations (const 219 / var 32 /
  alias 2 / basic 10 / interface 27 / signature 7 / struct 117) and the 6
  synthetic `<package-init>` pseudo-records are never join targets by
  construction.
- Attachment rule (exact identity agreement between two independent
  producers, never a name-only join): the **innermost** ZSB-G01 callable in
  the **same file** whose start position precedes the observation position,
  AND ZSB-F08's producer-recorded `enclosing_declaration` label equals that
  declaration's canonical `receiver.name`, AND the kind agrees
  (ZSB-F08 `func`/`method` → ZSB-G01 `func`/`method`; the Go-mechanical
  `test`/`helper`/`example` name-prefix classifications map to `func`),
  AND the compiled package equals the canonical `package_path`.
- Test scope: ZSB-G01 keys production-scope callables only (its producer
  ZSB-F13 emits no `*_test.go` callable — verified: 0 callable keys in
  `*_test.go` files), so every `*_test.go` observation is preserved
  **verbatim** under `unmatched` together with the ZSB-F08 mechanical
  enclosing identity (`enclosing_declaration`, `enclosing_declaration_kind`,
  `enclosing_test_function`, `package_under_test`, `test_kind`). Never
  guessed, never dropped, never judged.
- A production observation failing any identity check would be listed
  verbatim under `unmatched` with evidence. Current frozen facts: **0**.
- Preserved source classifications (never keyed): the 6 ZSB-G01 synthetic
  `<package-init>` init-callers (not declarations, cannot enclose a call
  site; 0 of them used as enclosing) and the 271 ZSB-F08 test-scope
  observations (count-only in `error_sites.json`; full verbatim records in
  `unmatched.json`).
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2 +
  trailing newline; no timestamps, host paths, environment data or runtime
  versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-H03/{join.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts (`zcode_docs/artifacts/ZSB-H03/`):
  - `error_sites.json` (67 keyed sites, 117692 bytes)
    sha256 `69b5c3c49f85864bdf22ffa09ed715961ed6ac9561d5ca01df15a82de835ad25`
  - `unmatched.json` (271 verbatim records, 573137 bytes)
    sha256 `dfd7f0e122b8a0da3f532aaf6ed5d78c3eb6c93f78146722e00d696f78d6a6cb`
  - `summary.json` (full reconciliation, 3878 bytes)
    sha256 `64bcd1f2d1b6e321d53c8d82cdafb2f9ec720e699e7269c3d1d0fca1ca865286`

## Result facts (joined from the frozen inputs)

- **338/338 observations reconciled across every emitted kind:**
  - attached to an exact ZSB-G01 canonical callable: **67**
    (errors.Is 30, errors.As 9, errors.Join 10, fmt.Errorf 18
    [= 11 non-wrapping + 7 wrapping]; errors.Unwrap 0 in production)
  - test-scope, no ZSB-G01 callable exists by construction: **271**
    (internal_test 157, external_test 114), preserved verbatim
  - production without an exact identity counterpart: **0**
  - 67 + 271 + 0 = 338; `dropped_records: 0`; `duplicate_site_keys: 0`
- distinct enclosing callables used: **35** of 422 (387 carry no error
  observation; that is a navigation fact, not a quality conclusion)
- ZSB-G01 side fully accounted: 836 declarations (422 callable + 414
  non-callable) + 6 synthetic init-callers preserved; 0 dropped
- ZSB-F08 side fully accounted: 338 observations + 153 file records
  (all per-file count fields reconciled by the gate, including the 72 walked
  files with zero observations); 0 dropped
- the six required operation/wrap buckets all occur across the 338
  (errors.Is 154, errors.As 119, errors.Join 11, errors.Unwrap 7,
  fmt.Errorf(w) 12, fmt.Errorf(non_w) 35)

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-H03/source-check.sh` fetches each referenced file once
from the `64499df` git blobs and verifies, for **all 338 observations**
(attached and unmatched alike) plus **all 67 attached enclosing callables**:
81 files, **405 positions, 0 failures**.

- every observation position holds a token ending in `.` + the recorded
  operation tail, with non-identifier boundaries on both sides (aliased
  imports accepted by construction: qualifiers seen were
  `errors` 279, `fmt` 47, `stderrors` 12)
- every attached enclosing callable's declared identifier matches its
  canonical name at the recorded line:column (non-identifier boundaries) and
  its start precedes the observation in the same file

Representative entries (one per required operation/wrap bucket):

| bucket | observation position | source line at `64499df` | attached enclosing callable |
|---|---|---|---|
| `errors.Is` | `internal/controller/app/database.go:57:53` | `if contextErr := ctx.Err(); contextErr != nil && !errors.Is(cause, contextErr) {` | `…controller/app\|\|OpenControllerDB\|func` @ `database.go:37:6` |
| `errors.As` | `internal/contracts/errors/errors.go:243:5` | `if errors.As(cause, &existing) {` | `…contracts/errors\|\|Wrap\|func` @ `errors.go:237:6` |
| `errors.Join` | `internal/controller/app/database.go:58:12` | `cause = errors.Join(contextErr, cause)` | `…controller/app\|\|OpenControllerDB\|func` @ `database.go:37:6` |
| `errors.Unwrap` | `internal/controller/app/migrations_test.go:171:6` | `if errors.Unwrap(domainErr) != domainErr.Err {` | unmatched `external_test`; ZSB-F08 enclosing `TestRunControllerMigrations_ClosedDBPreservesMetadataFailure` (`test`) |
| `fmt.Errorf(w)` | `internal/controller/app/database.go:61:31` | `cause = errors.Join(cause, fmt.Errorf("close database after %s failure: %w", phase, closeErr))` | `…controller/app\|\|OpenControllerDB\|func` @ `database.go:37:6` |
| `fmt.Errorf(non_w)` | `cmd/xnode/bootstrap.go:90:10` | `return fmt.Errorf("upgrade requires -agent-binary")` | `cmd/xnode\|\|cmdUpgrade\|func` @ `bootstrap.go:83:6` |

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| tampered input on disk (uncommitted) | throwaway clone detached at `bb32a11`, one observation line byte-modified in `error_observations.json` | exit 1, `GATE FAIL: working-tree input … hashes to 934235ae…, pinned 4e65f779…`, no output written |
| tampered input committed | tamper committed; join invoked with `--mailbox <tampered-commit>` from a clean tree at `bb32a11` | exit 1, `GATE FAIL: hash mismatch for …/error_observations.json: got 934235ae…, pinned 4e65f779…` (pinned-blob path), no output |
| missing input | input `git rm`'d from the clone at `bb32a11` | exit 1, `GATE FAIL: working tree at mailbox commit is missing input …`, no output |
| unknown mailbox commit | `--mailbox 0000…0000` | exit 1, `GATE FAIL: mailbox commit … not found`, no output |

All clones/scratch dirs are task-private `mktemp -d` under `/tmp` with
EXIT-trap cleanup; the real worktree is never modified; no fixed/global
scratch paths are created or removed.

## Determinism / byte-identical proof

| run | `error_sites.json` / `unmatched.json` / `summary.json` sha256 |
|---|---|
| fresh isolated run A (`mktemp -d`) | `69b5c3c4…ad25` / `dfd7f0e1…a6cb` / `64bcd1f2…5286` |
| fresh isolated run B (`mktemp -d`, after run A) | identical (`cmp` PASS) |
| fresh run from a plain `git clone --no-local` checkout (`--repo` = the clone) | identical (`cmp` PASS — proves the documented commands work from a plain clone, not just this worktree) |
| committed artifacts | `69b5c3c4…ad25` / `dfd7f0e1…a6cb` / `64bcd1f2…5286` (`cmp` vs run A PASS) |

## Stop condition honored

Both frozen inputs were present, parsed, and hash-identical to the pins on
disk and as `bb32a11` blobs; the cross-base facts held (ancestor + zero
`.go`/`web/**` diff); all 338 site keys were unique; the ZSB-F08 declared
counts and per-file counts reconciled exactly; the ZSB-G01 canonical keys
rebuilt with 0 duplicates — so no blocker was hit and every artifact was
written. Had any gate failed, `join.py` exits 1 and writes nothing (proven
by the four negative tests above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-H03/README.md
zcode_docs/tools/ZSB-H03/gate-test.sh
zcode_docs/tools/ZSB-H03/join.py
zcode_docs/tools/ZSB-H03/run.sh
zcode_docs/tools/ZSB-H03/source-check.sh
zcode_docs/artifacts/ZSB-H03/error_sites.json
zcode_docs/artifacts/ZSB-H03/summary.json
zcode_docs/artifacts/ZSB-H03/unmatched.json
zcode_docs/receipts/ZSB-H03.md
```

`git diff --name-only bb32a11…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`, repo-root `go.mod`/`go.sum`), `.github/**`,
another task directory, or Codex HOME touched. No product dependencies
added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-H03/error_sites.json > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H03/unmatched.json   > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H03/summary.json     > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-H03/*.json
git diff --check
git diff --name-only bb32a11bc4c29a29c67a3d7b8e388519db60f804..HEAD
zcode_docs/tools/ZSB-H03/run.sh            # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-H03/gate-test.sh      # 4 negative provenance cases, all PASS
zcode_docs/tools/ZSB-H03/source-check.sh   # 338 observations + 67 callables verified at 64499df, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority or currentness conclusion — the bundle states
navigation facts only, and no handling-quality judgment is made or implied
about any error site. No labels changed, no PR opened/merged, nothing
pushed.
