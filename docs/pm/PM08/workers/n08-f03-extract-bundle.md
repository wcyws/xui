# N08-F03 `ExtractBundle(path, staging)`

## 交付来源

- Owner: PM08; Function ID: N08-F03; points: 3.
- PM tracking: [#41](https://github.com/wcyws/xui/issues/41).
- Function Issue: [#786](https://github.com/wcyws/xui/issues/786).
- Branch: `pm08/n08-f03-extract-bundle-786`.
- Baseline: `91b52992d9da09790afeeda124f9488912b75854` (`origin/main`).
- Product PR: [#787](https://github.com/wcyws/xui/pull/787).

## Goal and public seam

已实现接口：

```go
type ExtractReport struct {
	CoreConfigPath    string
	TrafficPolicyPath string
}

func ExtractBundle(path, staging string) (ExtractReport, error)
```

The original delivery tested the exported `ExtractBundle` API and one N02-F09-shaped caller helper in tests that calls
`ExtractBundle`, observes the report/files, and removes successful staging. Tests observe public filesystem results and errors;
they do not assert private helpers or internal call counts. `callExtractBundleAsN02F09` is a test-only helper, not a production caller. The current planned Apply chain is N02-F09 → N08-F06 → N08-F03; N08-F06 ApplyBundle is not implemented.

## Canonical behavior

- Consume the real PM07 `bundle.Bundle` JSON wire. Fully read/decode it before creating staging; do not call or alter N08-F01.
- `staging` must not exist before the call. An existing file, empty directory, non-empty directory or symlink is a conflict and
  remains completely unchanged.
- After successful decode, create the new staging directory; this invocation owns it until success. Any later failure removes
  the whole staging directory. If cleanup itself fails, retain the primary failure and make cleanup failure observable without
  retry or fallback.
- Return only PM08-local `ExtractReport{CoreConfigPath, TrafficPolicyPath}`. No count, bytes, digest, timestamps, status or
  generic component registry.
- Component `Name` is diagnostic/display only and never selects a path. Fixed Kind mapping:
  - `bundle.KindCoreConfig` -> `<staging>/core/config.json`;
  - `bundle.KindTrafficPolicy` -> `<staging>/policy/traffic-policy.json`;
  - unknown Kind -> not materialized and absent from report.
- Preserve each known component's decoded opaque `json.RawMessage` bytes when writing. A missing known component leaves the
  corresponding report field empty. Do not interpret Core or Traffic fields.
- On success staging ownership transfers to the invoking caller for outer cleanup. The planned direct Apply caller is N08-F06; N02-F09 initiates that flow indirectly. The old N02-F09-shaped test helper proves successful handoff/cleanup only; no production ApplyBundle caller exists.

## 实现与当前调用合同

实现与验证文件：`internal/node/deploy/extract_bundle.go`、`extract_bundle_test.go`；只读消费 PM07 Bundle。
当前直接上层以 [active N08-F03](../../../catalog/FUNCTION_CONTRACTS.md#n08-f03--extractbundlepath-staging)
及 [调用边](../../../catalog/active_call_edges.csv)为准。原 PR #784 的 `533d29f6` 是当时合同来源，
不再用它恢复旧 sole N02-F09 关系。本轮文档范围见 [PM README](../README.md)。

## Minimal errors and cleanup

Follow the existing `internal/node/deploy` DomainError style with a stable N08-F03 diagnostic/op, phase, bundle path and
staging path, retaining OS/JSON causes for `errors.Is`/`errors.As`. Keep categories limited to behavior callers distinguish:
invalid path/staging input, staging conflict, Bundle read/decode, staging create/materialize, and cleanup failure. Do not expose
component Name as a filesystem path or add request/task/Node context unavailable at this Function seam.

## TDD and proof

原交付按上述两条公开 seam 完成 RED → GREEN；以下是固定版本记录，本轮未重跑产品测试。证明范围：

- fixed known paths and exact opaque JSON bytes;
- missing known component and unknown Kind behavior;
- hostile/different Names cannot alter paths;
- pre-existing file/empty/non-empty directory/symlink remains byte-for-byte unchanged;
- invalid wire fails before staging creation;
- a real or minimally injected post-create materialization failure removes all staging created by this invocation;
- success leaves staging for the N02-F09-shaped caller, which then cleans it;
- no inbox, Slot, DB or systemd state is touched.

### Implementation evidence

First RED for the public `ExtractBundle` seam, before any production implementation:

```text
$ go test -run '^TestExtractBundleWritesKnownComponentsToFixedPaths$' -count=1 ./internal/node/deploy/...
FAIL ... [build failed]
undefined: ExtractBundle
undefined: ExtractReport
```

The first slice test is `internal/node/deploy/extract_bundle_test.go`; it uses hostile display names and observes only the exported report plus exact files under the fixed Kind paths. The remaining vertical slices and final validation are recorded below.

原实现 GREEN 证据：

```text
$ go test -run '^TestExtractBundleWritesKnownComponentsToFixedPaths$' -count=1 ./internal/node/deploy/...
ok   github.com/wcyws/xui/internal/node/deploy
$ go test -run '^TestExtractBundleOmitsMissingKnownAndUnknownKinds$' -count=1 ./internal/node/deploy/...
ok   github.com/wcyws/xui/internal/node/deploy
$ go test -run '^TestExtractBundleRejectsExistingStagingWithoutMutation$' -count=1 ./internal/node/deploy/...
ok   github.com/wcyws/xui/internal/node/deploy
$ go test -run '^TestExtractBundleDecodesBeforeCreatingStaging$' -count=1 ./internal/node/deploy/...
ok   github.com/wcyws/xui/internal/node/deploy
$ go test -count=1 ./internal/node/deploy/...
ok   github.com/wcyws/xui/internal/node/deploy
$ go test -count=100 ./internal/node/deploy/...
ok   github.com/wcyws/xui/internal/node/deploy
$ go test -race ./internal/node/deploy/...
ok   github.com/wcyws/xui/internal/node/deploy
$ go vet ./internal/node/deploy/...
pass
$ go vet ./...
pass
```

原交付的全仓测试有以下范围外基线失败：

```text
$ go test ./...
FAIL github.com/wcyws/xui/internal/node/ipc/common
--- FAIL: TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe
    listen_unix_socket_test.go:589: ListenUnixSocket(permission probe) error = nil
```

当时其余包（含 deploy）通过；PM 又在基线 `91b5299` 复现相同 root permission-probe 失败。此记录不是当前测试结论。

## 原交付实现 (2026-08-26)

- Product implementation commit: `56d5c3c37b8281eef5b4918421e3099585c32b98`; pushed to the unique
  `pm08/n08-f03-extract-bundle-786` branch. The commit changes only `internal/node/deploy/extract_bundle.go`,
  `internal/node/deploy/extract_bundle_test.go`, this Worker current, and the necessary PM08 README status.
- Provider/consumer flow is closed at this Function: PM07 `bundle.Bundle` JSON wire -> full decode -> opaque
  fixed-path materialization -> PM08-local `ExtractReport`; successful staging ownership then transfers to the
  invoking caller for outer cleanup. 当前规划 direct caller 为 N08-F06；原 N02-F09-shaped harness 仅属测试。
- Final package focused, repeated, race, package/global vet, gofmt, and diff checks pass. `go test ./...` passes
  every other package and retains only the recorded root-permission `internal/node/ipc/common` baseline failure.

## PM fixed-head acceptance

- PM reviewed exact product/Worker head `8016156d9fc3bcde67236fd81a398a5085b09a24` against baseline
  `91b52992d9da09790afeeda124f9488912b75854`.
- Standards: 0 hard findings. One low-risk judgement call retained: `ExtractBundle` carries repeated stable error construction
  and is longer than a pure happy-path function, but it matches the existing deploy `DomainError` convention; adding a new
  abstraction for one Function would violate the minimal-scope rule.
- Spec: product behavior PASS. The only finding was a stale PM08 README startup-head/Draft statement contradicting the Ready
  handoff. PM corrected only the two PM08 current files on the same branch; product code/tests are unchanged.
- PM verification: focused package `-count=100`, package race, package/global vet, gofmt and diff-check pass. Full
  `go test -count=1 ./...` reproduces the exact baseline root-only `internal/node/ipc/common` permission-probe failure; a
  direct run at baseline `91b5299` fails identically.

## Lifecycle closeout

- PR #787 merged as `cb9525e25864906bac113732e6bceee64795de91`; Function Issue #786 is CLOSED and tracking
  #41 remains OPEN.
- Merged-main focused `-count=100`, race, package/global vet, gofmt and diff-check pass. Full test retains only the same
  baseline root-only IPC permission-probe failure.
- Worker Session `01a039ba-1333-7992-be59-3103b82c1efb` is archived. Clean assigned worktree and local/remote `pm08/n08-f03-extract-bundle-786` branches are reclaimed.
- 原叶子交付无 workaround 或 functional technical debt；完整 Apply 仍未实现。规划 N08-F06 负责调用与成功 staging 的外围清理，不据测试 helper 声称已接入。

## Not in this task

原叶子交付不含 N02-F09、N08-F06 Apply 编排、有效配置/状态写入、Controller deployment、tar/zip、directory atomic replacement、PM07 wire or
contract changes, generalized extractors/registries, retries, multi-layer error recovery, unrelated validation/security work,
or Zcode.

## 文档与恢复

启动按 [docs/README 唯一链](../../../README.md#唯一启动链)及 [PM/Worker 路由](../../../routes/PM_INDEX.md)执行；按相关性读取本任务与直接依赖。模型、权限、实际 assigned cwd、自有配置认证和 Git/GitHub 生命周期统一按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)及 [GITHUB](../../../core/GITHUB.md)核验，不沿用旧账号、目录或 Session 指令。

保留接口、独有验证与失败清理证据；失效内容直接删除，跨 ownership 问题报 PM08，不补造产品合同。
