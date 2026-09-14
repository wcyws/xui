# PM08 Worker current: N08-F03 `ExtractBundle(path, staging)`

## Task identity

- Role: unique formal PM08 Worker; Function ID: N08-F03; points: 3.
- PM tracking: [#41](https://github.com/wcyws/xui/issues/41).
- Function Issue: [#786](https://github.com/wcyws/xui/issues/786).
- Branch: `pm08/n08-f03-extract-bundle-786`.
- Baseline: `91b52992d9da09790afeeda124f9488912b75854` (`origin/main`).
- Product PR: [#787](https://github.com/wcyws/xui/pull/787).

## Goal and public seam

Implement only:

```go
type ExtractReport struct {
	CoreConfigPath    string
	TrafficPolicyPath string
}

func ExtractBundle(path, staging string) (ExtractReport, error)
```

The pre-agreed TDD seams are the exported `ExtractBundle` API and one N02-F09-shaped caller helper in tests that calls
`ExtractBundle`, observes the report/files, and removes successful staging. Tests observe public filesystem results and errors;
they do not assert private helpers or internal call counts.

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
- On success ownership transfers to the sole caller N02-F09; the N02-F09-shaped test caller performs outer cleanup. Do not
  implement N02-F09.

## Paths and ownership

- Allowed product/tests: `internal/node/deploy/**`.
- Allowed docs: this file and `docs/pm/PM08/README.md`. Suggest any archive-index change to PM; do not modify global route,
  canonical/catalog, PM07 contract/code, other PM code/current, or unrelated PM08 functions.
- Current canonical: active N08-F03 row merged by Reviewer PR #784 at
  `533d29f67a514d7494fb5574761e538a243385fe`.
- Read-only dependencies/history: `internal/contracts/bundle/**`, N08-F01 `InspectBundle`, N08-F02 target validation,
  `docs/pm/PM08/workers/n08-f01-inspect-bundle.md`, and PM07 Bundle current/contract history only as needed.

## Minimal errors and cleanup

Follow the existing `internal/node/deploy` DomainError style with a stable N08-F03 diagnostic/op, phase, bundle path and
staging path, retaining OS/JSON causes for `errors.Is`/`errors.As`. Keep categories limited to behavior callers distinguish:
invalid path/staging input, staging conflict, Bundle read/decode, staging create/materialize, and cleanup failure. Do not expose
component Name as a filesystem path or add request/task/Node context unavailable at this Function seam.

## TDD and proof

Use vertical red -> green slices at the two pre-agreed public seams. Record the first RED and final GREEN evidence here.
Minimum proof:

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

Current implementation evidence:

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

The final full test command currently has one unrelated baseline failure outside ownership:

```text
$ go test ./...
FAIL github.com/wcyws/xui/internal/node/ipc/common
--- FAIL: TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe
    listen_unix_socket_test.go:589: ListenUnixSocket(permission probe) error = nil
```

All other packages, including `internal/node/deploy`, pass. This root-permission probe failure is not part of N08-F03 and is not expanded into this task.

Run focused test repeatedly, package race, package vet, gofmt/diff check, and one final full `go test ./...` / `go vet ./...`.
Do not turn baseline-unrelated failures into this Function's scope.

## Ready handoff (2026-08-26)

- Product implementation commit: `56d5c3c37b8281eef5b4918421e3099585c32b98`; pushed to the unique
  `pm08/n08-f03-extract-bundle-786` branch. The commit changes only `internal/node/deploy/extract_bundle.go`,
  `internal/node/deploy/extract_bundle_test.go`, this Worker current, and the necessary PM08 README status.
- Provider/consumer flow is closed at this Function: PM07 `bundle.Bundle` JSON wire -> full decode -> opaque
  fixed-path materialization -> PM08-local `ExtractReport`; successful staging ownership then transfers to the
  future N02-F09 caller for outer cleanup.
- Final package focused, repeated, race, package/global vet, gofmt, and diff checks pass. `go test ./...` passes
  every other package and retains only the recorded root-permission `internal/node/ipc/common` baseline failure.
- GitHub state after push: Issue #786 OPEN; PR #787 OPEN/Ready on the unique branch; tracking #41 OPEN. No
  merge, issue close, branch/worktree deletion, adjacent Function, or Zcode action was taken.
- Documentation status: this Worker current and `docs/pm/PM08/README.md` contain startup, RED/GREEN, validation,
  baseline, boundary, and next-step evidence. No archive or catalog/index change is required; no cross-ownership
  conflict or blocker remains for PM fixed-head Standards/Spec review and acceptance.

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
- No workaround, functional technical debt, adjacent Function, Zcode work or remaining blocker. N02-F09 remains the future
  sole caller and owns successful outer cleanup when its complete apply lifecycle is implemented.

## Not in this task

N02-F09, N08-F04/F05..F08, Slot write/switch, Controller deployment, tar/zip, directory atomic replacement, PM07 wire or
contract changes, generalized extractors/registries, retries, multi-layer error recovery, unrelated validation/security work,
or Zcode.

## 文档与恢复

启动按 [docs/README 唯一链](../../../README.md#唯一启动链)及 [PM/Worker 路由](../../../routes/PM_INDEX.md)执行；按相关性读取本任务与直接依赖。模型、权限、实际 assigned cwd、自有配置认证和 Git/GitHub 生命周期统一按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)及 [GITHUB](../../../core/GITHUB.md)核验，不沿用旧账号、目录或 Session 指令。

保留接口、独有验证与失败清理证据；失效内容直接删除，跨 ownership 问题报 PM08，不补造产品合同。
