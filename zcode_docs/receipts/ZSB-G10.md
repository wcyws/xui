# ZSB-G10 receipt — executable / npm script / CLI navigation bundle

- **Issue:** wcyws/xui #513 (ZSB-G10) — Executable npm and CLI navigation
- **Task ID:** `ZSB-G10`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` writes)
- **Branch:** `wt/zcode/ZSB-G10-executable-cli-navigation`
- **Worktree:** `/work/zcode-wt/G10`
- **Mailbox base (worktree start / PR target):** `ca797b86661a501ec52a2206d69280186d3ec42c`
- **Declared read-only source base (frozen batch contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-B03, ZSB-B17, ZSB-B25, ZSB-R05 artifacts (all
  present and hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline navigation bundle over the accepted executable, shebang, npm
script/bin and vendored `xnode` CLI manifest facts: every B03 executable and
shebang row with mode/interpreter/blob verification; every B17 CLI command
with its dispatch case, aliases, flagset and flags verbatim; every B25 npm
script with its exact command text, program tokens and lockfile bin join;
every R05 runtime invocation joined to its CLI command identity. Pure
mechanical navigation (python3 stdlib only) — no discovered command, script,
bin, interpreter or executable file was executed, and no ownership, quality,
currentness or architecture conclusion is drawn.

## Frozen inputs (all verified on disk AND as blobs at mailbox base `ca797b8`, before any output byte)

| producer | artifact | sha256 |
|---|---|---|
| ZSB-B03 | `zcode_docs/artifacts/ZSB-B03/executable-files.tsv` | `5a883f9beef007e0cb7922c344ff8fbbb21d3e625fb62ed1d856550f2f3c6493` |
| ZSB-B03 | `zcode_docs/artifacts/ZSB-B03/shebang-files.tsv` | `006e23c36955bdfb3045691af39a0178fc848a79fb1ea5ea4add65165afaab19` |
| ZSB-B17 | `zcode_docs/artifacts/ZSB-B17/index.json` | `db6431fa72e9f55b3df669b773e3c12e5331d3e96cc63a4447df31b1ae0aa499` |
| ZSB-B25 | `zcode_docs/artifacts/ZSB-B25/bin_index.json` | `8266d44b58f1cff7b9ac6fdaf2ad66adfa598e979f0fcad85a364a0a4cb52ad4` |
| ZSB-B25 | `zcode_docs/artifacts/ZSB-B25/scripts.json` | `223470c2904cba86a34d2b333a6edcb965560a78713e89f8a440a0a1cea315ed` |
| ZSB-R05 | `zcode_docs/artifacts/ZSB-R05/xnode/manifest.json` | `34a3fa8bb2ada53f24f7544b98ca7eb90a28b18507eb42ccdea2dbac3887372a` |

Producer-declared source bases recorded per producer (never compared as a
join input): ZSB-B17 `f6f51dc66ed19dd08b32d64231741a7752e895d3`, ZSB-R05
`f6f51dc66ed19dd08b32d64231741a7752e895d3`; ZSB-B03 and ZSB-B25 declare no
source-base field inside the accepted inputs (B25's `summary.json` is not
an accepted ZSB-G10 input and was not consumed). Instead of commit labels,
identity compatibility is proven by content: every producer-declared git
blob sha1 (B17 `source_files[].blob_sha1`, B03 `object_sha`) still resolves
to the identical blob at the mailbox base — 4/4 agree, 0 disagreements.

## Fixed rules (mechanical; exact identities only)

- CLI: exact B17 command name / alias / dispatch case literal; an R05
  invocation joins only when `argv[1]` equals such a token (recorded as
  `matched_via: name|alias`); `argv[0]` must be one consistent program
  token across all invocations (that token is the recorded `cli.binary`).
- npm: exact B25 script name and exact bin name; program `kind=binary`
  tokens join the bin index entry of the same name; package disagreements
  would be surfaced in `unmatched.json`, never repaired.
- files: exact repo-relative path strings; `node_modules/<pkg>` bin package
  paths are declared lockfile identities, not git paths (recorded as such,
  never rewritten to a guessed path).
- Forward/reverse indexes are built independently from different producer
  views and must agree exactly or the run fails with no output.
- Determinism: sorted JSON keys, explicit stable array sorts, no
  timestamps / host paths / environment data.

## Outputs

- Tool: `zcode_docs/tools/ZSB-G10/{generate.py, run.sh, gate-test.sh, README.md}`
  (python3 stdlib only; no product dependency)
- Artifacts:
  - `zcode_docs/artifacts/ZSB-G10/commands.json`
    sha256 `15b25e7fe425f50b9bfa864daad3d12fe82c02e40bb792040dee698e8cc55b69`
  - `zcode_docs/artifacts/ZSB-G10/scripts.json`
    sha256 `edd8ceae044916ed37893ef9a128b82fff80ca52999306ce024f1edaa42f9a98`
  - `zcode_docs/artifacts/ZSB-G10/unmatched.json`
    sha256 `9f130b175acc92092dfee1882efe86bf1235db86b24a8f4d1ab5d0dac34494d4`
  - `zcode_docs/artifacts/ZSB-G10/summary.json`
    sha256 `80fa23d0c86c6d28e6551e74aa53f0c6c0ac46bfcde2666462182bbac91e6142`

## Result facts (joined from the frozen inputs)

- ZSB-B17 CLI (`xnode`, package `cmd/xnode`): **6/6 commands** reconciled
  (bootstrap, detect, help, init, upgrade, version), **6/6 dispatch cases**
  joined 1:1 on (canonical, file, line), **4 alias bindings** (`-v`,
  `--version`, `-h`, `--help`), **3/3 flagsets** and **9/9 declared flags**
  attached (17 flag entries appear on command dossiers because the shared
  `bootstrap|init` flagset's 8 flags are declared on both commands — the
  duplication is counted, not deduped silently). Both source files' declared
  blob sha1s verify at the mailbox base.
- ZSB-R05 runtime manifest: **6/6 invocations** matched to a CLI command
  identity (help/-h/--help → `help`; version/-v/--version → `version`),
  all recorded exit codes/output hashes preserved verbatim,
  `all_deterministic=true`.
- ZSB-B03: **1/1 executable row** and **2/2 shebang rows** reconciled into
  2 distinct paths; 1 path is executable-with-shebang
  (`tools/install_xui_codex_skill.sh`, mode 100755, `#!/usr/bin/env bash`);
  1 path carries a shebang without the exec bit
  (`docs/source/planning_v2.0/tools/audit_spec.py`, mode 100644) — explicit
  unmatched record; both declared blob sha1s verify at the mailbox base.
