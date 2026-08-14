# ZSB-B05 receipt — fixture/golden/testdata manifest

- Issue: #344
- Task ID: ZSB-B05
- Batch: #339
- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`
- Branch: `zcode/ZSB-B05-fixture-golden-testdata-manifest`

## Inputs

- Frozen Git tree of source base `f6f51dc` via `git ls-tree -rl` and
  `git cat-file` (read-only plumbing only).

## Fixed rules

- fixture data = a tracked blob that lives under a `testdata` / `fixtures` /
  `fixture` path component, OR whose basename matches `*.golden` /
  `*_golden` / `golden_` / `*fixture*` / `*testdata*`; test SOURCE files
  (`*_test.go`, `*_test.ts`, `*_test.tsx`, `*_test.js`, `*_test.py`,
  `test_*.py`) are excluded from the data set.
- category (comma-joined, mechanical): `golden` if basename contains "golden";
  `testdata` if under a testdata component / basename contains "testdata";
  `fixture` if under fixture(s) component / basename contains "fixture".
- references = literal-substring match of the fixture basename in another
  tracked file's content (uninterpreted); zero references recorded as-is.
- testdata token references = tracked files whose content contains the literal
  token "testdata".

## Outputs

- Tool: `zcode_docs/tools/ZSB-B05/generate.py`
  - repo/output location taken from explicit CLI args (`--repo`, `--out`) with
    sensible defaults derived from the script's own location (repo root three
    levels above `zcode_docs/tools/ZSB-B05/generate.py`); no host-specific
    absolute path is embedded.
- Artifact: `zcode_docs/artifacts/ZSB-B05/fixture_golden_testdata_manifest.tsv`
  - artifact sha256: `2382fcc2bf1b2ee714a34a4293360fe930dbc645631414dbe009e2979a8f8032`

## Result facts for source base f6f51dc

- fixture data count: 3
  - `internal/xraymodel/ir/testdata/normalize_golden.json` (golden,testdata)
  - `internal/xraymodel/ir/testdata/normalize_input.json` (testdata)
  - `internal/xraymodel/ir/testdata/validate_golden.json` (golden,testdata)
- each fixture is referenced by `internal/xraymodel/ir/golden_test.go` and
  `docs/pm/PM05/workers/neutral-ir-foundation.md` (mechanical).
- zero-reference fixtures: 0.
- testdata token references: 5 files.

## Minimum proof

- Deterministic; depends only on source base SHA — no timestamps / absolute
  paths / env data in the emitted artifact; every line rstripped; one trailing
  newline.
- Fresh verification from an unrelated cwd (`/root/zcode-wt/ZSB-B05` absent on
  this host):
  - prior head `ce4ea1d5` failed: `git -C /root/zcode-wt/ZSB-B05 ls-tree ...`
    -> exit status 128 (`No such file or directory`); this change resolves it.
  - `cd /tmp && python3 <worktree>/zcode_docs/tools/ZSB-B05/generate.py`
    (repo/out defaulted from the script location), run twice, both yield
    artifact sha256 `2382fcc2bf1b2ee714a34a4293360fe930dbc645631414dbe009e2979a8f8032`;
    byte-identical to the committed artifact.
  - `--repo <worktree> --out /tmp/x.tsv` reproduces the same sha256.
- Path allowlist: every changed path within `zcode_docs/tools/ZSB-B05/**`,
  `zcode_docs/artifacts/ZSB-B05/**`, `zcode_docs/receipts/ZSB-B05.md`.
- `git diff --check HEAD` clean; no host-specific absolute paths / secrets in
  committed files.
- Source-tree cross-check: for each fixture, manifest sha256 ==
  `git cat-file -p f6f51dc:<path> | sha256sum`, e.g.
  `validate_golden.json` ==
  `40ee858441b516853ccd22bfc300f3a1d6f48c50e510f8cc7b3669f55ee76382`.

## Exclusions honored

No changes to main, docs/**, cmd/**, internal/**, migrations/**, web/**,
go.mod, go.sum, .github/**, Codex/PM/Dependabot branches, or another task
directory. No architecture/ownership/schema/contract/readiness/product/
security/compliance/legal/coverage/mainline conclusions. This task is never a
Codex prerequisite and may be dropped without blocking anything.
