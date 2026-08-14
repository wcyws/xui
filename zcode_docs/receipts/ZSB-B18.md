# ZSB-B18 — Receipt (issue #356)

Go source-test pairing map. Mechanical production-file/symbol to nearby-test
navigation; empty stays empty; no coverage judgment.

## Frozen inputs

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Module: `github.com/wcyws/xui` (go directive `go 1.25.0`)
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- Scope: all `*.go` under the module root at the frozen base (149 files).

## Provenance binding (repair for Codex P2)

The generator now binds the declared commit to the actual scanned tree. Before
walking any files it requires `-source` to be a git work tree whose `HEAD`
equals `-source-commit` exactly and whose working tree is clean. The declared
commit and the scanned tree are therefore never independent. Any of these is a
hard error (exit 1, no artifact written): non-git `-source`, `HEAD !=
-source-commit`, a dirty working tree, or empty `-source-commit`.

The frozen base was scanned as a clean detached worktree at the exact commit:
`git -C <xui-repo> worktree add --detach <frozen-checkout>
f6f51dc66ed19dd08b32d64231741a7752e895d3` (the worktree is read-only for the
run; the source repository itself was never modified).

## Hashes

- Input `go_files_sha256`: `4ea8044c0c13f179c61e1281542fc2b9134e7d6407eea7aa1a6a8b2f68654b33`
- Artifact `zcode_docs/artifacts/ZSB-B18/source_test_pairing.json` sha256:
  `e775c588e62d93394850265ec1e44b9c34d0ba1ba8eed78146162ff64a78f5cb`

## Output summary (counts)

- Packages (dirs with `.go`): 26
- Production files: 81; Test files: 68
- Production symbols: 808; referenced by name token in a nearby test: 398
- `production_files_without_tests`: 3
  (`migrations/controller/core/doc.go`, `migrations/controller/core/metadata.go`,
  `migrations/node/core/metadata.go`)
- `test_only_files`: 0

## Detection rules (mechanical, in artifact `meta.detection_rules`)

- Pairing: a production file's nearby tests = all `*_test.go` in the same directory.
- Symbols: top-level `func`, `method` (+receiver type), `type`, `var`, `const`.
- Reference: name token appears as any `ast.Ident` (incl. selector names) in a
  test file; incidental matches possible; no coverage judgment.

## Verification

Build + reproduce on the exact frozen tree (two independent runs):

```
cd zcode_docs/tools/ZSB-B18 && go vet ./... && go build -o ./zsb-b18-gen .
git -C <xui-repo> worktree add --detach <frozen-checkout> f6f51dc66ed19dd08b32d64231741a7752e895d3
./zsb-b18-gen -source <frozen-checkout> -out <out-1>.json -source-commit f6f51dc66ed19dd08b32d64231741a7752e895d3
./zsb-b18-gen -source <frozen-checkout> -out <out-2>.json -source-commit f6f51dc66ed19dd08b32d64231741a7752e895d3
```

Both runs stdout identical:
`ZSB-B18 files=149 packages=26 prod=81 test=68 symbols=808 referenced=398
prod_no_tests=3 test_only=0
input_sha256=4ea8044c0c13f179c61e1281542fc2b9134e7d6407eea7aa1a6a8b2f68654b33`

Two-run byte-identical proof:

```
sha256sum <out-1>.json <out-2>.json
# e775c588e62d93394850265ec1e44b9c34d0ba1ba8eed78146162ff64a78f5cb  <out-1>.json
# e775c588e62d93394850265ec1e44b9c34d0ba1ba8eed78146162ff64a78f5cb  <out-2>.json
cmp -s <out-1>.json <out-2>.json && echo BYTE-IDENTICAL: OK
```

Fresh mismatch-rejection proof (all exit 1, no artifact written):

- Wrong commit (clean checkout at parent `1365cf8…`):
  `provenance mismatch: source HEAD 1365cf828f4233fddcfac5cb11b4ad36b4c46724
  != declared source-commit f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Dirty tree (HEAD `f6f51dc…`, one modified `.go`):
  `provenance: source tree is not clean (checkout
  f6f51dc66ed19dd08b32d64231741a7752e895d3 cleanly before scanning)`
- Missing provenance (empty `-source-commit`):
  `provenance binding requires -source-commit (the frozen source commit)`
- Non-git `-source` directory:
  `provenance: source "<non-git-dir>" is not a git work tree`

Checks:

- Path allowlist: writes only under `zcode_docs/{tools,artifacts,receipts}/ZSB-B18/**` — OK.
- Artifact parses as JSON (`jq -e` over meta/summary/input keys); no `null` array fields — OK.
- Regenerated artifact copied over the committed file is byte-identical (git sees no change to the artifact) — facts unchanged, only provenance binding added.
- `git diff --check` clean — OK.
- No absolute paths, host, timestamps, or env data in the artifact (all paths repo-relative; provenance trees live under `/tmp` only).

## Allowed paths written

- `zcode_docs/tools/ZSB-B18/{go.mod,main.go,README.md}`
- `zcode_docs/artifacts/ZSB-B18/source_test_pairing.json`
- `zcode_docs/receipts/ZSB-B18.md`

Exact PR head and `ZCODE_STATUS state=codex-review` are recorded on issue #356
and the PR. This task is not a Codex prerequisite and may be dropped freely.
