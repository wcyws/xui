# ZSB-H11 receipt — Executable repository-provenance navigation

- **Issue:** wcyws/xui #534 (ZSB-H11) — executable repository-provenance navigation
- **Task ID:** `ZSB-H11`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-H11-executable-provenance`
- **Worktree:** `/work/zcode-wt/ZSB-H11`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-G10 and ZSB-G09 artifacts (all four present and
  hash-frozen at the mailbox base; nothing else consumed — no G08, no other H
  task, no live output, no mutable branch state)

## Value

One offline provenance lookup that joins every CLI/npm/bin/script record
declared by ZSB-G10 to the mechanical file/commit/PR provenance carried by
the accepted ZSB-G09 facts, using exact stable identities only: exact
repo-relative path strings (with git blob sha1 cross-checks), exact 40-hex
last-touch commit shas, and PR mappings carried verbatim (JSON null = the
producers' explicit unknown). Pure mechanical join of frozen producer facts
(python3 stdlib only, no Go compilation, no npm) — no command, script, bin,
interpreter or executable is executed and no support, security, ownership,
correctness or currentness conclusion is drawn.

## Frozen inputs (all four gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-G10 | `zcode_docs/artifacts/ZSB-G10/commands.json` | `15b25e7fe425f50b9bfa864daad3d12fe82c02e40bb792040dee698e8cc55b69` |
| ZSB-G10 | `zcode_docs/artifacts/ZSB-G10/scripts.json` | `edd8ceae044916ed37893ef9a128b82fff80ca52999306ce024f1edaa42f9a98` |
| ZSB-G09 | `zcode_docs/artifacts/ZSB-G09/files.json` | `117f172bc75ce4d47676bb301d856f580e30a2ab348241697f84a02a6495794c` |
| ZSB-G09 | `zcode_docs/artifacts/ZSB-G09/commits.json` | `612a07fc5262248d19e4bfaef925e78d5ee5620b80edfe2b07a8ce5d2b98652c` |

Cross-base fact re-verified before any join (recorded verbatim in every
artifact's `meta.cross_base_fact`): `147231777d3e84e2519df8f27f4166bd506cc8be`
is an ancestor of `64499dfa…` (`git merge-base --is-ancestor` exit 0) and
`git diff --name-only 1472317 64499df` touches only
`docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMINDER.md`,
`docs/user/USER_DIALOGUE.md` — no production Go (`*.go`) or frozen Web
(`web/**`) path.

## Fixed rules (mechanical; exact identities only)

- File join = exact repo-relative path string equality (ZSB-G10-declared
  source path ↔ ZSB-G09 file record). Where both producers declare a git
  blob sha1 for the same exact path, a disagreement is a hard stop
  (exit 1, no output). No prefix/basename/similarity matching.
- Commit join = exact 40-hex sha equality (joined file's
  `b07_last_touch.commit_sha` ↔ ZSB-G09 commit record). An absent sha is
  preserved under `unmatched` (B08 indexes the first-parent chain only;
  B07 follows full history) — never guessed.
- PR provenance is carried verbatim from the joined ZSB-G09 records; JSON
  null is the producers' explicit unknown; no PR is inferred from subjects,
  branches or any other field.
- npm script records carry no repo path in the frozen input; every package
  bin references a `node_modules/...` package path that is not a tracked
  git path. Both facts are recorded per record and preserved under
  `unmatched.json`.
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2 +
  trailing newline; no timestamps, host paths, environment data or runtime
  versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-H11/{join.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts:
  - `zcode_docs/artifacts/ZSB-H11/commands_provenance.json`
    sha256 `d1bac60f1fe6780ef6f8fdfa1f25d0a1c44fa9355e6daddf31a7e94cc60a3d25`
  - `zcode_docs/artifacts/ZSB-H11/unmatched.json`
    sha256 `b7db30c46e23d96f6b01aecba5fe4e4f059f022b04b96d8b02451db38361a202`
  - `zcode_docs/artifacts/ZSB-H11/summary.json`
    sha256 `341db5fd5ffda6df3f77ea53019bf43a7a17339016a0b70b9e19e7435bd4116b`

## Result facts (joined from the frozen inputs)

- records reconciled with zero drops (recorded in `summary.json`):
  - ZSB-G10 commands: 6/6 CLI commands (6 dispatch cases, 3 flagsets,
    17 flag entries, 4 alias bindings, 2 source files, 2 path-index
    entries, 6 preserved ZSB-R05 runtime invocations)
  - ZSB-G10 scripts: 2/2 file scripts, 4/4 npm scripts (5 resolved
    programs), 14/14 package bins (2 used, 12 unused)
  - ZSB-G09: 4/348 file records referenced by exact G10 path; 1/220
    commit record matched by exact last-touch sha
- path joins: **4/4 exact-identity** (`cmd/xnode/bootstrap.go`,
  `cmd/xnode/version.go`, `docs/source/planning_v2.0/tools/audit_spec.py`,
  `tools/install_xui_codex_skill.sh`); **0** join failures; **4/4** blob
  sha1 cross-checks agree between the producers (and at `64499df`, below)
- commit joins: 3 distinct last-touch shas — **1** joins a ZSB-G09 commit
  record (`8d25ad1b…` "establish xui planning baseline", covering both
  script files), **2** are absent from the 220 first-parent B08 records
  (`7c14d933…` "fix(pm01): close N00-F01 review gaps" → bootstrap.go,
  `77bacca8…` "feat(pm01): complete N00-F01 state identity lifecycle" →
  version.go)
- PR provenance: **0** known PRs, **4** paths carrying the producers'
  explicit unknown (2 via `pr=null` on the joined commit record, 2 via an
  absent commit record) — never inferred
- unmatched (24 records, each with evidence, in `unmatched.json`):
  14 bin package paths without a G09 file record; 4 npm scripts without a
  declared repo path; 2 absent last-touch commits; 4 joined paths with
  unknown PR; 0 G10 source paths without a G09 file record
- preserved classifications (never joined to provenance): 6 ZSB-R05 runtime
  invocations; 344 G09 file records and 219 G09 commit records no ZSB-G10
  record references (out of ZSB-H11 scope; no fact about them added or
  judged)

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-H11/source-check.sh` fetches each referenced file
once from the `64499df` git blobs and verifies: all 4 joined path dossiers
exist with identical blob sha1 (4/4), all 6 CLI commands' dispatch case
literals, flagset declarations and flag names on their recorded
file:line positions (31 position checks), both file-script shebangs/interpreter
programs (2), and all 14 bin package paths absent from the tracked tree
(14) — **0 failures**. Representative records:

| kind | record | provenance joined |
|---|---|---|
| xnode CLI | `bootstrap` → `cmd/xnode/version.go:64` = `case "bootstrap":` | path `cmd/xnode/bootstrap.go` blob `180818ca1d2b…`, last-touch `7c14d93310f1…` (absent from B08 ⇒ PR unknown) |
| npm script | `build` = `tsc -b && vite build` | no repo path declared in the frozen input ⇒ preserved unmatched, no guessed join |
| package bin | `tsc` → `node_modules/typescript` | package path absent from G09 and from the `64499df` tree ⇒ `no_g09_file_record` (used_by build, typecheck) |
| file script | `docs/source/planning_v2.0/tools/audit_spec.py` line 1 `#!/usr/bin/env python3` | blob `91dc3eb8ebd5…`, last-touch `8d25ad1ba01f…` joined by exact sha (PR `null`) |

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| tampered input on disk (uncommitted) | throwaway clone detached at `bb32a11`, one CLI command name byte-modified in `commands.json` | exit 1, `GATE FAIL: working-tree input … hashes to 5ca45783…, pinned 15b25e7f…`, no output written |
| tampered input committed | tamper committed; join invoked with `--mailbox <tampered-commit>` from a clean tree at `bb32a11` | exit 1, `GATE FAIL: hash mismatch for …/commands.json: got 5ca45783…, pinned 15b25e7f…` (pinned-blob path), no output |
| missing input | input `git rm`'d from the clone at `bb32a11` | exit 1, `GATE FAIL: working tree at mailbox commit is missing input …`, no output |
| unknown mailbox commit | `--mailbox 0000…0000` | exit 1, `GATE FAIL: mailbox commit … not found`, no output |

All clones/scratch dirs are task-private `mktemp -d` under `/tmp` with
EXIT-trap cleanup; the real worktree is never modified; no fixed/global
scratch paths are created or removed.

## Determinism / byte-identical proof

| run | `commands_provenance.json` / `unmatched.json` / `summary.json` sha-256 |
|---|---|
| fresh isolated run A (`mktemp -d`) | `d1bac60f…3d25` / `b7db30c4…1a202` / `341db5fd…116b` |
| fresh isolated run B (`mktemp -d`, after run A) | identical (`cmp` PASS) |
| fresh run from a plain `git clone --no-local` checkout (`--repo` = the clone) | identical (`cmp` PASS — proves the documented commands work from a plain clone, not just this worktree) |
| committed artifacts | `d1bac60f…3d25` / `b7db30c4…1a202` / `341db5fd…116b` (`cmp` vs run A PASS) |

## Stop condition honored

All four frozen inputs were present, parsed, and hash-identical to the pins
on disk and as `bb32a11` blobs; the cross-base fact re-verified; the 4/4
path join needed zero name-only matches and produced zero blob sha1
disagreements; no duplicate stable identities arose — so no blocker was hit
and every artifact was written. Had any gate failed, `join.py` exits 1 and
writes nothing (proven by the four negative tests above). Records that
cannot carry provenance (npm scripts without a repo path, bin package paths
that are not git paths, absent last-touch commits, unknown PRs) are
preserved verbatim under `unmatched.json` rather than guessed.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-H11/README.md
zcode_docs/tools/ZSB-H11/gate-test.sh
zcode_docs/tools/ZSB-H11/join.py
zcode_docs/tools/ZSB-H11/run.sh
zcode_docs/tools/ZSB-H11/source-check.sh
zcode_docs/artifacts/ZSB-H11/commands_provenance.json
zcode_docs/artifacts/ZSB-H11/unmatched.json
zcode_docs/artifacts/ZSB-H11/summary.json
zcode_docs/receipts/ZSB-H11.md
```

`git diff --name-only bb32a11…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**` (product docs), product code (`cmd/**`,
`internal/**`, `migrations/**`, `web/**`, repo-root `go.mod`/`go.sum`),
`.github/**`, another task directory, or Codex HOME touched. No product
dependencies added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-H11/commands_provenance.json > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H11/unmatched.json          > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H11/summary.json            > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-H11/*.json
git diff --check
git diff --name-only bb32a11bc4c29a29c67a3d7b8e388519db60f804..HEAD
zcode_docs/tools/ZSB-H11/run.sh            # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-H11/gate-test.sh      # 4 negative provenance cases, all PASS
zcode_docs/tools/ZSB-H11/source-check.sh   # 4 dossiers + 31 CLI + 2 shebang + 14 bin checks at 64499df, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority, support or currentness conclusion — the lookup
states navigation facts only. No labels changed, no PR opened/merged,
nothing pushed.
