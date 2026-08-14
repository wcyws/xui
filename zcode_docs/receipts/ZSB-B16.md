# ZSB-B16 — Receipt (issue #355)

Go log-call inventory. Static AST facts only; no code execution, no secrets.
Dynamic values marked dynamic.

## Frozen inputs

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Module: `github.com/wcyws/xui` (go directive `go 1.25.0`)
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- Scope: all `*.go` under the module root at the frozen base (149 files).

## Provenance (bound to the scanned tree)

The recorded `source_base_commit` is no longer independent of the input. The
generator verifies, before scanning, that `-source` is a git checkout whose
`HEAD` exactly equals the declared `-source-commit` and whose working tree is
clean (`git status --porcelain` empty), so the on-disk tree equals the declared
commit's tree. Any missing or mismatched provenance fails hard (exit 1) and no
artifact is written. This repairs the prior finding where the source dir and
`source-commit` were unverified and independent.

Generator gate (`main.go` `verifyProvenance`):
- `git -C <source> rev-parse --verify HEAD^{commit}` must succeed;
- `HEAD` must equal `-source-commit` exactly;
- `git -C <source> status --porcelain` must be empty.

## Hashes

- Input `go_files_sha256`: `4ea8044c0c13f179c61e1281542fc2b9134e7d6407eea7aa1a6e8b2f68654b33`
- Artifact `zcode_docs/artifacts/ZSB-B16/log_calls.json` sha256:
  `67dc613638d3f82718f4c7c4aecb112ef85b64dbd36bcbd1016fbb48a734c874`

## Output summary (counts)

- Total `log_calls`: 54
  - `event`: 12 (all in production files; 0 in test files)
  - `attr`: 2 (`slog.String`, `slog.Duration`)
  - `logger`: 24 (`slog.New` 8, `slog.Default` 9, `slog.NewTextHandler` 7)
  - `config`: 16 (`slog.SetDefault`, predominantly test-harness setup)
- Field keys: 29 literal, 0 dynamic.
- By event callee: `slog.DebugContext` 5, `slog.InfoContext` 3, `slog.Info` 2, `slog.Debug` 2.

## Detection rules (mechanical, in artifact `meta.detection_rules`)

- Calls recorded when the package identifier resolves to `log/slog` or `log`.
- Categories: event / attr / logger / config (verb lists in README).
- Field keys: attr first-arg; event/`With` alternating key positions after the message; non-literal marked dynamic.

## Verification

Exact frozen source checkout (read-only, never modified):

```
git worktree add --detach /tmp/zsb-b16-frozen f6f51dc66ed19dd08b32d64231741a7752e895d3
# HEAD = f6f51dc66ed19dd08b32d64231741a7752e895d3, status --porcelain empty
```

Reproduction on the exact frozen tree (regenerated, facts recomputed — not
copied from prior counts). Two independent runs are byte-identical:

```
cd zcode_docs/tools/ZSB-B16
go run . -source /tmp/zsb-b16-frozen -out /tmp/run1.json -source-commit f6f51dc66ed19dd08b32d64231741a7752e895d3
go run . -source /tmp/zsb-b16-frozen -out /tmp/run2.json -source-commit f6f51dc66ed19dd08b32d64231741a7752e895d3
# both: files=149 log_calls=54 events=12 attr=2 logger=24 config=16 field_keys(literal=29 dynamic=0)
sha256sum /tmp/run1.json /tmp/run2.json
# 67dc613638d3f82718f4c7c4aecb112ef85b64dbd36bcbd1016fbb48a734c874  /tmp/run1.json
# 67dc613638d3f82718f4c7c4aecb112ef85b64dbd36bcbd1016fbb48a734c874  /tmp/run2.json
cmp -s /tmp/run1.json /tmp/run2.json && echo IDENTICAL   # IDENTICAL
```

Fresh-verify mismatch rejection (built under `/tmp` only; each fails with a
clear error, exit 1, and writes no artifact):

```
# (1) tree at a different commit claimed as f6f51dc
git worktree add --detach /tmp/zsb-b16-mismatch ebc0d4b526b9ec39f56564c693dc6b5158044db3
go run . -source /tmp/zsb-b16-mismatch -out /tmp/x.json -source-commit f6f51dc66ed19dd08b32d64231741a7752e895d3
# provenance: source HEAD ebc0d4b... does not match declared -source-commit f6f51dc...   (exit 1)

# (2) dirty tree at the correct HEAD
git worktree add --detach /tmp/zsb-b16-dirty f6f51dc66ed19dd08b32d64231741a7752e895d3
printf '// provenance-dirty-probe\n' >> /tmp/zsb-b16-dirty/main.go   # adds an untracked file; porcelain non-empty
go run . -source /tmp/zsb-b16-dirty -out /tmp/x.json -source-commit f6f51dc66ed19dd08b32d64231741a7752e895d3
# provenance: source working tree is not clean; refusing to scan a tree that differs from f6f51dc...   (exit 1)

# (3) missing declared commit
go run . -source /tmp/zsb-b16-frozen -out /tmp/x.json -source-commit ""
# provenance: -source-commit is required and must exactly match the scanned tree   (exit 1)
```

Other checks:
- Path allowlist: every changed path is under `zcode_docs/{tools,artifacts,receipts}/ZSB-B16/**` — OK.
- `git diff --check` clean — OK.
- Artifact parses as JSON; `total_calls` 54 matches `len(log_calls)` — OK.
- No host-specific absolute paths, timestamps, or env data in the artifact.
- No secrets (only the words "secrets"/"token" in docs and Go's `go/token` import).

## Allowed paths written

- `zcode_docs/tools/ZSB-B16/{go.mod,main.go,README.md}`
- `zcode_docs/artifacts/ZSB-B16/log_calls.json`
- `zcode_docs/receipts/ZSB-B16.md`

Exact PR head and `ZCODE_STATUS state=codex-review` are recorded on issue #355
and the PR. This task is not a Codex prerequisite and may be dropped freely.