- ZSB-B25: **4/4 scripts** with exact command text preserved, **5/5 program
  tokens** resolved, **0 unknown programs**, **14/14 bins** reconciled;
  2 bins used by scripts (`tsc` → build+typecheck, `vite` → build+dev+preview),
  **12 bins not used by any script** (explicit unmatched records);
  **0/14 bin package paths are git paths** at the mailbox base
  (`node_modules/**` is untracked — recorded per bin and aggregated under
  `non_git_path_identities`, the identities are never rewritten).
- Reverse-index proofs: CLI path↔command pairs **10 forward = 10 reverse**
  (built independently from command dossiers vs producer dispatch/flagset/
  flag rows); npm script↔bin pairs **5 forward = 5 reverse** (script
  `binaries` lists vs per-program rows). Both agree exactly.
- Unmatched/non-file records: **34 total**, all explicit —
  4 B17 commands without any R05 invocation (bootstrap, detect, init,
  upgrade), 1 inline-expression handler with no named handler function
  (`version`), 1 shebang without exec bit, 2 shebang interpreters that are
  system identities rather than npm bins (`bash`, `python3`), 12 unused
  bins, 14 non-git `node_modules` path identities; every other section is
  an exhaustive empty list (0 unknown programs, 0 unresolved cross-script
  refs, 0 package disagreements, 0 blob disagreements).

## Minimum proof (fresh on the final tree)

- Input hashes re-verified before every run by the gate; mailbox base
  `ca797b8` verified as an ancestor of HEAD before any output byte.
- Provenance gate (`zcode_docs/tools/ZSB-G10/gate-test.sh`; throwaway
  `git clone --no-local` clones under a task-private `mktemp -d` scratch
  with an EXIT trap; real worktree untouched):
  1. tampered JSON input on disk (uncommitted) → exit 1, no output — **PASS**
  2. tampered JSON input committed at HEAD → exit 1, no output — **PASS**
  3. missing input file → exit 1, no output — **PASS**
  4. tampered TSV input on disk (one shebang cell edited) → exit 1, no
     output — **PASS**
  5. HEAD not descending from the mailbox base with byte-identical inputs →
     exit 1, no output (proves the mailbox-commit check itself) — **PASS**

  `ALL GATE CASES PASS` (5/5).
- Determinism: `run.sh` executed three times (committed artifact directory
  plus two fresh `mktemp -d` targets); all four outputs byte-identical
  (`cmp`) across all three runs and equal to the committed bytes with the
  sha256s above. **PASS**.
- Artifact parse checks: `jq -e .` parses all four artifacts; no host paths
  (`/work`, `/tmp`, `/root`) and no timestamps inside any artifact. **PASS**.
- Representative source spot-checks (open inputs, compare artifacts):
  1. all 6 B17 command dossiers carry the producer's handler/aliases/
     flagset/flags verbatim. **PASS**
  2. all 6 R05 invocations joined with argv/exit_code/stdout+stderr hashes
     and byte counts verbatim. **PASS**
  3. all 4 B25 scripts carry the exact command text (`tsc -b && vite build`
     etc.) and the bin reverse usage is exact. **PASS**
  4. B03 rows exact: mode 100755 + size 378 + `#!/usr/bin/env bash` on the
     install script; mode 100644 with no declared size on the audit script. **PASS**
- Path allowlist: `git diff --name-only ca797b8..HEAD` contains only
  `zcode_docs/tools/ZSB-G10/**`, `zcode_docs/artifacts/ZSB-G10/**`,
  `zcode_docs/receipts/ZSB-G10.md`. **PASS**.
- `git diff --check` clean; worktree clean after commit. **PASS**.

## Exclusions honored

No changes to main, docs/**, cmd/**, internal/**, migrations/**, web/**,
go.mod, go.sum, .github/**, other zcode_docs task dirs (the four input
artifact dirs were read only), Codex HOME/config/auth. No GitHub labels,
PRs, pushes or comments. No product dependencies added. No discovered
command executed. No ownership/contract/provider/quality/currentness
conclusion drawn; scope was not expanded when an input declared no fact
(e.g. missing size, missing source base) — the absence is recorded, not
guessed.
