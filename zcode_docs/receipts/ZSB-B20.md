# ZSB-B20 receipt — Go compile-only package matrix

- **Issue:** https://github.com/wcyws/xui/issues/357 · **Task:** `ZSB-B20` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Repair applied (Codex review `changes-requested`: provenance not bound to input)

The previous generator compiled whatever `-src` directory it was given while
recording a hard-coded `source_base`. A caller could therefore scan a different
tree while the artifact claimed the frozen commit. Binding is now enforced in
the generator **before any compilation**:

`tools/ZSB-B20/gen/main.go` `verifyProvenance(src, sourceBase)` runs first inside
`build()` and requires, in order, that:

1. `-source-base` is non-empty — else `provenance: -source-base is required (missing provenance)`;
2. `git` is on `PATH` and `-src` is inside a git work tree;
3. `git -C <src> rev-parse --verify --quiet <source-base>^{commit}` resolves to a full commit SHA — else `does not resolve to a commit … (missing provenance)`;
4. `git -C <src> rev-parse HEAD` equals that resolved SHA — else `HEAD <sha> != source-base … working tree is not the frozen commit`;
5. `git -C <src> status --porcelain` is empty — else `working tree … is dirty; require a clean checkout at <source-base>`.

Only after all five hold does `go list`/`go test` run, so the recorded
`source_base` and the compiled tree can never be independent. `run.sh` documents
that callers must supply a clean checkout at `SOURCE_BASE` (and dropped its
host-specific default so no committed file carries a host absolute path).

## Deliverable

`tools/ZSB-B20/gen/main.go` — deterministic, stdlib-only generator that resolves
the package set via `go list ./...`, then for each package runs
`go test -run '^$'` (no tests execute) with fresh temp `GOCACHE`/`GOMODCACHE`
outside the repo and `-mod=readonly` (go.mod/go.sum never modified). It records,
per package: command, exit code, go version, stdout/stderr hashes (raw and
timing-normalized). Failures are recorded raw and never gate anything.
`tools/ZSB-B20/run.sh` builds the generator and writes `matrix.json` + `matrix.md`.

## Inputs (read-only, anchored to source base f6f51dc)

| path | git blob sha1 |
|---|---|
| `go.mod` | `76cdcbd3e4c3633ccb6d10cd93fea1f218666169` |
| `go.sum` | `0aacdab14534f51600c6d4619ff12883706a9a44` |
| full package set | 26 packages resolved by `go list ./...` at source base |

## Artifacts (regenerated on the exact frozen tree; recompute, not copy)

| file | sha-256 |
|---|---|
| `artifacts/ZSB-B20/matrix.json` | `b98430faf85ee9d2223d366335e53ba67f19b42be6cdd867447d9c25d6c78ade` |
| `artifacts/ZSB-B20/matrix.md`  | `72da54c39f348138963897f910b4fbdfc3e3da24eee5994dfe064aedf79d5916` |

`matrix.json` carries the raw, point-in-time stdout (incl. elapsed-time strings),
so its sha-256 is run-specific; `matrix.md` records only stable keys and is
byte-identical across reruns (see Determinism).

## Tool sources

| file | git blob sha1 |
|---|---|
| `tools/ZSB-B20/gen/main.go` | `829f96e29773dda423abca4301171ff10097546f` |
| `tools/ZSB-B20/run.sh`      | `46daff4cb7caa5cbc345ef235fe2d84a82db2949` |

## Minimum proof

Point-in-time compile-only receipt at source base `f6f51dc`, toolchain `go1.25.0 linux/amd64`:

- **26 packages** resolved; **26 pass (exit 0)**, **0 fail**, **26 with empty stderr** (all compiled cleanly).
- Per-package command/exit/go-version/stdout-stderr hashes recorded in `matrix.json`.
- Package set spans `cmd/xnode`, `internal/{contracts,controller,node,xraymodel}/**`, `migrations/{controller,node}/**`.
- No race/coverage/full-test runs (`-run '^$'` only; no `-race`/`-cover`).

## Mismatch-rejection proof (fails fast BEFORE any compilation)

Built `gen` once (`go build`) and invoked it directly with crafted `-src`/`-source-base`.
All under `/tmp` only. Each rejected case exits 1 with a `provenance:` error and prints
no `wrote … packages` line (i.e. `go` never ran); the control at `f6f51dc` succeeds.

