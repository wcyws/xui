# ZSB-G01 receipt — Go declaration lookup (exact canonical-identity join)

- **Issue:** wcyws/xui #504 (ZSB-G01) — Go declaration navigation
- **Task ID:** `ZSB-G01`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `wt/zcode/ZSB-G01-go-declaration-lookup`
- **Worktree:** `/work/zcode-wt/G01`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `ca797b86661a501ec52a2206d69280186d3ec42c`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-F13 and ZSB-F14 artifacts (both present and
  hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline declaration lookup keyed by canonical
`package_path|receiver|name|kind|file:line:column` across the two accepted
Go navigation bundles: every ZSB-F13 callable (func/method) and
non-callable (const/type/var) declaration, every ZSB-F14 named type
dossier, joined only on exact canonical identity (package + receiver +
name AND exact file/line/column agreement), with source classifications
preserved and every unmatched record listed explicitly. Pure mechanical
join of frozen producer facts (python3 stdlib only, no Go compilation) —
no ownership, contract, provider, consumer, correctness or architecture
conclusion is drawn.

## Frozen inputs (both gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-F13 | `zcode_docs/artifacts/ZSB-F13/callables.json` | `0535cf9162864f3dec588219d395624fc8e7ae2ac051c073c18f38353d5c73e4` |
| ZSB-F14 | `zcode_docs/artifacts/ZSB-F14/types.json` | `7b9f246660f0b3a89a298b85f683c013b38d715d477a14e6435bb16c156beed2` |

Producer-declared provenance (recorded verbatim in both outputs' `meta.inputs`):
ZSB-F13 generator `zcode_docs/tools/ZSB-F13`, source base
`147231777d3e84e2519df8f27f4166bd506cc8be`, mailbox base `3ec596f13d…`;
ZSB-F14 generator `zcode_docs/tools/ZSB-F14`, declared batch source base
`147231777d3e84e2519df8f27f4166bd506cc8be`, mailbox base `3ec596f13d…`.
All production and test `.go` files at the ZSB-G01 read-only source base
`64499dfa…` are byte-identical to both producers' source bases
(`git diff --name-only <producer-base> 64499df -- '*.go'` = empty for
`772d0bb`, `7eb2280`, `1472317`), so every recorded position resolves
identically at `64499df` (proven for 100% of keyed declarations below).

## Fixed rules (mechanical; no name-only joins)

- Canonical key = `package_path|receiver|name|kind|file:line:column`. The
  position component keeps the two ZSB-F13 blank `_` var records
  (`internal/contracts/bundle`, lines 333/334) distinct keys.
- Joined kind: a type declaration joined across bundles carries the ZSB-F14
  fine-grained kind (alias/basic/interface/signature/struct) as canonical
  kind, with the ZSB-F13 coarse `type` classification preserved inside the
  entry; func/method/const/var keep their ZSB-F13 kind (ZSB-F14 holds no
  such records by construction).
- Join rule: ZSB-F13 `kind=type` records join ZSB-F14 dossiers ONLY on
  exact canonical identity — `package_path` + `receiver('')` + `name` AND
  exact `file`/`line`/`column` agreement. Position disagreement at equal
  package+name = hard stop (exit 1, no output). Duplicate canonical
  declaration key = hard stop.
- Non-joined records are keyed standalone from their single source AND
  listed verbatim under `unmatched` with evidence; never a name fallback,
  never a drop.
- ZSB-F13 synthetic `<package-init>` records are not declarations: never
  keyed, accounted verbatim under `classifications` (6 records). ZSB-F14's
  signature-node (422) and anonymous-struct (13) classifications are
  preserved verbatim under `classifications`, never keyed.
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2 +
  trailing newline; no timestamps, host paths, environment data or runtime
  versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-G01/{join.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts:
  - `zcode_docs/artifacts/ZSB-G01/declarations.json`
    sha256 `68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2`
  - `zcode_docs/artifacts/ZSB-G01/summary.json`
    sha256 `93f6b22aacbc6b07c3c5ee4d555ea1203de00d57bee41558e793ec294f4d2c7e`

## Result facts (joined from the frozen inputs)

- declarations keyed: **836** (by kind: func 305, method 117, const 219,
  var 32, struct 117, interface 27, basic 10, signature 7, alias 2)
- by source: **673** ZSB-F13 only, **162** ZSB-F13+ZSB-F14 (exact-identity
  type joins), **1** ZSB-F14 only
- reconciliation (recorded in `summary.json`, recomputed by the tool):
  - ZSB-F13: 422/422 callable records keyed exactly once; 413/413
    non-callable records keyed exactly once (const 219, type 162, var 32);
    6/6 synthetic init-callers accounted (0 keyed, by rule)
  - ZSB-F14: 163/163 type dossiers keyed exactly once (struct 117,
    interface 27, basic 10, signature 7, alias 2)
  - cross-bundle: 162 F13 `kind=type` records joined 162 F14 dossiers on
    exact identity with **0 position disagreements**; the F14
    signature-node classification (305 func + 117 method = 422) count-
    reconciles with the keyed callable universe (count-level only; F14
    emits no per-node list — recorded as such, never a record join)
- duplicate canonical keys: **0** (hard-stop checked at build time)
- unmatched (listed explicitly with evidence in both outputs):
  - ZSB-F13 type records without a ZSB-F14 dossier: **0**
  - ZSB-F14 types without a ZSB-F13 type record: **1** —
    `internal/node/install.testingT` (interface, `fakes_test.go:145:6`,
    `*_test.go` declaration outside the ZSB-F13/E01/E02 production scope;
    keyed standalone from ZSB-F14 with `sources=["ZSB-F14"]`)
- preserved source classifications (never keyed): 6 synthetic init-callers;
  422 signature nodes (not named types); 13 anonymous structs (no
  package-level name). ZSB-F14's own unmatched counts (C02 63/0, E04 0,
  E05 1) recorded verbatim in `summary.json` as preserved facts.

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-G01/source-check.sh` fetches each referenced file
once from the `64499df` git blobs and verifies the declared identifier at
the recorded line:column (byte column, non-identifier boundaries on both
sides) for **all 836 keyed declarations plus the 1 unmatched record: 837
positions, 75 files, 0 failures**. Representative entries (first per kind
in sorted canonical-key order):

| kind | canonical key (abridged) | position | source line at `64499df` |
|---|---|---|---|
| func | `cmd/xnode \|\|cmdBootstrap\|func` | `cmd/xnode/bootstrap.go:32:6` | `func cmdBootstrap(args []string) error { … }` |
| method | `…contracts/bundle\|ApplyResult\|AddStage\|method` | `internal/contracts/bundle/bundle.go:320:23` | `func (r *ApplyResult) AddStage(s StageResult) *ApplyResult {` |
| interface | `…controller/app\|\|HTTPServer\|interface` | `internal/controller/app/controller.go:29:6` | `type HTTPServer interface {` |
| struct | `…contracts/bundle\|\|ApplyResult\|struct` | `internal/contracts/bundle/bundle.go:307:6` | `type ApplyResult struct {` |
| alias | `…node/deploy\|\|BundleInspectError\|alias` | `internal/node/deploy/inspect_bundle.go:53:6` | `type BundleInspectError = derrors.DomainError` |
| const | `…contracts/bundle\|\|KindTrafficPolicy\|const` | `internal/contracts/bundle/bundle.go:50:2` | `KindTrafficPolicy Kind = "traffic-policy"` |
| var | `cmd/xnode\|\|stderr\|var` | `cmd/xnode/version.go:38:5` | `var stderr io.Writer = os.Stderr` |
| unmatched interface | `…node/install\|\|testingT\|interface` | `internal/node/install/fakes_test.go:145:6` | `type testingT interface {` |

The interface/struct/alias representatives are exact-identity joined
records (`sources=["ZSB-F13","ZSB-F14"]`, classifications preserve
`zsb_f13_kind=type` + the fine-grained ZSB-F14 kind).

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| tampered input on disk (uncommitted) | throwaway clone detached at `ca797b8`, one canonical name byte-modified in `callables.json` | exit 1, `GATE FAIL: working-tree input … hashes to 08d8d0aa…, pinned 0535cf91…`, no output written |
| tampered input committed | tamper committed; join invoked with `--mailbox <tampered-commit>` from a clean tree at `ca797b8` | exit 1, `GATE FAIL: hash mismatch for …/callables.json: got 08d8d0aa…, pinned 0535cf91…` (pinned-blob path), no output |
| missing input | input `git rm`'d from the clone at `ca797b8` | exit 1, `GATE FAIL: working tree at mailbox commit is missing input …`, no output |
| unknown mailbox commit | `--mailbox 0000…0000` | exit 1, `GATE FAIL: mailbox commit … not found`, no output |

All clones/scratch dirs are task-private `mktemp -d` under `/tmp` with
EXIT-trap cleanup; the real worktree is never modified; no fixed/global
scratch paths are created or removed.

## Determinism / byte-identical proof

| run | `declarations.json` / `summary.json` sha-256 |
|---|---|
| fresh isolated run A (`mktemp -d`) | `68c0cd8a…39ff2` / `93f6b22a…d2c7e` |
| fresh isolated run B (`mktemp -d`, after run A) | identical (`cmp` PASS) |
| fresh run from a plain `git clone --no-local` checkout (`--repo` = the clone) | identical (`cmp` PASS — proves the documented commands work from a plain clone, not just this worktree) |
| committed artifacts | `68c0cd8a…39ff2` / `93f6b22a…d2c7e` (`cmp` vs run A PASS) |

## Stop condition honored

Both frozen inputs were present, parsed, and hash-identical to the pins on
disk and as `ca797b8` blobs; the 162/162 type-record join needed zero
name-only matches and produced zero position disagreements; no duplicate
canonical keys arose — so no blocker was hit and every artifact was
written. Had any gate failed, `join.py` exits 1 and writes nothing
(proven by the four negative tests above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-G01/README.md
zcode_docs/tools/ZSB-G01/gate-test.sh
zcode_docs/tools/ZSB-G01/join.py
zcode_docs/tools/ZSB-G01/run.sh
zcode_docs/tools/ZSB-G01/source-check.sh
zcode_docs/artifacts/ZSB-G01/declarations.json
zcode_docs/artifacts/ZSB-G01/summary.json
zcode_docs/receipts/ZSB-G01.md
```

`git diff --name-only ca797b8…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`, repo-root `go.mod`/`go.sum`), `.github/**`,
another task directory, or Codex HOME touched. No product dependencies
added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-G01/declarations.json > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-G01/summary.json   > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-G01/*.json
git diff --check
git diff --name-only ca797b86661a501ec52a2206d69280186d3ec42c..HEAD
zcode_docs/tools/ZSB-G01/run.sh            # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-G01/gate-test.sh      # 4 negative provenance cases, all PASS
zcode_docs/tools/ZSB-G01/source-check.sh   # 837/837 positions verified at 64499df, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority or currentness conclusion — the lookup states
navigation facts only. No labels changed, no PR opened/merged, nothing
pushed.
