# ZSB-I04 receipt — Repository-path evidence dossier

- **Issue:** wcyws/xui #556 (ZSB-I04) — [Zcode Sidecar][ZSB-I04]
  Repository-path evidence dossier
- **Task ID:** `ZSB-I04`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no
  PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-I04-repo-path-dossier`
- **Worktree:** `/work/xui-zsb-i04`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `4c1132bbde7e53c1d1a878986e899f23442e7c33`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-G08, ZSB-H10 and ZSB-H11 artifacts (all three
  present and hash-frozen at the mailbox base; nothing else consumed — no
  other G/H task, no live output, no mutable branch state)

## Value

One path-keyed navigation index that connects, for every exact
repo-relative path, the already-recorded evidence of the three accepted
producers: documentation/Function evidence (ZSB-G08), Go declaration
provenance (ZSB-H10) and executable/script provenance (ZSB-H11). It lets a
reader jump from a file to its recorded evidence. It makes no freshness,
ownership or completeness claim.

## Frozen inputs (all three gate-verified as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-G08 | `zcode_docs/artifacts/ZSB-G08/docs_navigation.json` | `f154bf0dfe872c2a35f95383398bdca7ff131f2df65dea1e4761e99141987635` |
| ZSB-H10 | `zcode_docs/artifacts/ZSB-H10/declarations_provenance.json` | `d6831da059d522972677b872b9484825be1457d8c2b07314d126b4d90109d78d` |
| ZSB-H11 | `zcode_docs/artifacts/ZSB-H11/commands_provenance.json` | `d1bac60f1fe6780ef6f8fdfa1f25d0a1c44fa9355e6daddf31a7e94cc60a3d25` |

## Fixed rules (mechanical; exact paths only)

- Path equality is byte-for-byte repo-relative string equality. No
  basename, case-folding, prefix or similarity join exists in the tool.
- Every producer record is preserved verbatim in exactly one location (its
  exact-path dossier, its reverse-index entry,
  `records_without_repo_path`, or nested inside its verbatim command
  record), with the producer's own provenance attached in
  `meta.producers`.
- A producer holding no record for a path is recorded as `present=false`
  on that path's dossier (explicit absence, never inferred).
- Cross-producer exact-path facts are gated: the ZSB-H10 and ZSB-H11
  last-touch tuples must be identical on shared paths; any double-declared
  blob identity for the same exact path must agree.
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2,
  UTF-8, trailing newline; no timestamps, host paths, environment data or
  runtime versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-I04/{join.py, run.sh, verify.py, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies; nothing executed)
- Artifacts:
  - `zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json`
    sha256 `3b53374767ee8772069e43e865cb1317ff38e35d254ba43b78f8d5f08f671a30`
  - `zcode_docs/artifacts/ZSB-I04/reverse_indices.json`
    sha256 `9b0effbc7a09a4f188328f3d97f27e8a52d98e2738719c9f72e139c72adc39a7`

## Result facts (joined from the frozen inputs)

- union of exact paths: **236** dossiers
  - by producer: ZSB-G08 183 (182 path records + 1 repo asset),
    ZSB-H10 75, ZSB-H11 4
  - by combination: G08-only 159, G08+H10 23, G08+H10+H11 1
    (`cmd/xnode/version.go`), H10-only 50, H10+H11 1 (`cmd/xnode/bootstrap.go`),
    H11-only 2 (`docs/source/planning_v2.0/tools/audit_spec.py`,
    `tools/install_xui_codex_skill.sh`)
- record ledger: **1736 producer records, each accounted exactly once** —
  ZSB-G08 837 (182 path records, 541 Function-ID entries, 113 reference
  tokens, 1 repo asset), ZSB-H10 837 (836 declarations + 1 preserved
  unmatched G01 cross-reference item, never double counted), ZSB-H11 62
  (4 file records, 2 CLI source files, 6 CLI commands, 3 flagsets, 17 flag
  entries nested in their command records, 4 alias bindings, 2 file
  scripts, 4 npm scripts, 14 package bins, 6 ZSB-R05 runtime invocations)
- reverse indices (exact inversion of the forward dossiers, verified in
  both directions): `by_function_id` 541, `by_reference_token` 113,
  `by_command` 12 (6 CLI commands, 2 file scripts, 4 npm scripts — npm
  scripts carry the producer's explicit `no_declared_repo_path`)
- records explicitly without a repo path (never joined by inference): 4
  CLI alias bindings, 14 npm package bins, 6 ZSB-R05 runtime invocations
- cross-producer exact-path facts: last-touch tuples identical on both
  shared paths (`cmd/xnode/bootstrap.go` `7c14d933…`,
  `cmd/xnode/version.go` `77bacca8…`); ZSB-G08 declares no blob/commit
  identity for any path, so no G08 identity conflict is possible
- producer self-count agreement recomputed and recorded: all agree
  (G08 paths_indexed/function_entries/reference_tokens/record_totals,
  H10 declarations_carried/distinct files/by_declaration_file_join,
  H11 all 20 declared counts)

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-I04/source-check.sh` (12 checks, 0 failures) verifies
against the `64499df` blobs, with every expectation extracted from the
frozen input blobs: existence of all 234 G08/H10-anchored paths; blob sha1 +
mode for all 4 H11 paths (`bootstrap.go` `180818ca…`,
`version.go` `6000fa7a…`, `audit_spec.py` `91dc3eb8…`,
`install_xui_codex_skill.sh` `100755` `841d77af…`); H10 declaration
positions `cmdBootstrap` at `cmd/xnode/bootstrap.go:32:6` and `main` at
`cmd/xnode/version.go:40:6`; the `bootstrap` CLI dispatch literal at
`cmd/xnode/version.go:64`; both file-script shebangs (line 1); the
`docs/README.md` line-1 heading `# XUI 文档入口` (G08 record); and the
`web/public/favicon.svg` repo asset (320 bytes, sha256 `cd0d3fd6…`, G08
record).

