# PM01 bounded xnode artifact build

- Task: `BuildVersionedXnodeArtifacts(version, outDir)` production build seam; no catalog Function ID.
- Goal: create versioned static Linux `amd64` and `arm64` `xnode` assets plus an exact SHA-256 manifest for a future release provider.
- Public command: `tools/release/xnode/build-artifacts.sh <version> <outDir>`.
- Output on one successful call: only `xnode-<version>-linux-amd64`, `xnode-<version>-linux-arm64`, and `SHA256SUMS` in `outDir`.
- Build contract: `GOOS=linux`, `GOARCH=amd64|arm64`, `CGO_ENABLED=0`, `-trimpath`, `-X main.xnodeVersion=<version>`.
- Failure contract: missing or empty version fails before build and leaves no assets; success removes stale target-directory assets.
- Allowed code: `tools/release/xnode/build-artifacts.sh`, `tools/release/xnode/build-artifacts_test.sh`.
- Allowed evidence: this file only.
- Read-only: `cmd/xnode/**`, `go.mod`, `go.sum`.
- Forbidden: `.github/workflows/**`, `cmd/xnode/**`, `cmd/xnode-agent/**`, `internal/controller/bootstrap/**`, `internal/controller/sshtransport/**`, catalog, `docs/core/PRODUCT.md`, `docs/core/STATUS.md`, and all other PM documents.
- Evidence: public-command RED→GREEN; exact asset listing; amd64 execution with exact version; arm64 metadata/string version proof without execution; exact manifest and `sha256sum -c`; empty-version/no-assets and stale-target cleanup; focused test, `git diff --check`, allowed-path audit, clean/dirty state, commit and PR.
- GitHub: tracking Issue [#21](https://github.com/wcyws/xui/issues/21), Worker Issue [#1027](https://github.com/wcyws/xui/issues/1027).
- Branch/base: `pm01/node-artifact-build` from `f53c3724b962e639ae2e8eab4477abf31617df23`; PR target `main`.
- Non-goals: tag/Release/workflow, `xnode-agent`, N01-F01/scheduler/Agent composition, C07-F03/platform detection/remote download/Xray, proxy/retry/fallback/multi-package-manager/extra architecture/signing, C05-F06, catalog changes.
- Approved debt: none.
- Document responsibility: keep only reproducible task evidence here; delete invalid material, and report any current conflict to PM01 without inventing behavior.
- Context: follow `docs/README.md`; Worker does not read/manage/wait for Zcode and reports only a short candidate marker if discovered.

## Worker evidence

### Startup gate

Command:

```text
pwd
id
printf 'HOME=%s\nCODEX_HOME=%s\n' "$HOME" "$CODEX_HOME"
git branch --show-current
git rev-parse HEAD
git status --short
git rev-parse origin/main
gh auth status
```

Result:

```text
/root/.codex/worktrees/pm01-node-artifact/xui
uid=0(root) gid=0(root) groups=0(root)
HOME=/root
CODEX_HOME=/root/.codex
pm01/node-artifact-build
36348e13fc945cc3fcf6a2a721e7f08a0c90ad8d
(clean)
f53c3724b962e639ae2e8eab4477abf31617df23
active GitHub account: wcyws
filesystem: unrestricted; approval: disabled
```

The complete Worker current, live Issue #1027, absence of a branch PR, all of
`cmd/xnode/**`, `go.mod`, and `go.sum` were read before implementation. The
current and Issue contract matched, and `main.xnodeVersion` was confirmed as
the existing build-time seam.

### Public RED

Command (before either public script existed):

```text
red_dir=$(mktemp -d)
tools/release/xnode/build-artifacts.sh 1.2.3 "$red_dir"
red_rc=$?
find "$red_dir" -mindepth 1 -maxdepth 1 -printf '%f\n' | sort
```

Result:

```text
tools/release/xnode/build-artifacts.sh: No such file or directory
RED_EXIT=127
RED_ASSETS=(none)
```

### GREEN artifact evidence

The production invocation used version `1.2.3-pm01`. Before the invocation,
the target contained `stale-asset`, `stale-dir`, and `stale-dir/nested`.

```text
tools/release/xnode/build-artifacts.sh 1.2.3-pm01 "$out_dir"
find "$out_dir" -mindepth 1 -maxdepth 1 -printf '%f\n' | sort
```

Result (the stale entries are absent and the listing is exact):

```text
SHA256SUMS
xnode-1.2.3-pm01-linux-amd64
xnode-1.2.3-pm01-linux-arm64
```

Architecture and build settings:

```text
readelf -h "$out_dir/xnode-1.2.3-pm01-linux-amd64" | rg 'Class:|Machine:'
readelf -h "$out_dir/xnode-1.2.3-pm01-linux-arm64" | rg 'Class:|Machine:'
go version -m "$out_dir/xnode-1.2.3-pm01-linux-amd64" | rg '^\s+build\s+(GOOS|GOARCH|CGO_ENABLED|-trimpath)'
go version -m "$out_dir/xnode-1.2.3-pm01-linux-arm64" | rg '^\s+build\s+(GOOS|GOARCH|CGO_ENABLED|-trimpath)'
```

```text
ELF64 / Advanced Micro Devices X86-64
ELF64 / AArch64
amd64: -trimpath=true, CGO_ENABLED=0, GOARCH=amd64, GOOS=linux
arm64: -trimpath=true, CGO_ENABLED=0, GOARCH=arm64, GOOS=linux
```

The amd64 binary was executed; the arm64 binary was not executed on this
amd64 host:

```text
"$out_dir/xnode-1.2.3-pm01-linux-amd64" version
# xnode 1.2.3-pm01
strings "$out_dir/xnode-1.2.3-pm01-linux-arm64" | grep -Fx '1.2.3-pm01'
# 1.2.3-pm01
```

Exact manifest and verification:

```text
c5d3fb5864749330d10db8577878c6ebfed816682399e4a5b53f6f5133d8a31f  xnode-1.2.3-pm01-linux-amd64
fb936e2abef211a2118e6aec3d44683fe1579464d7988a9e356a1068594dc45c  xnode-1.2.3-pm01-linux-arm64
```

```text
(cd "$out_dir" && sha256sum -c SHA256SUMS)
xnode-1.2.3-pm01-linux-amd64: OK
xnode-1.2.3-pm01-linux-arm64: OK
```

Missing and empty versions both failed before build and left zero assets:

```text
tools/release/xnode/build-artifacts.sh
# usage: build-artifacts.sh <version> <outDir>
# MISSING_EXIT=2 MISSING_ASSET_COUNT=0
tools/release/xnode/build-artifacts.sh "" "$empty_out"
# usage: build-artifacts.sh <version> <outDir>
# EMPTY_EXIT=2 EMPTY_ASSET_COUNT=0
```

Focused test:

```text
tools/release/xnode/build-artifacts_test.sh
xnode-1.2.3-test-linux-amd64: OK
xnode-1.2.3-test-linux-arm64: OK
build-artifacts focused test: PASS
```

### Commit, scope, and PR

- Production/test commit: `c8687d5d2324bc4af667ad2969e76a1899ee649e`.
- PR: [#1028](https://github.com/wcyws/xui/pull/1028), target `main`.
- `bash -n tools/release/xnode/build-artifacts.sh tools/release/xnode/build-artifacts_test.sh`: PASS.
- `git diff --check f53c3724b962e639ae2e8eab4477abf31617df23..HEAD`: PASS (no output).
- Worker diff from startup commit `36348e13fc945cc3fcf6a2a721e7f08a0c90ad8d`
  contains only the two allowed scripts plus this evidence file.
- PR diff from `f53c3724b962e639ae2e8eab4477abf31617df23` additionally contains
  `docs/pm/PM01/README.md`, which was already present in the PM-owned startup
  commit; the Worker did not modify it.
- Status immediately after the production/test commit: clean.
- Approved debt: none.
