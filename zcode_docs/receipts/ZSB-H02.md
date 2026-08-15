# ZSB-H02 receipt — Go construction-site declaration navigation

- **Issue:** wcyws/xui #526 (ZSB-H02, task ID `ZSB-H02`) — Go
  construction-site declaration navigation. NOTE: the live issue body could
  not be fetched during execution (`gh issue view 526` and the GitHub REST
  API failed with TLS/EOF — network down); the task was executed strictly
  against the frozen Issue extract embedded in the task instructions
  (inputs+hashes, artifact set, minimum proof, conventions, allowlist).
- **Task ID:** `ZSB-H02`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no
  PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-H02-construction-sites`
- **Worktree:** `/work/zcode-wt/ZSB-H02`
- **Mailbox base (worktree start):** `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-F07 and ZSB-G01 artifacts (both present and
  hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline construction-site lookup: every one of the 329 ZSB-F07
composite literals attached to the exact named-type declaration (ZSB-G01
canonical identity `package|receiver|name|kind|file:line:column`, position
agreement enforced) and the exact enclosing callable declaration
(func/method, same rule), with anonymous, external, package-init,
func-lit and unresolved records kept explicit and never guessed. Pure
mechanical join of frozen producer facts (python3 stdlib only, no Go
compilation) — no ownership, contract, provider, consumer, correctness or
architecture conclusion is drawn.

## Frozen inputs (gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-F07 | `zcode_docs/artifacts/ZSB-F07/composite_literals.json` | `dc9e99030e95125fad9721df3b4ed7d67ad70323decda4972bc467c5c33fa069` |
| ZSB-G01 | `zcode_docs/artifacts/ZSB-G01/declarations.json` | `68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2` |

Producer-declared provenance (recorded verbatim in every output's
`meta.inputs`): ZSB-F07 generator `zcode_docs/tools/ZSB-F07`, source base
`147231777d3e84e2519df8f27f4166bd506cc8be`, mailbox base `3ec596f13d…`;
ZSB-G01 generator `zcode_docs/tools/ZSB-G01`, source base `64499df…`,
mailbox base `ca797b86661a501ec52a2206d69280186d3ec42c`.

Cross-base fact re-verified: `1472317` IS an ancestor of `64499df`
(`git merge-base --is-ancestor` exit 0) and
`git diff --name-only 1472317 64499df -- '*.go' 'web/**'` is empty, so all
production Go bytes are identical across both bases and every recorded
position resolves identically at `64499df` (proven for 100% of sites and
referenced declarations below).

## Fixed rules (mechanical; no name/package-only joins)

- Site key = repo-relative `file:line:column` of the CompositeLit node
  (ZSB-F07 `literal_key` convention; duplicate = hard stop).
- Both join axes use the FULL ZSB-G01 canonical key (package + receiver +
  name + kind AND exact file/line/column). Same package/receiver/name with
  a differing kind/position = hard stop (exit 1, no output). Zero occurred.
- Explicit non-joins (never guessed): named_external (3), anonymous (35),
  package_init (14), func_lit (1), plus two unresolved sections (0 each)
  — all listed verbatim with evidence in `unmatched.json` and reflected as
  `null` references + `join_status` in each site entry.
- Determinism: sorted JSON keys, stable array sorts by site/canonical key,
  indent 2 + trailing newline; no timestamps, host paths, environment data
  or runtime versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-H02/{join.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts (all three parse with `python3 -m json.tool`):
  - `zcode_docs/artifacts/ZSB-H02/construction_sites.json`
    sha256 `911f2a9283878b64b4cd5295bb509427df92c95c01d53015a67f5584432d5741`
  - `zcode_docs/artifacts/ZSB-H02/unmatched.json`
    sha256 `0c9d46625070540d16c22fa65230e3b619e9ca2508764b7d887b865019628e3b`
  - `zcode_docs/artifacts/ZSB-H02/summary.json`
    sha256 `5e13c3058402cf58e0bb6d6a72ec13aec393bdd8f3d1eba5d60121fa9bb93291`

## Result facts (joined from the frozen inputs)

- construction sites keyed: **329/329** ZSB-F07 literals
  (class: named_xui_struct 291, anonymous_slice 19, anonymous_map 11,
  anonymous_struct 5, named_external_struct 3; form: keyed 173, empty 141,
  positional 15)
- named-type axis (reconciles to 329): **291 joined exact-identity**
  (96 distinct ZSB-G01 struct declarations referenced; all 96 named-XUI
  identities in F07 joined, 0 unresolved), **35 anonymous** (no type
  identity), **3 external** (`golang.org/x/crypto/ssh.ClientConfig`;
  outside the module, ZSB-G01 holds no declaration)
- enclosing-callable axis (reconciles to 329): **314 joined
  exact-identity** (121 distinct ZSB-G01 declarations: 85 func + 36
  method; 0 unresolved), **14 package_init** (package initialization is
  not a Go declaration; none of the 3 F07 package_init packages has an
  F13/ZSB-G01 synthetic init-caller record, and none is guessed),
  **1 func_lit** (function literal, no declaration identity)
- unmatched items total: **53** (35 anonymous + 3 external + 14
  package_init + 1 func_lit + 0 + 0), each with verbatim evidence
- identity disagreements: **0**; duplicate site keys: **0**;
  guessed joins: **0** (hard-stop checked at build time)
- ZSB-G01 consumption: 217 of its 836 declarations referenced by exact
  identity; the remaining 615 are simply not construction sites (neither
  dropped from ZSB-G01 nor altered)

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-H02/source-check.sh` fetched 62 files from the
`64499df` git blobs and verified: all **329 site positions** (elided
literals sit on `{`; spelled type expressions token-match `static_type`
modulo package-name qualifiers — covers the two generic instantiations
`result.Result[T]`), all **217 distinct referenced declaration positions**
(identifier + boundary check), and recomputed **59 nested sites** by brace
matching (strings/runes/comments skipped). **0 failures.**
Representative examples (first per category, sorted site key):

| category | site | source line at `64499df` |
|---|---|---|
| keyed | `cmd/xnode/bootstrap.go:71:9` | `install.InitNodeConfig{ … }` (joined type + joined callable) |
| positional | `cmd/xnode/bootstrap.go:142:11` | `[]string{"bin", "etc", "etc/agent", "var", "opt", "run", "log", "units"}` (anonymous) |
| empty | `cmd/xnode/bootstrap.go:69:10` | `install.InitNodeConfig{}, false, err` |
| nested | `internal/controller/sshtransport/dial.go:133:9` | `[]ssh.AuthMethod{authMethod},` inside site `dial.go:131:13` `ssh.ClientConfig{ … }` |
| external | `internal/controller/sshtransport/dial.go:131:13` | `ssh.ClientConfig{ … }` (external type, joined method `Dial`) |
| anonymous | `cmd/xnode/bootstrap.go:142:11` | `[]string{…}` |
| package_init | `internal/contracts/errors/errors.go:55:17` | `DomainError{Code: CodeInternal, Message: "internal error"}` (type joined; callable explicit package-init) |
| func_lit | `internal/xraymodel/ir/validate.go:308:27` | `struct{}{}` inside `visit = func(id string) {` |
| elided | `internal/controller/sshtransport/dial.go:282:4` | `{Key: "event", Value: "SSH_DIAL"},` (type elided, position on `{`) |

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| tampered input on disk (uncommitted) | throwaway clone detached at `bb32a11`, `static_type` byte-modified in `composite_literals.json` | exit 1, `GATE FAIL: working-tree input … hashes to 86be0702…, pinned dc9e9903…`, no output |
| tampered input committed | tamper committed; join invoked with `--mailbox <tampered-commit>` from a clean tree at `bb32a11` | exit 1, `GATE FAIL: hash mismatch … got 86be0702…, pinned dc9e9903…` (pinned-blob path), no output |
| missing input | input `git rm`'d from the clone at `bb32a11` | exit 1, `GATE FAIL: working tree at mailbox commit is missing input …`, no output |
| unknown mailbox commit | `--mailbox 0000…0000` | exit 1, `GATE FAIL: mailbox commit … not found`, no output |

All clones/scratch dirs are task-private `mktemp -d` under `/tmp` with
EXIT-trap cleanup; the real worktree is never modified.

## Determinism / byte-identical proof

| run | result |
|---|---|
| fresh isolated run A (`mktemp -d`) | sha256s `911f2a92…` / `0c9d4662…` / `5e13c305…` |
| fresh isolated run B (`mktemp -d`, after A) | identical (`cmp` PASS) |
| fresh run from a plain `git clone --no-local` checkout (`--repo` = clone at `bb32a11`) | identical (`cmp` PASS) |
| committed artifacts | identical (`cmp` vs run A PASS) |

## Stop condition honored

Both frozen inputs were present, parsed, and hash-identical to the pins on
disk and as `bb32a11` blobs; all 291 named-type and all 314 func/method
identity lookups hit exact ZSB-G01 keys with zero disagreements; no
duplicate site keys arose — so no blocker was hit and every artifact was
written. Had any gate failed, `join.py` exits 1 and writes nothing (proven
by the four negative tests above). (Environment blocker, not a data
blocker: the live issue body was unreachable — network down — noted at the
top of this receipt.)

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-H02/README.md
zcode_docs/tools/ZSB-H02/gate-test.sh
zcode_docs/tools/ZSB-H02/join.py
zcode_docs/tools/ZSB-H02/run.sh
zcode_docs/tools/ZSB-H02/source-check.sh
zcode_docs/artifacts/ZSB-H02/construction_sites.json
zcode_docs/artifacts/ZSB-H02/unmatched.json
zcode_docs/artifacts/ZSB-H02/summary.json
zcode_docs/receipts/ZSB-H02.md
```

`git diff --name-only bb32a11…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`, repo-root `go.mod`/`go.sum`), `.github/**`,
another task directory, or Codex HOME touched. No product dependencies
added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-H02/construction_sites.json > /dev/null
python3 -m json.tool zcode_docs/artifacts/ZSB-H02/unmatched.json       > /dev/null
python3 -m json.tool zcode_docs/artifacts/ZSB-H02/summary.json        > /dev/null
sha256sum zcode_docs/artifacts/ZSB-H02/*.json
git diff --check
git diff --name-only bb32a11bc4c29a29c67a3d7b8e388519db60f804..HEAD
zcode_docs/tools/ZSB-H02/run.sh            # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-H02/gate-test.sh      # 4 negative provenance cases, all PASS
zcode_docs/tools/ZSB-H02/source-check.sh   # 329 sites + 217 declarations verified at 64499df, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority or currentness conclusion — the lookup states
navigation facts only. No labels changed, no PR opened/merged, nothing
pushed.