## Negative tests (provenance gates; `gate-test.sh`, 7/7 PASS)

| case | construction | result |
|---|---|---|
| digest tamper | one byte of `commands_provenance.json` changed, not re-pinned | exit 1, `GATE FAIL: hash mismatch …`, no output |
| duplicate object key | second `"binary"` key injected into `cli`, re-pinned | exit 1, `GATE FAIL: duplicate object key`, no output |
| path drift | `files["cmd/xnode/version.go"].path` case-flipped, re-pinned | exit 1, `GATE FAIL: … does not equal record path`, no output |
| cross-producer collision | H10 last-touch sha changed consistently for all `bootstrap.go` declarations, re-pinned | exit 1, `GATE FAIL: conflicting exact-path fact at cmd/xnode/bootstrap.go`, no output |
| producer count drift | G08 `counts.paths_indexed` +1, re-pinned | exit 1, `GATE FAIL: paths_indexed disagrees`, no output |
| inversion drift | one mention-lines path removed from a G08 function (counts kept consistent), re-pinned | exit 1, `GATE FAIL: … inversion broken`, no output |
| missing input | H11 artifact removed from the scratch repo | exit 1, `GATE FAIL: … missing from mailbox commit`, no output |

All scratch repos are task-private `mktemp -d` under `/tmp` with EXIT-trap
cleanup; the real worktree is never modified. `join.py --pin` re-pins
tampered content for these tests only and is never used for real output.

## Independent verification / determinism proof

- `verify.py` (fresh re-derivation from the frozen input blobs): **19/19
  checks PASS** — hash gates, strict parses, union/presence/combination
  reconciliation, record-ledger totals, verbatim preservation of every
  producer record (forward and reverse), exact reverse-index key sets,
  inversion equality in both directions for all three families,
  records-without-repo-path and unmatched-block preservation, cross-producer
  last-touch identity.
- determinism: two fresh isolated runs (`mktemp -d`) are byte-identical to
  each other (`cmp` PASS) and to the committed artifacts (`cmp` PASS);
  sha256 `3b533747…` / `9b0effbc…` in all three places.

## Stop condition honored

All three frozen inputs were present as mailbox blobs and hash-identical to
the pins; no duplicate producer key arose (strict parse); no exact-path
fact conflicted (last-touch and blob identities identical wherever
double-declared); every producer record was accounted exactly once; no path
inference was needed (236/236 dossiers joined by byte-for-byte path
equality only) — so no blocker was hit and both artifacts were written. Had
any gate failed, `join.py` exits 1 and writes nothing (proven by the seven
negative tests above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-I04/README.md
zcode_docs/tools/ZSB-I04/gate-test.sh
zcode_docs/tools/ZSB-I04/join.py
zcode_docs/tools/ZSB-I04/run.sh
zcode_docs/tools/ZSB-I04/source-check.sh
zcode_docs/tools/ZSB-I04/verify.py
zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json
zcode_docs/artifacts/ZSB-I04/reverse_indices.json
zcode_docs/receipts/ZSB-I04.md
```

`git diff --name-only 4c1132bb…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, product docs (`docs/**`), product code (`cmd/**`,
`internal/**`, `migrations/**`, `web/**`, repo-root `go.mod`/`go.sum`),
`.github/**`, another task directory, or Codex HOME touched. No product
dependencies added.

## Verification commands (re-runnable from a plain checkout)

```
git cat-file blob HEAD:zcode_docs/artifacts/ZSB-G08/docs_navigation.json        | sha256sum
git cat-file blob HEAD:zcode_docs/artifacts/ZSB-H10/declarations_provenance.json | sha256sum
git cat-file blob HEAD:zcode_docs/artifacts/ZSB-H11/commands_provenance.json    | sha256sum
python3 -m json.tool zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json > /dev/null
python3 -m json.tool zcode_docs/artifacts/ZSB-I04/reverse_indices.json   > /dev/null
sha256sum zcode_docs/artifacts/ZSB-I04/*.json
zcode_docs/tools/ZSB-I04/run.sh                                   # regenerates the committed artifacts (same sha256s)
python3 zcode_docs/tools/ZSB-I04/verify.py --repo . --artifacts-dir zcode_docs/artifacts/ZSB-I04
zcode_docs/tools/ZSB-I04/gate-test.sh                             # 7 negative gate cases, all PASS
zcode_docs/tools/ZSB-I04/source-check.sh                          # 12 checks at 64499df, 0 failures
git diff --check
git diff --name-only 4c1132bbde7e53c1d1a878986e899f23442e7c33..HEAD
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, another
task directory, or Codex HOME/config/auth. No architecture, ownership,
schema, migration, contract, provider/consumer readiness,
product-completion, security, compliance, legal, coverage, dead-code,
quality, freshness, priority or completeness conclusion — the dossier
states navigation facts only. No labels changed, no PR opened/merged,
nothing pushed.
