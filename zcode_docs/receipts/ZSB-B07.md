# ZSB-B07 receipt — file last-touch provenance

- Issue: #347
- Task ID: ZSB-B07
- Batch: #339
- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`
- Branch: `zcode/ZSB-B07-file-last-touch-provenance`

## Inputs

- Frozen Git history and tracked tree of source base `f6f51dc`, read-only via
  git plumbing.

## Method (fixed)

- For each tracked path: `git log -1 --format=%H/%aI/%cI/%s f6f51dc -- <path>`.
- Anchoring the log at the source base makes the result identical to
  `git log -1 -- <path>` from a checkout whose HEAD is the source base, and
  independent of the worktree HEAD.
- Output columns: path, commit_sha, author_date (ISO-8601 %aI),
  commit_date (ISO-8601 %cI), subject (%s).
- Deterministic ordering: paths sorted ascending.

## Outputs

- Tool: `zcode_docs/tools/ZSB-B07/generate.py`
- Artifact: `zcode_docs/artifacts/ZSB-B07/file_last_touch_provenance.tsv`
  - artifact sha256: `da7835b6dde31be89fe15a6d9eb8de8c9f665168250755ed9e466826550ad6b3`

## Result facts for source base f6f51dc

- path rows: 348 (one per tracked path)
- distinct last-touch commits: 163

## Portable paths (review repair, head 3434396 -> new head)

The generator previously hard-coded a host-specific absolute worktree path
(under the original author's `/root`, since deleted) as both the Git cwd and
the output root, so it failed outside that original worktree. Fixed:
repository and output are now explicit CLI arguments
(`--repo`, `--output`); defaults derive from the script's own location
(`git -C <script_dir> rev-parse --show-toplevel` for the repo,
`<repo>/zcode_docs/artifacts/ZSB-B07/file_last_touch_provenance.tsv` for the
output). No host-specific default remains.

## Minimum proof

- Fresh verification from an unrelated cwd (`cd /tmp`), with `$REPO` the
  checkout of this branch:
  - Old committed generator (from head 3434396), run from `/tmp`:
    `CalledProcessError: git -C <hard-coded worktree> ... exit status 128`
    — old failure mode reproduced once, then gone.
  - Run 1: `python3 $REPO/zcode_docs/tools/ZSB-B07/generate.py --repo $REPO --output /tmp/run1.tsv`
    -> `path_count=348 distinct_last_touch_commits=163`,
    `artifact_sha256=da7835b6dde31be89fe15a6d9eb8de8c9f665168250755ed9e466826550ad6b3`.
  - Run 2 (same command, `--output /tmp/run2.tsv`) -> identical stdout.
  - `sha256sum run1.tsv run2.tsv $REPO/zcode_docs/artifacts/ZSB-B07/file_last_touch_provenance.tsv`
    -> all three `da7835b6dde31be89fe15a6d9eb8de8c9f665168250755ed9e466826550ad6b3`;
    `cmp` of run1 vs run2 and run1 vs committed artifact: byte-identical.
  - No-args default form also run from `/tmp` (repo derived from script
    location): reproduced the committed artifact byte-identically.
- Artifact regenerated in place anchored at `f6f51dc` via git plumbing
  (read-only); the regenerated file is byte-identical to the previously
  committed one (facts recomputed, not copied).
- Samples match `git log -1 -- <path>` (anchored at f6f51dc). Verified commit
  SHA + author date + subject equal for: `.gitignore`,
  `cmd/xnode/version.go`, `internal/xraymodel/ir/testdata/validate_golden.json`,
  `web/package-lock.json`, `docs/core/ZCODE_COLLABORATION.md`, `go.mod`,
  `tools/install_xui_codex_skill.sh` — all MATCH.
- Deterministic: two runs byte-identical; depends only on source base SHA.
- Every emitted line rstripped; no trailing whitespace.
- No secrets and no host-specific absolute paths in committed files
  (host-path grep over tool + artifact: no matches).
- Path allowlist: every changed path within `zcode_docs/tools/ZSB-B07/**`,
  `zcode_docs/artifacts/ZSB-B07/**`, `zcode_docs/receipts/ZSB-B07.md`.
- `git diff --check 3434396...HEAD` empty.

## Exclusions honored

No changes to main, docs/**, cmd/**, internal/**, migrations/**, web/**,
go.mod, go.sum, .github/**, Codex/PM/Dependabot branches, or another task
directory. No architecture/ownership/schema/contract/readiness/product/
security/compliance/legal/coverage/mainline conclusions. This task is never a
Codex prerequisite and may be dropped without blocking anything.
