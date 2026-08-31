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

Pending.