| case | `-src` | `-source-base` | result |
|---|---|---|---|
| wrong HEAD | clean checkout at `ae0dc085` | `f6f51dc` | **reject** `HEAD ae0dc085… != source-base f6f51dc…: working tree is not the frozen commit` |
| dirty tree | `f6f51dc` + 1 appended line | `f6f51dc` | **reject** `working tree … is dirty; require a clean checkout at f6f51dc…` |
| missing commit | clean `f6f51dc` | `deadbeef…` | **reject** `does not resolve to a commit … (missing provenance)` |
| empty source-base | clean `f6f51dc` | `""` | **reject** `-source-base is required (missing provenance)` |
| not a git tree | plain dir | `f6f51dc` | **reject** `… is not a git work tree: exit status 128` |
| **control** | clean `f6f51dc` | `f6f51dc` | **accept** `wrote 26 packages: 26 pass, 0 fail` |

Fast-fail timing: wrong-HEAD rejection measured at **9 ms** vs ~**40000 ms** for a full
compile — definitively before any `go` invocation.

## Determinism (two reproductions on the exact frozen tree)

Two independent runs (each: fresh `git clone` of the repo, `checkout --detach f6f51dc`,
fresh temp `GOCACHE`/`GOMODCACHE`, `GOFLAGS=-mod=readonly`), compared field-by-field over
all 26 packages:

| field | kind | mismatches (run1 vs run2) |
|---|---|---|
| `exit_code`, `stderr_sha256`, `stdout_norm_sha256`, `stderr_bytes`, `result` | **stable** | **0** |
| `stdout_bytes` | stable | 0 |
| `stdout_sha256`, `stdout_raw` | timing | 13/26 |

→ **STABLE_OK**: 0 mismatches on the stable comparison keys. `go test` prints
non-deterministic elapsed-time strings (e.g. `0.123s`) to stdout, so the raw
`stdout_sha256`/`stdout_raw` vary run-to-run on 13/26 packages (documented point-in-time
nature); `stdout_norm_sha256` (`[0-9]+(\.[0-9]+)?s` → `Ns`) is the stable per-package key.

Byte-identical proof:

- `matrix.md` sha-256 identical across both runs: `72da54c39f348138963897f910b4fbdfc3e3da24eee5994dfe064aedf79d5916`.
- Normalized (stable-keys-only) sha-256 identical across both runs:
  `046f1eba3f81a22e5f7d197065b53446addcf24df1db2a7b1c2f6bad2ef45dcc`
  (meta + per-package `import_path|exit_code|stderr_sha256|stdout_norm_sha256|stderr_bytes|result`, packages sorted).

## Validation

- **Read-only:** after generation, the clean f6f51dc checkout `git status --porcelain` is
  empty; `go.mod`/`go.sum` blob sha1 unchanged (`76cdcbd3…` / `0aacdab1…`). Fresh temp
  caches outside the repo; `-mod=readonly`.
- **Path allowlist:** all 4 changed files under `zcode_docs/{tools,artifacts}/ZSB-B20/**`;
  nothing else touched (`git diff --name-only ae0dc085`).
- **No host-specific absolute paths** in any committed file (run.sh host default removed;
  generator records commands with `<src>` placeholder, not real paths).
- **Artifact parse:** `matrix.json` valid JSON (`jq -e .`).
- **git diff --check:** clean. **gofmt:** clean. **go vet:** clean. **bash -n run.sh:** clean.
- **No secrets.**

## Permanent exclusions honoured

No writes to `main`, `docs/**`, product code, `cmd/**`, `internal/**`, `migrations/**`,
`web/**`, `go.mod`/`go.sum`, `.github/**`, Codex/PM branches, or another task directory. No
architecture/ownership/schema/contract/readiness/security/coverage/mainline conclusions.
Failures (none here) would never gate Codex. Never a Codex prerequisite.

The `head=` below is the **reviewed delivery head** `9578d2c950556756f00cac5e46489285b614c136`
(the functional content Codex reviewed). This commit is a receipt-only correction: it changes no
tool or artifact blob, and its own SHA (the **final receipt head**) is reported in the Issue
`ZCODE_STATUS state=check-pending` line.

```
ZCODE_STATUS state=codex-review issue=357 branch=zcode/ZSB-B20-go-compile-package-matrix pr=404 head=9578d2c950556756f00cac5e46489285b614c136 blocked_by=none
```
