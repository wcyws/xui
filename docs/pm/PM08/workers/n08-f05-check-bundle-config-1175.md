# N08-F05 CheckBundleConfig

任务：PM08 / [Issue #1175](https://github.com/wcyws/xui/issues/1175)，[tracking #41](https://github.com/wcyws/xui/issues/41)。唯一分支 `codex/pm08-n08-f05-1175`；基线 `31b9fddafdd07cf57a70f85745a08f78addfb8e9`。

## 目标与冻结接口

```go
func CheckBundleConfig(manifest bundle.Manifest, binary, configPath string) (ConfigCheckResult, error)
var ErrBundleCoreUnsupported = errors.New("bundle core type is unsupported")
```

真实消费共享 `bundle.Manifest` 与既有 `deploy.ConfigCheckResult`。`manifest.CoreType == "xray"` 时只调用一次 `CheckCandidateConfig(manifest.RevisionID, binary, configPath)`，原样返回结果与 error，不复制 provider、包装错误或转换成功含义。配置已经由调用者物化，例如 `ExtractReport.CoreConfigPath`；binary 是显式 Xray 可执行文件路径。原样保留 RevisionID，不归一化或新增空值校验。

非 xray（包括未提供）直接返回携带原 RevisionID、零 TestResult 的 ConfigCheckResult 与上述 sentinel；不调用 Xray。该检查来自 PRODUCT 的 P0/unsupported 合同，不创建未来 Core 注册或适配框架。schema/Node 校验属于 N08-F02，本函数不重做。

只检查，不写有效配置、策略、运行状态或 counter，不启停 Core；成功只表示配置测试成功，不表示 Apply 或限制生效。直接调用边仅 N08-F05 → N07-F03，规划上层 N08-F06 尚未实现，尚无 production ApplyBundle caller。

## 原交付范围与证明

实现与测试仅 `internal/node/deploy/check_bundle_config.go`、`check_bundle_config_test.go`，文档为本任务。
原验证使用 Bundle v2 Manifest → 真实 N07-F03/N04-F01 adapter；临时可执行 fixture 只替代外部 Xray。
成功/exit23/缺 binary 均保留标识、结果与 cause，候选/有效配置/策略字节不变，非 Xray 不执行 binary。
这是接线证据，不是官方 Xray 发行版运行或完整 Apply 验收。以下是原固定版本结果，本轮未重跑产品测试。
当前文档任务和权限见 [PM README](../README.md)。

## 固定版本证据

交付冻结 HEAD 为 `f48a3fbea093087b2343a948e917fd352cb8f755`（产品基线 `31b9fddafdd07cf57a70f85745a08f78addfb8e9` 之上的 PM 任务冻结提交）。实现 API 为 `CheckBundleConfig(bundle.Manifest, binary, configPath)`，调用边仍仅 `N08-F05 → CheckCandidateConfig`；改动仅为本文件及 `internal/node/deploy/check_bundle_config.go`、`internal/node/deploy/check_bundle_config_test.go`。

已用 Go 1.27.1 执行 `go test ./internal/node/deploy ./internal/node/xray`，成功；`git diff --check` 成功。测试覆盖 Xray 成功、exit 23 拒绝、缺失 binary 的 RevisionID/TestResult/输出/错误类别与底层 cause 保留，成功/拒绝时候选配置、有效配置和策略字节不变，以及空/非 Xray 不执行 binary 并返回 unsupported。未运行真实发行版 Xray 或完整 Apply；PM 已验收，[PR #1176](https://github.com/wcyws/xui/pull/1176) 已合并为 `fff391646abb456b0875f938148261b32c41566b`，#1175 关闭，最终分支生命周期见 tracking #41。

实现与测试已提交于 `c749123d536f0b9421a534837ea0dc4d025b588c`；任务证据提交 `090f3877f649e495a697419082a6b8deb1e1f5fd`。Worker 已 clean detach 交回唯一分支；PM 独立核对三路径 delta、真实 N07-F03 调用与原始结果/error/cause保留，并在自己的 assigned worktree 用 Go1.27.1 `go test -count=1 ./internal/node/deploy ./internal/node/xray` 通过，gofmt/diff-check通过。

Worker 正式任务已 completed/idle 后由 PM 归档；干净 detached 临时 worktree 已回收。无 Active Worker，不恢复本任务为后继 Function。
