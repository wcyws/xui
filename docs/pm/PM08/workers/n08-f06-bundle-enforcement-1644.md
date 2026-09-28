# N08-F06：同次 Bundle 安装结果接 F05 限制确认

## 冻结任务

- Owner `PM08-1644`，直属 `SUPERVISOR`；Function [#1644](https://github.com/wcyws/xui/issues/1644)，[tracking #41](https://github.com/wcyws/xui/issues/41)。唯一产品分支 `codex/pm08-n08-f06-bundle-enforcement-1644` 从 `e6e514756731abe2775a97d5376567bce28e7f41` 起；已实读集成全局 #1648 的纯文档提交为 `19b5e654c2fadaa770d3de2bc9a3ab583507d4f7`。Worker 使用干净 detached `/work/xui/.worktrees/pm08-n08-f06-bundle-enforcement-worker-1644`，冻结提交以本任务发布版本为准。本人消息箱 `WORKER-PM08-1644`，直属 `PM08-1644`（原生 thread `01a0e90a-ceec-7bb1-afb4-674d439434cb`），上级 `SUPERVISOR`（thread `01a0e903-37cd-78b0-a093-c1c5c959dbb5`）。共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`。
- 本片是 N08-F06 的一个不可再拆的内部组合：同次 Bundle 的真实安装结果只有在 `err == nil` 时进入 F05；组合返回来源、原始认证、匹配策略、安装与限制两阶段事实，供后继提交和失败恢复。不是完整 `ApplyBundle`、N07-F04、Agent/IPC 或业务 ready。PM 独占 Worker 管理、固定产品独立验收、唯一 PR 合并和领域交接；Worker 实施本片并提交任务证据。
- 从 assigned cwd 的 `docs/README.md` 唯一启动链完整读 `USER_REQUIREMENTS`、`DELIVERY`，本文件即 Worker route。按本任务读 `PRODUCT` 中心保存与节点应用、两层限制、Core 边界；`ARCHITECTURE` 总体框架、Node owner、单配置与依赖方向；catalog 完整 N08-F06/N07-F04/N06-F05/N06-F01 及直接 provider 合同。完整读 `docs/archive/2026-09-29_BUNDLE_ENFORCEMENT_CONTINUATION.md` 和 live #1644。提交、通信、收口按 `GITHUB` 和 `CODEX_ROLE_WORKFLOW` 对应章节。Worker 不读、管理或等待 Zcode；冲突沿 Worker→PM08-1644→SUPERVISOR，普通技术先查适用 Reference 自主解决。

## 输入输出与生产接线

新增 `internal/node/deploy/install_matched_bundle_enforcement.go`，复用已交 `InstallMatchedBundleConfig`，公开最薄内部入口：

```go
type MatchedBundleEnforcementInput struct {
    Install            MatchedBundleInstallInput
    EnforcementRuntime quota.EnforcementRuntime
    Reports            *enforcement.EnforcementRepo
    APIAddress         string
}

type MatchedBundleEnforcementResult struct {
    Matched      MatchedBundleInstallResult
    Enforcement quota.ApplyReport
    FailurePhase string
}

func InstallMatchedBundleWithEnforcement(ctx context.Context, input MatchedBundleEnforcementInput) (MatchedBundleEnforcementResult, error)
```

- `Install` 由 caller 持同次收到的 `ReceivedPath`、生产 Node meta target、准确 Node `CounterRepo`、真实 Core/受控安装 runtime 和显式 `Now` 组成；`Reports` 由 caller 从**已完成生产迁移**的同一 Node DB 建 `enforcement.NewEnforcementRepo(db)` 并拥有生命周期，`APIAddress` 是实际 Core API endpoint。`EnforcementRuntime` 使用公开生产 provider；caller 持独占窗口、同次 Core binary/version/API/boot 配对和旧配置/失败恢复上下文。本片不打开第二个 DB、不读取旧 singleton、不重新求 Plan。
- 安装前只核 F05 必需的 runtime、repo 和 API 地址已提供；缺失返回 `FailurePhase="input"`，不安装。随后调用一次 `InstallMatchedBundleConfig(ctx,input.Install)`，保留其完整结果和原错误链；安装错误返回 `FailurePhase="install"`，**不调用 F05**，内层 `Matched.FailurePhase` 与 `Matched.Install` 的检查/Stop/置入/Start 部分事实原样保留。
- 安装 `err == nil` 才调用一次公开 `quota.ApplyEnforcementPlan`，请求**只从这次安装结果取** `Plan`、`Manifest.RevisionID/CoreType`、原始 `CompleteConfig`、`Install.EffectiveConfig`、`Install.Core` 与 `Install.RebuiltStatus`；传入显式 `APIAddress`，`Previous=nil`。不可把已过滤 JSON 代替原始认证，不重算/重读/提前保存策略。F05 负责有效文件、实际用户和真实 boot 核验及 F16 真实报告。返回完整 `quota.ApplyReport`；F05 错误标 `FailurePhase="enforcement"`，用 `%w` 保原 cause 和 `Enforcement.Actions/Recorded/CoreBootID` 等实际部分事实，同时保留 `Matched` 的同次来源、manifest、完整原始 JSON、七字段策略、Plan 与成功安装结果。成功 `FailurePhase=""`；F05 `Complete` 只证明本次已配对运行代的限制执行，不推进完整 Apply ready。
- 不修改既有 Install、F05 或其 provider；不写 policy/counter/running/来源，不做自动恢复、锁、重试、cache，也不暴露 Agent/IPC。后继 N08-F06 上层使用原 `ReceivedPath/TrafficPolicyJSON` 做来源保留/匹配策略提交，以实际运行结果记录和必要恢复闭合完整 Apply；完整 Apply 失败最终必须有真实恢复结果。

## 精确允许路径与最小证明

- Worker 只新增 `internal/node/deploy/install_matched_bundle_enforcement.go` 与必要的 `internal/node/deploy/install_matched_bundle_enforcement_integration_test.go`，更新**本任务文件**的实现、验证和 Reference 证据。PM 独占 `docs/pm/PM08/README.md`、#1644/#41、唯一产品 PR/验收/合并。`quota/xray/shared/state/migrations/Agent/IPC/go.mod/go.sum/global catalog` 全只读。确需改其他路径或既有业务，先给 PM 准确路径、必要性与影响沿原链对齐；无新业务删除授权，旧 F05 单项许可不扩大。
- 一个定向官方 Xray `26.7.28/5ca6f4b` 场景：生产 `BuildMatchedPolicyBundle` 的收到 wire、生产 Node DB migration/meta/准确 CycleUsage，经**新增生产入口**实际经过 Install→F05；核原始 VLESS UUID/Hysteria auth 仍在 `Matched.CompleteConfig`，有效文件与真实 Core 双协议仅有 Plan 允许用户，实际 boot 与 `Matched.Install.RebuiltStatus` 匹配，`Enforcement.Complete`/真实 F16 rows 对应本次 Plan。可复用既有 fixture 与受控 `systemctl` Start harness；生产 Stop/status/F05 provider 要真实调用，不能把 harness 称为生产 systemd/Agent 绑定。
- 同一新增链的错误边界：一次真实安装检查或启动错误，核不进入 F05、保外层/内层阶段、原 cause 和安装部分事实；一次真实 F05 错误（可在已迁移 SQLite 的后续 F16 写入处产生），核成功安装事实、`FailurePhase="enforcement"`、原 cause 和已执行/已提交部分报告。只围绕新增接线取必要证据，不重跑前片全矩阵；无 `XRAY_BINARY` 时预期 SKIP 不能算官方 Core 通过。按需跑定向 Go 测试、`gofmt`、`git diff --check`。

## Reference、版本与交接

- PM 实读 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`（实际目录 `/work/xui/reference_projects/Xray-core`）的 `main/run.go:73-108`：`-test` 早于 `server.Start` 退出，采用候选检查与真实启动/boot 核验分开。实读 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`（实际目录 `/work/xui/reference_projects/MHSanaei__3x-ui`）的 `internal/web/service/xray.go:145-238,1355-1412`、`internal/xray/process.go:577-660`：采用本次受限配置→单文件→实际启动/用户核验；不复制商业 DB、忽略错误、全局锁或热应用失败 restart fallback。Worker 自己实读并记录采用/拒绝原因，不复制源码。
- 交付时在本文件补 exact commit、实际改动路径、定向运行命令/结果、失败事实及 Reference 结论；用原消息箱 `report --kind delivered` 给 PM 短包和证据，不启动父 turn。PM 发布相关文档且 Worker 仍在途时，Worker 按 `docs/core/GITHUB.md#相关文档的及时同步` fetch/read/集成并回执具体 blob/commit。全局 catalog 只给 PM 精确字段/边建议，永久 owner 为 Supervisor。
